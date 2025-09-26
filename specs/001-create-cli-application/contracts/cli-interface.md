# CLI Interface Contracts

**Date**: 2025-09-25  
**Feature**: CLI YAML Frontmatter Indexer  
**Type**: Command Line Interface Specification

## Command: `md-index index`

### Synopsis
```
md-index index [OPTIONS] <DIRECTORY>
```

### Description
Recursively scans the specified directory for files with YAML frontmatter, extracts metadata, and builds/updates the SQLite index.

### Arguments
- `<DIRECTORY>` (Required) - Path to directory to index recursively

### Options
- `--database-path <PATH>` - Path to SQLite database file (default: `.md-index.db`)
- `--force-rebuild` - Rebuild index from scratch, ignoring existing data
- `--verbose` - Enable verbose logging
- `--quiet` - Suppress all output except errors
- `--dry-run` - Show what would be indexed without making changes

### Exit Codes
- `0` - Success, indexing completed
- `1` - General error (invalid arguments, file system errors)
- `2` - Database error (cannot create/access database)
- `3` - Permission denied (cannot read directory or files)

### Output Format
**Standard Operation**:
```
Indexing directory: /path/to/directory
Found 150 files, processed 89 with frontmatter
Indexed 89 files in 1.2s
Database: .md-index.db (125 KB)
```

**Verbose Mode** (additional lines):
```
Processed: /path/to/file1.md (3 metadata keys)
Skipped: /path/to/file2.txt (no frontmatter)
Warning: /path/to/corrupted.md (invalid YAML)
```

**Quiet Mode** (no output unless error)

### Error Handling
- Invalid directory path → Exit 1, error message to stderr
- Permission denied → Exit 3, error message to stderr
- Database creation failure → Exit 2, error message to stderr
- Individual file read errors → Warning logged, continue processing

## Command: `md-index query`

### Synopsis
```
md-index query [OPTIONS] <CRITERIA>
```

### Description
Searches the index for files matching the specified metadata criteria.

### Arguments
- `<CRITERIA>` (Required) - Query criteria in format `key=value`, `key` (key exists), or `path:pattern`

### Options
- `--database-path <PATH>` - Path to SQLite database file (default: `.md-index.db`)
- `--output-format <FORMAT>` - Output format: table (default), json, paths
- `--limit <N>` - Maximum number of results to return
- `--show-metadata` - Include metadata in output (table format only)

### Exit Codes
- `0` - Success, query completed (results may be empty)
- `1` - General error (invalid query syntax)
- `2` - Database error (cannot access database)
- `4` - Database not found (need to run index first)

### Query Syntax
- `key:value` - Files with metadata key matching exact value
- `key` - Files that have the specified metadata key
- `path:pattern` - Files with path matching glob pattern
- Multiple criteria separated by spaces (AND logic)

### Output Formats

**Table Format** (default):
```
Path                          | Last Modified
------------------------------|----------------
/docs/guide.md               | 2025-09-25 10:30
/posts/welcome.md            | 2025-09-24 15:22
Found 2 files
```

**Table Format with Metadata**:
```
Path                          | Last Modified    | Metadata
------------------------------|------------------|------------------
/docs/guide.md               | 2025-09-25 10:30 | title="User Guide", author="John"
/posts/welcome.md            | 2025-09-24 15:22 | title="Welcome", tags=["intro"]
Found 2 files
```

**JSON Format**:
```json
{
  "query": "author:John",
  "results": [
    {
      "path": "/docs/guide.md",
      "last_modified": "2025-09-25T10:30:00Z",
      "metadata": {
        "title": "User Guide",
        "author": "John",
        "tags": ["documentation"]
      }
    }
  ],
  "count": 1
}
```

**Paths Format**:
```
/docs/guide.md
/posts/welcome.md
```

### Error Handling
- Database file not found → Exit 4, suggest running index command
- Invalid query syntax → Exit 1, show syntax help
- Database corruption → Exit 2, suggest rebuilding index

## Command: `md-index info`

### Synopsis
```
md-index info [OPTIONS]
```

### Description
Shows statistics and information about the current index.

### Options
- `--database-path <PATH>` - Path to SQLite database file (default: `.md-index.db`)

### Exit Codes
- `0` - Success, information displayed
- `2` - Database error (cannot access database)
- `4` - Database not found

### Output Format
```
Index Information
-----------------
Database: /path/to/.md-index.db (125 KB)
Total files: 150
Files with frontmatter: 89
Unique metadata keys: 15
Last updated: 2025-09-25 10:30:00

Top metadata keys:
  title: 89 files
  author: 67 files
  tags: 45 files
  date: 42 files
  category: 23 files
```

## Global Options
- `--help` - Show help information
- `--version` - Show version information

## Environment Variables
- `MD_INDEX_DATABASE` - Default database path (overridden by --database-path)
- `MD_INDEX_LOG_LEVEL` - Log level: error, warn, info, debug, trace

## Contract Validation
These contracts will be validated by contract tests that verify:
1. Command parsing and argument validation
2. Exit codes for various error conditions  
3. Output format consistency
4. Error message clarity and helpfulness
5. Option interaction behavior