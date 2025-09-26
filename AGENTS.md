# md-index Development Guidelines

Auto-generated from all feature plans. Last updated: 2025-09-26

## Active Technologies
- Go 1.21+ + cobra, yaml.v3, modernc.org/sqlite, viper, slog (stdlib) (001-create-cli-application)
- SQLite database with modernc.org/sqlite (pure Go, no CGO)
- Makefile-based build system with multi-platform support
- Comprehensive test suite (unit, integration, contract tests)
- Go 1.25.1 + cobra (CLI), viper (config), modernc.org/sqlite (pure Go SQLite), slog (logging) (002-add-the-ability)
- SQLite database with pure Go driver (no CGO dependencies) (002-add-the-ability)

## Project Structure
```
cmd/md-index/           # Main application entry point
src/
  cli/                  # CLI commands and interface
  database/            # Database connection and schema
  models/              # Data models (File, Metadata)  
  services/            # Business logic (indexer, parser, query)
  utils/               # Utilities and helpers
tests/
  unit/                # Unit tests
  integration/         # Integration tests
  contract/            # CLI contract tests
```

## Commands
make build              # Standard build with version info
make build-static       # Static binary (CGO_ENABLED=0)
make build-all          # Multi-platform cross-compilation
make dev               # Quick development build
make test              # Run all tests
make test-unit         # Unit tests only
make lint              # Code quality checks
make clean             # Clean build artifacts

## Build System
- **Static Linking**: CGO_ENABLED=0 for dependency-free binaries
- **Version Injection**: Build-time variables for version, commit, build time
- **Multi-Platform**: darwin/linux/windows on amd64/arm64
- **Optimization**: -ldflags="-s -w" for smaller binaries

## Recent Changes
- 002-add-the-ability: Added Go 1.25.1 + cobra (CLI), viper (config), modernc.org/sqlite (pure Go SQLite), slog (logging)
- Phase 3.4-3.5 Integration Complete: Unit tests fixed, build system implemented
- Added comprehensive Makefile with 20+ build targets
- **Query Negation Feature**: Implemented `!` prefix syntax for excluding files from search results (2025-09-26)

<!-- MANUAL ADDITIONS START -->
## CLI Query Syntax
- Use colon syntax: `key:value` (not `key=value`)
- Key existence: `key` (files that have the key)
- Path patterns: `path:pattern`
- **Negation**: `!key` or `!key:value` (exclude files matching criteria)
- Examples: `author:John`, `tags`, `path:*.md`, `!tag:draft`, `!path:*temp/*`

## Build Configuration
- Static linking: `CGO_ENABLED=0 go build`
- Cross-compilation: `GOOS=linux GOARCH=amd64 go build`
- Dependencies: Use pure Go packages (modernc.org/sqlite, not mattn/go-sqlite3)

## Architecture
- CLI tool with SQLite backend
- Concurrent file processing with goroutines
- YAML frontmatter extraction with `---` delimiters
- Commands: index, query, info
<!-- MANUAL ADDITIONS END -->
