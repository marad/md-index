# Research Phase: CLI YAML Frontmatter Indexer

**Date**: 2025-09-25  
**Feature**: CLI YAML Frontmatter Indexer  
**Branch**: `001-create-cli-application`

## Technology Decisions

### Language/Version
**Decision**: Go 1.21+  
**Rationale**: 
- Excellent static compilation support with `CGO_ENABLED=0` for single binary distribution
- Constitutional requirement for static linking easily satisfied with Go's native capabilities
- Outstanding performance for file system operations and concurrent processing
- Rich standard library reduces external dependencies
- Strong ecosystem for YAML parsing, SQLite integration, and CLI development
- Garbage collection prevents memory issues when handling large directories
- Superior cross-platform compilation with GOOS/GOARCH
- Simple deployment and distribution model

**Alternatives considered**: 
- Rust: Excellent for static linking but steeper learning curve and more complex dependency management
- Python: Requires runtime dependencies, harder to distribute as single binary
- C++: More complex, higher risk of memory issues with large datasets

### Primary Dependencies
**Decision**: 
- `github.com/spf13/cobra` - CLI framework with subcommands and flag parsing
- `gopkg.in/yaml.v3` - YAML parsing and serialization (official Go YAML library)
- `modernc.org/sqlite` - Pure Go SQLite implementation (no CGO required for static linking)
- `github.com/spf13/viper` - Configuration management (optional config file support)
- `path/filepath` + `os` (standard library) - File system operations
- `regexp` (standard library) - YAML frontmatter boundary detection
- `log/slog` (standard library) - Structured logging (Go 1.21+)

**Rationale**: Emphasis on standard library and pure Go packages to ensure static compilation works without CGO dependencies. All dependencies are well-maintained and battle-tested in production.

**Alternatives considered**: 
- `mattn/go-sqlite3` vs `modernc.org/sqlite`: modernc.org/sqlite is pure Go and doesn't require CGO, essential for static linking
- `urfave/cli` vs `spf13/cobra`: Cobra provides better subcommand structure and integrates well with viper
- `go-yaml/yaml` vs `gopkg.in/yaml.v3`: v3 is the current maintained version with better performance

### Testing Framework
**Decision**: `go test` with additional packages:
- Standard Go testing framework for unit tests
- `github.com/stretchr/testify` - Assertions and test suites
- `os/exec` (standard library) - Testing CLI command execution
- `testing/fstest` (standard library) - In-memory file system for testing
- `t.TempDir()` (standard library) - Temporary directories for integration tests

**Rationale**: Native Go testing framework aligns perfectly with constitutional TDD requirements. Standard library provides excellent testing primitives, and testify adds convenient assertions without heavy dependencies.

**Alternatives considered**: `ginkgo/gomega` - more complex BDD framework, unnecessary for this CLI application

### Target Platform
**Decision**: Cross-platform (Linux, macOS, Windows) with static linking
**Rationale**: 
- Constitutional requirement for static binaries with minimum OS dependencies perfectly satisfied by Go's `CGO_ENABLED=0`
- CLI tools benefit from broad platform support
- Go's superior cross-compilation capabilities (`GOOS=linux GOARCH=amd64 go build`)
- SQLite pure Go implementation works across all platforms
- Single binary distribution without runtime dependencies

**Build Command**: `CGO_ENABLED=0 go build -ldflags="-s -w" -o md-index`

**Alternatives considered**: CGO-enabled build - would require platform-specific compilation and runtime dependencies

## Architecture Patterns

### YAML Frontmatter Detection
**Decision**: Regex-based boundary detection with fallback parsing
**Rationale**: 
- YAML frontmatter typically bounded by `---` markers
- Regex provides fast initial detection before expensive parsing
- Graceful handling of malformed files per requirements

**Pattern**: 
```
---
key: value
---
content...
```

### Database Schema Design
**Decision**: Normalized schema with metadata key-value storage
**Rationale**: 
- Flexible schema supports arbitrary YAML keys
- Efficient indexing for common query patterns
- Supports file path as unique identifier per requirements

**Tables**:
- `files` (id, path, last_modified, indexed_at)
- `metadata` (file_id, key, value, value_type)
- Indexes on path, key, and key+value combinations

### Error Handling Strategy
**Decision**: Fail-fast for system errors, skip-and-log for file errors
**Rationale**: 
- Constitutional requirement for reliability
- Spec requirement to skip corrupted files and log warnings
- Distinction between recoverable (bad file) vs unrecoverable (no disk space) errors

## Performance Considerations

### Directory Traversal
**Decision**: Concurrent file processing with worker pool pattern
**Rationale**: 
- Go's goroutines excel at concurrent I/O operations
- Worker pool limits resource usage while maximizing throughput
- File system operations are I/O bound and benefit significantly from concurrency
- Structured concurrency with proper error handling and cancellation
- Batched SQLite operations with transaction management

**Implementation Pattern**:
```go
// Worker pool for concurrent file processing
files := make(chan string, 100)
results := make(chan FileResult, 100)
var wg sync.WaitGroup

// Start workers
for i := 0; i < runtime.NumCPU(); i++ {
    go worker(files, results, &wg)
}
```

**Alternatives considered**: Single-threaded processing - significantly slower for large directories, doesn't leverage Go's strengths

### Memory Management
**Decision**: Streaming file processing with bounded memory usage
**Rationale**: 
- Must handle directories of any size per requirements
- Process files individually rather than loading all metadata into memory
- SQLite handles large datasets efficiently

### Query Performance
**Decision**: SQLite indexes on common query patterns
**Rationale**: 
- Primary queries likely by metadata key or key-value pairs
- SQLite query planner handles complex queries efficiently
- B-tree indexes provide O(log n) lookup performance

## Implementation Approach

### CLI Interface Design
**Commands**:
- `index <directory>` - Build/rebuild index
- `query <criteria>` - Search index  
- `info` - Show index statistics

**Rationale**: Simple, focused interface following Unix philosophy

### Configuration Management
**Decision**: CLI arguments with optional config file support
**Rationale**: 
- Most use cases need only directory path
- Config file allows advanced users to customize behavior
- No global state simplifies testing

## Quality Assurance

### Test Strategy
Following constitutional TDD requirements:
1. **Contract Tests**: CLI interface contracts (arguments, exit codes, output format)
2. **Integration Tests**: End-to-end scenarios from user stories
3. **Unit Tests**: Core business logic (YAML parsing, database operations, file handling)

### Error Recovery Testing
- Corrupted YAML files
- Permission denied scenarios
- Disk space exhaustion
- Database corruption

All NEEDS CLARIFICATION items have been researched and resolved. Ready for Phase 1 design.