package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // SQLite driver
)

// Connection holds database connection and metadata
type Connection struct {
	DB          *sql.DB
	Path        string
	ConnectedAt time.Time
}

// Connect opens a connection to the SQLite database
func Connect(databasePath string) (*Connection, error) {
	// Ensure directory exists
	dir := filepath.Dir(databasePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Open database connection
	db, err := sql.Open("sqlite", databasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database at %s: %w", databasePath, err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database at %s: %w", databasePath, err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(1) // SQLite works best with single connection
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	// Enable foreign key constraints
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	// Enable WAL mode for better concurrency
	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to enable WAL mode: %w", err)
	}

	// Set reasonable timeouts
	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to set busy timeout: %w", err)
	}

	conn := &Connection{
		DB:          db,
		Path:        databasePath,
		ConnectedAt: time.Now(),
	}

	return conn, nil
}

// Close closes the database connection
func (c *Connection) Close() error {
	if c.DB == nil {
		return nil
	}
	return c.DB.Close()
}

// Initialize creates database schema if needed
func (c *Connection) Initialize() error {
	return InitializeSchema(c.DB)
}

// Migrate runs any pending database migrations
func (c *Connection) Migrate() error {
	currentVersion, err := GetSchemaVersion(c.DB)
	if err != nil {
		return fmt.Errorf("failed to get current schema version: %w", err)
	}

	if currentVersion == 0 {
		// Fresh database, initialize schema
		return c.Initialize()
	}

	if currentVersion < schemaVersion {
		// Future: run migration scripts here
		return fmt.Errorf("database schema is outdated (version %d, expected %d) - please rebuild index",
			currentVersion, schemaVersion)
	}

	if currentVersion > schemaVersion {
		return fmt.Errorf("database schema is newer than expected (version %d, expected %d) - please update md-index",
			currentVersion, schemaVersion)
	}

	// Schema is current
	return nil
}

// GetStats returns basic database statistics
func (c *Connection) GetStats() (*DatabaseStats, error) {
	stats := &DatabaseStats{
		Path:        c.Path,
		ConnectedAt: c.ConnectedAt,
	}

	// Get file count
	err := c.DB.QueryRow("SELECT COUNT(*) FROM files").Scan(&stats.TotalFiles)
	if err != nil {
		return nil, fmt.Errorf("failed to count files: %w", err)
	}

	// Get files with frontmatter count
	err = c.DB.QueryRow("SELECT COUNT(*) FROM files WHERE has_frontmatter = 1").Scan(&stats.FilesWithFrontmatter)
	if err != nil {
		return nil, fmt.Errorf("failed to count files with frontmatter: %w", err)
	}

	// Get unique metadata keys count
	err = c.DB.QueryRow("SELECT COUNT(DISTINCT key) FROM metadata").Scan(&stats.UniqueMetadataKeys)
	if err != nil {
		return nil, fmt.Errorf("failed to count unique metadata keys: %w", err)
	}

	// Get database file size
	if fileInfo, err := os.Stat(c.Path); err == nil {
		stats.DatabaseSize = fileInfo.Size()
	}

	// Get last updated time
	var lastUpdated sql.NullInt64
	err = c.DB.QueryRow("SELECT MAX(indexed_at) FROM files").Scan(&lastUpdated)
	if err != nil {
		return nil, fmt.Errorf("failed to get last updated time: %w", err)
	}
	if lastUpdated.Valid {
		stats.LastUpdated = time.Unix(lastUpdated.Int64, 0)
	}

	return stats, nil
}

// DatabaseStats contains database statistics
type DatabaseStats struct {
	Path                 string
	ConnectedAt          time.Time
	TotalFiles           int64
	FilesWithFrontmatter int64
	UniqueMetadataKeys   int64
	DatabaseSize         int64
	LastUpdated          time.Time
}

// BeginTransaction starts a new database transaction
func (c *Connection) BeginTransaction() (*sql.Tx, error) {
	return c.DB.Begin()
}

// IsHealthy checks if the database connection is healthy
func (c *Connection) IsHealthy() error {
	if c.DB == nil {
		return fmt.Errorf("database connection is nil")
	}

	if err := c.DB.Ping(); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Check if schema exists
	var count int
	err := c.DB.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='files'").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check schema: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("database schema not initialized")
	}

	return nil
}
