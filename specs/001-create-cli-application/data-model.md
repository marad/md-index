# Data Model: CLI YAML Frontmatter Indexer

**Date**: 2025-09-25  
**Feature**: CLI YAML Frontmatter Indexer  
**Branch**: `001-create-cli-application`

## Entity Overview

The system manages three core entities with clear relationships and validation rules extracted from the functional requirements.

## Core Entities

### File Entity
**Purpose**: Represents a file in the directory with extractable YAML frontmatter

**Fields**:
- `id` (Primary Key, Integer) - Auto-incrementing unique identifier
- `path` (String, Unique, Required) - Full file system path, serves as natural key
- `last_modified` (DateTime, Required) - File system modification timestamp
- `indexed_at` (DateTime, Required) - When this file was last processed
- `file_size` (Integer, Optional) - File size in bytes for optimization
- `has_frontmatter` (Boolean, Required) - Whether YAML frontmatter was found

**Validation Rules**:
- Path must be absolute and unique (FR-012: each file unique by path)
- Path must exist in file system at time of indexing
- Indexed_at must be >= last_modified for consistency

**State Transitions**:
- NEW → INDEXED (successful processing)
- NEW → SKIPPED (no frontmatter or unreadable)
- INDEXED → REINDEXED (file modified, re-processed)

### Metadata Entity  
**Purpose**: Stores key-value pairs extracted from YAML frontmatter

**Fields**:
- `id` (Primary Key, Integer) - Auto-incrementing unique identifier
- `file_id` (Foreign Key → File.id, Required) - Reference to parent file
- `key` (String, Required) - Metadata key from YAML frontmatter
- `value` (String, Required) - Serialized metadata value 
- `value_type` (Enum, Required) - Original YAML type (string, number, boolean, array, object)
- `created_at` (DateTime, Required) - When this metadata was extracted

**Validation Rules**:
- file_id must reference existing File entity
- key cannot be empty string
- value_type must match serialized value format
- Composite uniqueness: (file_id, key) pairs must be unique

**Relationships**:
- Many-to-One with File (one file can have multiple metadata entries)
- Cascade delete when parent File is removed

### Query Entity (Logical/Runtime)
**Purpose**: Represents user search criteria and results (not persisted)

**Fields**:
- `criteria` (QueryCriteria) - Search parameters
- `results` (List<FileResult>) - Matching files with metadata
- `executed_at` (DateTime) - Query execution timestamp
- `result_count` (Integer) - Number of matches found

**QueryCriteria Structure**:
- `key_filter` (Optional<String>) - Filter by metadata key
- `value_filter` (Optional<String>) - Filter by metadata value (supports patterns)
- `key_exists` (Optional<String>) - Files that have specified key
- `file_path_pattern` (Optional<String>) - Filter by file path pattern

**FileResult Structure**:
- `path` (String) - File path
- `metadata` (Map<String, String>) - All metadata for this file
- `last_modified` (DateTime) - File modification time

## Database Schema

### SQLite Schema Definition

```sql
-- Files table stores indexed file information
CREATE TABLE files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    path TEXT NOT NULL UNIQUE,
    last_modified INTEGER NOT NULL,  -- Unix timestamp
    indexed_at INTEGER NOT NULL,     -- Unix timestamp  
    file_size INTEGER,
    has_frontmatter BOOLEAN NOT NULL DEFAULT 0
);

-- Metadata table stores extracted YAML key-value pairs
CREATE TABLE metadata (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    value_type TEXT NOT NULL CHECK(value_type IN ('string', 'number', 'boolean', 'array', 'object')),
    created_at INTEGER NOT NULL,     -- Unix timestamp
    FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE,
    UNIQUE(file_id, key)
);

-- Indexes for query performance
CREATE INDEX idx_files_path ON files(path);
CREATE INDEX idx_files_has_frontmatter ON files(has_frontmatter);
CREATE INDEX idx_metadata_file_id ON metadata(file_id);
CREATE INDEX idx_metadata_key ON metadata(key);
CREATE INDEX idx_metadata_key_value ON metadata(key, value);
CREATE INDEX idx_metadata_value_type ON metadata(value_type);
```

### Index Strategy

**Primary Indexes**:
- `idx_files_path` - Fast file lookups by path (unique constraint enforcement)
- `idx_metadata_key` - Query files by metadata key (FR-008)
- `idx_metadata_key_value` - Query files by key-value pairs (most common query pattern)

**Secondary Indexes**:
- `idx_files_has_frontmatter` - Filter files with/without frontmatter
- `idx_metadata_file_id` - Fast metadata retrieval for specific files
- `idx_metadata_value_type` - Type-specific queries

## Data Integrity

### Referential Integrity
- Foreign key constraint ensures metadata cannot exist without parent file
- Cascade delete removes all metadata when file is deleted
- Unique constraints prevent duplicate file paths and (file_id, key) pairs

### Business Rules Enforcement
- File paths must be absolute (application-level validation)
- YAML value types must match serialized format (CHECK constraint)
- Timestamps must be valid Unix timestamps (application-level validation)

### Error Handling
- Corrupted files skip metadata extraction but file record is still created with `has_frontmatter = false` (FR-007)
- Duplicate paths are handled by updating existing file record rather than creating new one
- Invalid YAML frontmatter logs warning but doesn't fail entire indexing operation

## Performance Characteristics

### Query Performance
- Key-only queries: O(log n) via `idx_metadata_key`
- Key-value queries: O(log n) via `idx_metadata_key_value`  
- File path lookups: O(log n) via `idx_files_path`
- Full metadata retrieval: O(k) where k = metadata count per file

### Storage Efficiency
- Normalized schema minimizes data duplication
- SQLite's variable-length encoding optimizes storage for different value types
- Composite indexes provide coverage for common query patterns

### Scalability Targets
- No hard limits on file count (FR-010)
- Efficient batch operations for large directory indexing
- Incremental re-indexing based on file modification times

This data model satisfies all functional requirements while providing efficient query performance and maintaining data integrity.