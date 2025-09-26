# Quickstart Guide: CLI YAML Frontmatter Indexer

**Date**: 2025-09-25  
**Feature**: CLI YAML Frontmatter Indexer  
**Purpose**: End-to-end validation scenarios based on user stories

## Prerequisites

- `md-index` CLI tool installed and available in PATH
- Directory with sample files containing YAML frontmatter

## Test Scenario 1: Basic Indexing and Querying

_Validates: Primary user story from spec_

### Setup Test Environment

1. Create test directory:

   ```bash
   mkdir test-directory && cd test-directory
   ```

2. Create sample files with YAML frontmatter:

   ```bash
   # Create docs/guide.md
   mkdir docs
   cat > docs/guide.md << 'EOF'
   ---
   title: User Guide
   author: John Doe
   category: documentation
   tags: [guide, help]
   ---
   # User Guide
   This is the content.
   EOF

   # Create posts/welcome.md
   mkdir posts
   cat > posts/welcome.md << 'EOF'
   ---
   title: Welcome Post
   author: Jane Smith
   date: 2025-09-25
   tags: [intro, welcome]
   published: true
   ---
   # Welcome
   Welcome to our site!
   EOF

   # Create notes/personal.md
   mkdir notes
   cat > notes/personal.md << 'EOF'
   ---
   title: Personal Notes
   private: true
   ---
   Personal notes here.
   EOF
   ```

### Execute Primary User Story

**Step 1**: Index the directory

```bash
md-index index .
```

**Expected Output**:

```
Indexing directory: /current/test-directory
Found 3 files, processed 3 with frontmatter
Indexed 3 files in 0.1s
Database: .md-index.db (8 KB)
```

**Validation**:

- Exit code: 0
- Database file `.md-index.db` created
- All 3 files processed successfully

**Step 2**: Query for files by author

```bash
md-index query "author:John Doe"
```

**Expected Output**:

```
Path                          | Last Modified
------------------------------|----------------
docs/guide.md                | 2025-09-25 10:30
Found 1 file
```

**Validation**:

- Exit code: 0
- Exactly 1 result returned
- Correct file path displayed

**Step 3**: Query for files with tags

```bash
md-index query tags
```

**Expected Output**:

```
Path                          | Last Modified
------------------------------|----------------
docs/guide.md                | 2025-09-25 10:30
posts/welcome.md             | 2025-09-25 10:31
Found 2 files
```

**Validation**:

- Exit code: 0
- 2 files returned (both have tags metadata)
- Files sorted by path

**Step 4**: View index information

```bash
md-index info
```

**Expected Output**:

```
Index Information
-----------------
Database: /current/test-directory/.md-index.db (8 KB)
Total files: 3
Files with frontmatter: 3
Unique metadata keys: 6
Last updated: 2025-09-25 10:30:00

Top metadata keys:
  title: 3 files
  author: 2 files
  tags: 2 files
  category: 1 file
  date: 1 file
  published: 1 file
  private: 1 file
```

**Validation**:

- Exit code: 0
- Statistics match expected counts
- All metadata keys identified

## Test Scenario 2: Edge Case Handling

_Validates: Edge cases from spec_

### Setup Additional Test Files

1. Create file without YAML frontmatter:

   ```bash
   cat > plain.txt << 'EOF'
   This file has no YAML frontmatter.
   Just plain text content.
   EOF
   ```

2. Create file with corrupted YAML:

   ```bash
   cat > corrupted.md << 'EOF'
   ---
   title: Broken YAML
   invalid: [unclosed array
   author: Test
   ---
   Content here.
   EOF
   ```

3. Create empty file:
   ```bash
   touch empty.md
   ```

### Execute Edge Case Tests

**Step 1**: Re-index with new files

```bash
md-index index . --verbose
```

**Expected Output**:

```
Indexing directory: /current/test-directory
Processed: docs/guide.md (4 metadata keys)
Processed: posts/welcome.md (5 metadata keys)
Processed: notes/personal.md (2 metadata keys)
Skipped: plain.txt (no frontmatter)
Warning: corrupted.md (invalid YAML frontmatter)
Skipped: empty.md (no frontmatter)
Found 6 files, processed 3 with frontmatter
Indexed 3 files in 0.1s
Database: .md-index.db (8 KB)
```

**Validation**:

- Exit code: 0 (success despite warnings)
- Verbose output shows individual file processing
- Warning logged for corrupted YAML
- Plain text files skipped gracefully

**Step 2**: Query with no results

```bash
md-index query "author:Nonexistent"
```

**Expected Output**:

```
Path                          | Last Modified
------------------------------|----------------
Found 0 files
```

**Validation**:

- Exit code: 0 (query succeeded, just no results)
- Clear indication of 0 results

**Step 3**: Invalid query syntax

```bash
md-index query "invalid:syntax:"
```

**Expected Output** (to stderr):

```
Error: Invalid query syntax: 'invalid:syntax:'
Usage: md-index query <CRITERIA>
```

**Validation**:

- Exit code: 1
- Clear error message
- Usage hint provided

## Test Scenario 3: Different Output Formats

_Validates: Output format options_

**Step 1**: JSON output format

```bash
md-index query "tags" --output-format json
```

**Expected Output**:

```json
{
  "query": "tags",
  "results": [
    {
      "path": "docs/guide.md",
      "last_modified": "2025-09-25T10:30:00Z",
      "metadata": {
        "title": "User Guide",
        "author": "John Doe",
        "category": "documentation",
        "tags": ["guide", "help"]
      }
    },
    {
      "path": "posts/welcome.md",
      "last_modified": "2025-09-25T10:31:00Z",
      "metadata": {
        "title": "Welcome Post",
        "author": "Jane Smith",
        "date": "2025-09-25",
        "tags": ["intro", "welcome"],
        "published": true
      }
    }
  ],
  "count": 2
}
```

**Validation**:

- Valid JSON format
- All metadata included
- Correct result count

**Step 2**: Paths-only format

```bash
md-index query "author" --output-format paths
```

**Expected Output**:

```
docs/guide.md
posts/welcome.md
```

**Validation**:

- Only file paths returned
- One path per line
- No headers or formatting

## Success Criteria

All test scenarios must pass with:

- ✅ Correct exit codes for all commands
- ✅ Expected output formats and content
- ✅ Proper error handling for edge cases
- ✅ Database correctly created and populated
- ✅ Query results match expected files
- ✅ Verbose logging shows appropriate detail
- ✅ Graceful handling of corrupted/missing files

## Cleanup

```bash
rm -rf test-directory/
```

This quickstart guide serves as both user documentation and integration test specification, ensuring the CLI tool meets all functional requirements from the specification.
