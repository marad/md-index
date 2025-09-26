# md-index

A fast and flexible CLI tool for indexing and searching markdown files with YAML frontmatter.

## Features

- **Fast Indexing**: Concurrent file processing with configurable workers
- **Flexible Search**: Query by metadata fields using intuitive syntax
- **Multiple Formats**: Output results as tables, JSON, CSV, or file paths only
- **Rich Metadata**: Extract and index YAML frontmatter from markdown files
- **Cross-Platform**: Static binaries for Linux, macOS, and Windows
- **Configuration**: Support for config files, environment variables, and CLI flags
- **Database Stats**: View indexing statistics and database health

## Installation

### Pre-built Binaries

Download the latest release for your platform from the releases page.

### Build from Source

```bash
# Clone the repository
git clone <repository-url>
cd md-index

# Build with make (recommended)
make build          # Regular build
make build-static   # Static binary
make build-all      # All platforms

# Or build directly with go
go build -o bin/md-index ./cmd/md-index
```

## Quick Start

```bash
# Index markdown files in a directory
md-index index ./docs

# Search by author
md-index query author:"John Doe"

# Find files with tags
md-index query tags

# Exclude draft files
md-index query '!tag:draft'

# Search with wildcards
md-index query path:*.md

# Show database information
md-index info
```

## Commands

### `index` - Index Files

Index markdown files in a directory and extract their YAML frontmatter.

```bash
md-index index [directory] [flags]

Flags:
  -f, --force       Force reindexing of all files
  -w, --workers int Set number of worker goroutines (default from config)
  -r, --recursive   Index directories recursively (default true)
```

Examples:
```bash
# Index current directory
md-index index .

# Force reindex with more workers
md-index index ./docs --force --workers 8

# Index non-recursively
md-index index ./posts --recursive=false
```

### `query` - Search Files

Search indexed files using flexible query syntax.

```bash
md-index query [query] [flags]

Flags:
  -f, --format string   Output format: table, json, csv, paths (default "table")
  -l, --limit int      Maximum number of results (default from config)
  -o, --offset int     Number of results to skip (default 0)
  -p, --paths-only     Show file paths only
  -m, --metadata       Include metadata in output
```

#### Query Syntax

- **Field search**: `key:value` - Find files where key equals value
- **Field existence**: `key` - Find files that have the specified key
- **Path patterns**: `path:pattern` - Match file paths with wildcards
- **Negation**: `!key` or `!key:value` - Exclude files matching criteria
- **Text search**: `"search term"` - Search in content or values

Examples:
```bash
# Find by author
md-index query author:"Jane Smith"

# Find files with tags
md-index query tags

# Exclude draft files
md-index query '!tag:draft'

# Exclude files in temp directories
md-index query '!path:*temp/*'

# Find by multiple criteria  
md-index query 'author:John AND tags:tutorial'

# Path-based search
md-index query path:docs/*.md

# Output as JSON
md-index query tags --format json

# Get only file paths
md-index query author:John --paths-only
```

### `info` - Database Information

Show database statistics and health information.

```bash
md-index info [flags]

Flags:
  -d, --detailed   Show detailed statistics
```

### `version` - Version Information

Show version and build information.

```bash
md-index version [flags]

Flags:
  -s, --short   Show only version number
```

## Configuration

md-index supports configuration through:

1. **Configuration files** (`.md-index.yaml` in home directory or current directory)
2. **Environment variables** (prefixed with `MD_INDEX_`)
3. **Command-line flags**

### Configuration File

Create `.md-index.yaml` in your home directory or project directory:

```yaml
# Database configuration
database:
  path: "~/.md-index.db"     # Database file location
  timeout: "30s"             # Database operation timeout

# Indexing configuration
index:
  recursive: true            # Index directories recursively
  pattern: "*.md"           # File pattern to match
  workers: 4                # Number of worker goroutines
  force: false              # Force reindexing of all files
  max_file_size: "10MB"     # Maximum file size to index
  skip_hidden: true         # Skip hidden files and directories
  follow_symlinks: false    # Follow symbolic links

# Query configuration
query:
  limit: 100                # Default result limit
  offset: 0                 # Default result offset
  format: "table"           # Default output format
  paths_only: false         # Show only file paths by default
  metadata: false           # Include metadata by default

# Output configuration
output:
  color: "auto"             # Color output: auto, always, never
  pager: "auto"             # Use pager: auto, always, never

# Logging configuration
log:
  level: "info"             # Log level: debug, info, warn, error
  format: "text"            # Log format: text, json
```

### Environment Variables

All configuration options can be set via environment variables:

```bash
export MD_INDEX_DATABASE_PATH="./custom.db"
export MD_INDEX_INDEX_WORKERS="8"
export MD_INDEX_QUERY_LIMIT="50"
export MD_INDEX_LOG_LEVEL="debug"
export MD_INDEX_VERBOSE="true"
```

### Global Flags

These flags are available for all commands:

```bash
  --config string   Config file (default is $HOME/.md-index.yaml)
  --db-dir string   Database directory (default is $HOME)
  -v, --verbose     Verbose output
```

## Development

### Prerequisites

- Go 1.21 or later
- Make (optional, but recommended)

### Building

```bash
# Regular development build
make dev

# Run tests
make test
make test-unit
make test-integration
make test-contract

# Code quality checks
make lint
make format
make check

# Static binary (for distribution)
make build-static

# Multi-platform builds
make build-all
```

### Build Targets

The Makefile provides comprehensive build targets:

- `dev` - Quick development build with race detection
- `build` - Optimized build with version info
- `build-static` - Static binary with CGO disabled
- `build-all` - Cross-compile for all supported platforms
- `test` - Run all tests
- `test-unit` - Run unit tests only
- `test-integration` - Run integration tests
- `test-contract` - Run contract tests
- `lint` - Run golangci-lint
- `format` - Format code with gofmt
- `security` - Run security checks with gosec
- `clean` - Clean build artifacts
- `release` - Full release build with tests and cross-compilation

### Project Structure

```
├── cmd/md-index/           # Main application entry point
├── src/
│   ├── cli/               # CLI command definitions
│   ├── database/          # Database connection and schema
│   ├── models/            # Data models (File, Metadata)
│   ├── services/          # Business logic (indexer, parser, query)
│   └── utils/             # Utilities (logging)
├── tests/
│   ├── unit/              # Unit tests
│   ├── integration/       # Integration tests
│   └── contract/          # Contract tests (CLI interface)
├── test-docs/             # Test data for development
├── specs/                 # Feature specifications
└── .specify/              # Development tools and templates
```

### Testing

The project includes comprehensive test coverage:

- **Unit Tests**: Test individual components and functions
- **Integration Tests**: Test component interactions and workflows
- **Contract Tests**: Test CLI interface and behavior

```bash
# Run all tests
make test

# Run specific test types
make test-unit          # Unit tests only
make test-integration   # Integration tests only
make test-contract      # CLI contract tests only

# Run with coverage
make test-coverage
```

## Architecture

md-index is built with the following architecture:

- **CLI Layer**: Cobra-based command-line interface with rich help and validation
- **Service Layer**: Core business logic for indexing, parsing, and querying
- **Data Layer**: SQLite database with efficient schema and indexing
- **Models**: Clean data structures for files and metadata
- **Configuration**: Viper-based configuration with multiple sources

### Key Technologies

- **Go 1.21+**: Modern Go with generics and improved performance
- **Cobra**: Feature-rich CLI framework
- **Viper**: Configuration management with multiple sources
- **SQLite**: Embedded database via modernc.org/sqlite (pure Go)
- **YAML**: Frontmatter parsing with yaml.v3

## Performance

md-index is designed for performance:

- **Concurrent Processing**: Configurable worker goroutines for parallel file processing
- **Efficient Database**: SQLite with optimized indexes and queries
- **Incremental Indexing**: Only reprocess modified files
- **Memory Efficient**: Streaming file processing to handle large repositories
- **Static Binary**: No runtime dependencies, fast startup

## License

[Add your license information here]

## Contributing

[Add contribution guidelines here]