# CLI Contract: Query Command Negation Support

**Command**: `md-index query`  
**Feature**: Query Negation with '!' Sign  
**Branch**: `002-add-the-ability`

## Command Interface Contract

### Syntax (Unchanged)
```bash
md-index query [flags] <search-terms>
```

### Flags (Unchanged)
All existing flags retain identical behavior:
- `-l, --limit int` - Maximum results
- `-o, --offset int` - Pagination offset  
- `-f, --format string` - Output format (table,json,csv,paths)
- `-p, --paths-only` - Show paths only
- `-v, --verbose` - Detailed information
- `-m, --metadata` - Include metadata

## New Query Syntax Support

### Negation Syntax
- `!key:value` - Exclude files with metadata key matching value
- `!key` - Exclude files that have the specified key
- `!path:pattern` - Exclude files matching path pattern

### Combined Queries  
- `tag:important !tag:draft` - Files tagged important but not draft
- `author:John !path:archive/*` - Files by John not in archive
- `!published:false tags` - Files with tags that aren't marked unpublished

## Input/Output Contracts

### Valid Inputs
```bash
md-index query "tag:tutorial !tag:draft"
md-index query "!path:*.tmp"  
md-index query "author:John !category:archived"
md-index query "tags !status:deleted"
```

### Expected Outputs (Table Format)
```
Query: tag:tutorial !tag:draft
Results: 5 of 5 total (executed in 12ms)

Path                    Modified    Size      Metadata
----                    --------    ----      --------
docs/getting-started.md 2025-09-25  2.1KB     tag:tutorial, author:John
guides/quickstart.md    2025-09-24  1.8KB     tag:tutorial, category:guide
...
```

### Error Outputs
```bash
# Double negation
$ md-index query "!!tag:draft"
Error: invalid double negation: !!tag:draft
Try: Check your query syntax. Use 'md-index query examples' for help

# Invalid syntax  
$ md-index query "!tag:"
Error: invalid key:value format: '!tag:'
Try: Check your query syntax. Use 'md-index query examples' for help
```

## Behavior Contracts

### Success Cases
- **Empty Results**: Exit code 0, show "No files found matching query"
- **Normal Results**: Exit code 0, display results in requested format
- **Pagination**: Works identically with negated queries

### Error Cases  
- **Parse Errors**: Exit code 1, show error with recovery suggestion
- **Database Errors**: Exit code 1, show error with recovery suggestion
- **Invalid Flags**: Exit code 1, show usage help

### Performance Contract
- **Response Time**: <100ms for typical negated queries
- **Memory Usage**: No significant increase vs non-negated queries
- **Database Load**: Comparable to equivalent positive queries

## Examples Integration

### Updated Examples Output
```bash
$ md-index query examples
Query Examples:
  author:"John Doe"       - Files authored by John Doe
  tags                    - Files that have a tags field  
  path:*.md               - All markdown files
  author:John tags        - Files by John that have tags (AND logic)
  !tag:draft              - Files that don't have draft tag
  tag:ready !path:archive/* - Ready files not in archive
  !published:false        - Files that aren't marked unpublished
```

## Shell Integration Contract

### Argument Handling
- **Quoted Arguments**: `"!tag:draft"` - Shell passes as single argument
- **Unquoted Arguments**: `!tag:draft` - Shell may interpret `!`, recommend quotes
- **Multiple Arguments**: `tag:important !tag:draft` - Passed as separate arguments, joined by CLI

### Special Characters
- **Exclamation Mark**: Safe in quotes, may need escaping without quotes depending on shell
- **Recommendation**: Always quote complex queries for consistency

## Backwards Compatibility Contract

### Existing Queries (UNCHANGED)
- All current query syntax works identically
- No changes to flag behavior
- No changes to output formats
- Existing scripts and workflows unaffected

### New Features (ADDITIVE ONLY)
- Negation syntax is purely additive
- No breaking changes to any existing functionality
- Opt-in usage of new negation capabilities

---
*CLI contract complete - ready for test generation*