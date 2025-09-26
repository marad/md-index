package database

import (
	"database/sql"
	"fmt"
	"time"
)

const (
	// Schema version for migrations
	schemaVersion = 1

	// CREATE TABLE statements
	createFilesTable = `
CREATE TABLE IF NOT EXISTS files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    path TEXT NOT NULL UNIQUE,
    last_modified INTEGER NOT NULL,  -- Unix timestamp
    indexed_at INTEGER NOT NULL,     -- Unix timestamp  
    file_size INTEGER,
    has_frontmatter BOOLEAN NOT NULL DEFAULT 0
);`

	createMetadataTable = `
CREATE TABLE IF NOT EXISTS metadata (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    value_type TEXT NOT NULL CHECK(value_type IN ('string', 'number', 'boolean', 'array', 'object')),
    created_at INTEGER NOT NULL,     -- Unix timestamp
    FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE,
    UNIQUE(file_id, key)
);`

	createSchemaVersionTable = `
CREATE TABLE IF NOT EXISTS schema_version (
    version INTEGER PRIMARY KEY,
    applied_at INTEGER NOT NULL
);`

	// INDEX statements for query performance
	createIndexes = `
CREATE INDEX IF NOT EXISTS idx_files_path ON files(path);
CREATE INDEX IF NOT EXISTS idx_files_has_frontmatter ON files(has_frontmatter);
CREATE INDEX IF NOT EXISTS idx_metadata_file_id ON metadata(file_id);
CREATE INDEX IF NOT EXISTS idx_metadata_key ON metadata(key);
CREATE INDEX IF NOT EXISTS idx_metadata_key_value ON metadata(key, value);
CREATE INDEX IF NOT EXISTS idx_metadata_value_type ON metadata(value_type);`

	insertSchemaVersion = `
INSERT OR REPLACE INTO schema_version (version, applied_at) VALUES (?, ?);`
)

// InitializeSchema creates all tables and indexes for the database
func InitializeSchema(db *sql.DB) error {
	// Start transaction for atomic schema creation
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Create schema version table first
	if _, err := tx.Exec(createSchemaVersionTable); err != nil {
		return fmt.Errorf("failed to create schema_version table: %w", err)
	}

	// Create files table
	if _, err := tx.Exec(createFilesTable); err != nil {
		return fmt.Errorf("failed to create files table: %w", err)
	}

	// Create metadata table
	if _, err := tx.Exec(createMetadataTable); err != nil {
		return fmt.Errorf("failed to create metadata table: %w", err)
	}

	// Create indexes for performance
	if _, err := tx.Exec(createIndexes); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	// Record schema version
	if _, err := tx.Exec(insertSchemaVersion, schemaVersion, getCurrentTimestamp()); err != nil {
		return fmt.Errorf("failed to record schema version: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit schema creation: %w", err)
	}

	return nil
}

// GetSchemaVersion returns the current schema version
func GetSchemaVersion(db *sql.DB) (int, error) {
	var version int
	err := db.QueryRow("SELECT version FROM schema_version ORDER BY version DESC LIMIT 1").Scan(&version)
	if err == sql.ErrNoRows {
		return 0, nil // No schema version found, assume fresh database
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get schema version: %w", err)
	}
	return version, nil
}

// CheckSchema validates that the database schema exists and is current
func CheckSchema(db *sql.DB) error {
	version, err := GetSchemaVersion(db)
	if err != nil {
		return fmt.Errorf("failed to check schema version: %w", err)
	}

	if version == 0 {
		return fmt.Errorf("database schema not initialized - run 'md-index index' to create tables")
	}

	if version != schemaVersion {
		return fmt.Errorf("schema version mismatch: expected %d, got %d", schemaVersion, version)
	}

	return nil
}

// getCurrentTimestamp returns current Unix timestamp
func getCurrentTimestamp() int64 {
	return time.Now().Unix()
}
