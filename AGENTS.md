# md-index Development Guidelines

Auto-generated from all feature plans. Last updated: 2025-09-25

## Active Technologies
- Go 1.21+ + cobra, yaml.v3, modernc.org/sqlite, viper, slog (stdlib) (001-create-cli-application)
- SQLite database (001-create-cli-application)

## Project Structure
```
src/
tests/
```

## Commands
go test
go build -ldflags="-s -w" (for static binary)

## Code Style
Go 1.21+: Follow standard Go conventions, use gofmt

## Recent Changes
- 001-create-cli-application: Updated to Go 1.21+ implementation (from Rust)
- 001-create-cli-application: Changed query syntax to use ':' instead of '=' (e.g. "author:John")
- 001-create-cli-application: Added Go + cobra, yaml.v3, modernc.org/sqlite, viper, slog stack

<!-- MANUAL ADDITIONS START -->
## CLI Query Syntax
- Use colon syntax: `key:value` (not `key=value`)
- Key existence: `key` (files that have the key)
- Path patterns: `path:pattern`
- Examples: `author:John`, `tags`, `path:*.md`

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
