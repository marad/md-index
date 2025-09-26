package models

import (
	"database/sql"
	"fmt"
	"os"
	"time"
)

// File represents a file in the system with YAML frontmatter
type File struct {
	ID             int64     `json:"id"`
	Path           string    `json:"path"`
	LastModified   time.Time `json:"last_modified"`
	IndexedAt      time.Time `json:"indexed_at"`
	FileSize       *int64    `json:"file_size,omitempty"`
	HasFrontmatter bool      `json:"has_frontmatter"`
}

// NewFile creates a new File instance from file system info
func NewFile(path string) (*File, error) {
	// Get file info from filesystem
	fileInfo, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info for %s: %w", path, err)
	}

	file := &File{
		Path:           path,
		LastModified:   fileInfo.ModTime(),
		IndexedAt:      time.Now(),
		HasFrontmatter: false, // Will be set during YAML parsing
	}

	// Set file size if available
	if !fileInfo.IsDir() {
		size := fileInfo.Size()
		file.FileSize = &size
	}

	return file, nil
}

// FileRepository handles database operations for files
type FileRepository struct {
	db *sql.DB
}

// NewFileRepository creates a new FileRepository
func NewFileRepository(db *sql.DB) *FileRepository {
	return &FileRepository{db: db}
}

// Create inserts a new file record into the database
func (r *FileRepository) Create(file *File) error {
	query := `
		INSERT INTO files (path, last_modified, indexed_at, file_size, has_frontmatter)
		VALUES (?, ?, ?, ?, ?)
	`

	result, err := r.db.Exec(query,
		file.Path,
		file.LastModified.Unix(),
		file.IndexedAt.Unix(),
		file.FileSize,
		file.HasFrontmatter,
	)
	if err != nil {
		return fmt.Errorf("failed to create file record: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert ID: %w", err)
	}
	file.ID = id

	return nil
}

// GetByPath retrieves a file by its path
func (r *FileRepository) GetByPath(path string) (*File, error) {
	query := `
		SELECT id, path, last_modified, indexed_at, file_size, has_frontmatter
		FROM files
		WHERE path = ?
	`

	file := &File{}
	var lastModified, indexedAt int64

	err := r.db.QueryRow(query, path).Scan(
		&file.ID,
		&file.Path,
		&lastModified,
		&indexedAt,
		&file.FileSize,
		&file.HasFrontmatter,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // File not found
		}
		return nil, fmt.Errorf("failed to get file by path: %w", err)
	}

	file.LastModified = time.Unix(lastModified, 0)
	file.IndexedAt = time.Unix(indexedAt, 0)

	return file, nil
}

// Update updates an existing file record
func (r *FileRepository) Update(file *File) error {
	query := `
		UPDATE files
		SET last_modified = ?, indexed_at = ?, file_size = ?, has_frontmatter = ?
		WHERE id = ?
	`

	_, err := r.db.Exec(query,
		file.LastModified.Unix(),
		file.IndexedAt.Unix(),
		file.FileSize,
		file.HasFrontmatter,
		file.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update file record: %w", err)
	}

	return nil
}

// Upsert creates or updates a file record based on path
func (r *FileRepository) Upsert(file *File) error {
	existing, err := r.GetByPath(file.Path)
	if err != nil {
		return fmt.Errorf("failed to check existing file: %w", err)
	}

	if existing == nil {
		return r.Create(file)
	}

	// Update existing record
	file.ID = existing.ID
	return r.Update(file)
}

// Delete removes a file record by path
func (r *FileRepository) Delete(path string) error {
	query := `DELETE FROM files WHERE path = ?`

	_, err := r.db.Exec(query, path)
	if err != nil {
		return fmt.Errorf("failed to delete file record: %w", err)
	}

	return nil
}

// List retrieves files with pagination
func (r *FileRepository) List(limit, offset int) ([]*File, error) {
	query := `
		SELECT id, path, last_modified, indexed_at, file_size, has_frontmatter
		FROM files
		ORDER BY path
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}
	defer rows.Close()

	var files []*File
	for rows.Next() {
		file := &File{}
		var lastModified, indexedAt int64

		err := rows.Scan(
			&file.ID,
			&file.Path,
			&lastModified,
			&indexedAt,
			&file.FileSize,
			&file.HasFrontmatter,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan file row: %w", err)
		}

		file.LastModified = time.Unix(lastModified, 0)
		file.IndexedAt = time.Unix(indexedAt, 0)
		files = append(files, file)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating file rows: %w", err)
	}

	return files, nil
}

// ListWithFrontmatter retrieves only files that have YAML frontmatter
func (r *FileRepository) ListWithFrontmatter() ([]*File, error) {
	query := `
		SELECT id, path, last_modified, indexed_at, file_size, has_frontmatter
		FROM files
		WHERE has_frontmatter = 1
		ORDER BY path
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to list files with frontmatter: %w", err)
	}
	defer rows.Close()

	var files []*File
	for rows.Next() {
		file := &File{}
		var lastModified, indexedAt int64

		err := rows.Scan(
			&file.ID,
			&file.Path,
			&lastModified,
			&indexedAt,
			&file.FileSize,
			&file.HasFrontmatter,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan file row: %w", err)
		}

		file.LastModified = time.Unix(lastModified, 0)
		file.IndexedAt = time.Unix(indexedAt, 0)
		files = append(files, file)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating file rows: %w", err)
	}

	return files, nil
}

// Count returns total number of files
func (r *FileRepository) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM files").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count files: %w", err)
	}
	return count, nil
}

// CountWithFrontmatter returns number of files with YAML frontmatter
func (r *FileRepository) CountWithFrontmatter() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM files WHERE has_frontmatter = 1").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count files with frontmatter: %w", err)
	}
	return count, nil
}

// NeedsReindexing checks if file needs to be re-indexed based on modification time
func (f *File) NeedsReindexing() bool {
	// Check if file exists and get current mod time
	fileInfo, err := os.Stat(f.Path)
	if err != nil {
		// File doesn't exist or can't be accessed, needs cleanup
		return true
	}

	// Re-index if file was modified after last indexing
	return fileInfo.ModTime().After(f.IndexedAt)
}

// IsStale checks if file record is stale (file no longer exists)
func (f *File) IsStale() bool {
	_, err := os.Stat(f.Path)
	return os.IsNotExist(err)
}
