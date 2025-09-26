# Quickstart: Query Negation with '!' Sign

**Feature**: Query negation capability for md-index CLI  
**Time**: 5-10 minutes  
**Prerequisites**: md-index installed with indexed files

## Quick Test Scenarios

### Scenario 1: Basic Negation
**Goal**: Exclude files with specific tag

```bash
# Setup: Index some test files
echo -e '---\ntag: draft\n---\nDraft content' > draft.md
echo -e '---\ntag: published\n---\nPublished content' > published.md
md-index index .

# Test: Find files that aren't drafts
md-index query "!tag:draft"
```

**Expected**: Shows published.md, not draft.md

### Scenario 2: Combined Positive + Negative
**Goal**: Files with one tag but not another

```bash
# Setup: Create files with multiple tags
echo -e '---\ntags: [tutorial, draft]\n---\nTutorial draft' > tutorial-draft.md  
echo -e '---\ntags: [tutorial, ready]\n---\nReady tutorial' > tutorial-ready.md
md-index index .

# Test: Find ready tutorials (not drafts)
md-index query "tags:tutorial !tags:draft"
```

**Expected**: Shows tutorial-ready.md, not tutorial-draft.md

### Scenario 3: Path Negation  
**Goal**: Exclude files from specific directories

```bash
# Setup: Create files in different directories
mkdir -p docs archive
echo -e '---\ntitle: Active Doc\n---\nContent' > docs/active.md
echo -e '---\ntitle: Old Doc\n---\nContent' > archive/old.md
md-index index .

# Test: Find docs not in archive
md-index query "!path:archive/*"
```

**Expected**: Shows docs/active.md, not archive/old.md

### Scenario 4: Key Existence Negation
**Goal**: Exclude files that have specific metadata keys

```bash
# Setup: Files with and without publish date
echo -e '---\ntitle: Draft Article\n---\nContent' > no-date.md
echo -e '---\ntitle: Published\npublished: 2025-01-01\n---\nContent' > with-date.md
md-index index .

# Test: Find files without publish date
md-index query "!published"
```

**Expected**: Shows no-date.md, not with-date.md

## Validation Tests

### Syntax Validation
```bash  
# Test: Double negation should fail
md-index query "!!tag:draft"
# Expected: Error about invalid double negation

# Test: Empty negated key should fail  
md-index query "!:"
# Expected: Error about invalid format

# Test: Valid complex query should work
md-index query "author:John !status:archived path:docs/*"
# Expected: Success with appropriate results
```

### Format Output Tests
```bash
# Test: JSON format with negation
md-index query "!tag:draft" --format=json
# Expected: Valid JSON with results

# Test: Paths only with negation  
md-index query "!path:*.tmp" --paths-only
# Expected: File paths only, no temp files

# Test: Verbose output with negation
md-index query "tag:important !tag:draft" --verbose
# Expected: Detailed table with metadata
```

### Edge Cases
```bash
# Test: All files negated (should return empty)
md-index query "!*"
# Expected: "No files found matching query"

# Test: Non-existent negated field (should ignore)
md-index query "!nonexistent:value"  
# Expected: All files (negation ignored silently)

# Test: Mixed existing/non-existing negation
md-index query "tag:important !nonexistent:value"
# Expected: Files with important tag (nonexistent negation ignored)
```

## Performance Validation

### Query Speed Test
```bash
# Test: Measure query performance with negation
time md-index query "tag:tutorial !path:archive/*"
# Expected: <100ms execution time

# Test: Complex negated query performance
time md-index query "author:John !category:old !status:draft !path:temp/*"
# Expected: <200ms execution time, reasonable memory usage
```

### Result Accuracy Test
```bash
# Manual verification: Count files manually vs query results
ls docs/*.md | wc -l  # Manual count
md-index query "path:docs/* !path:docs/draft*" --format=paths | wc -l  # Query count
# Expected: Query count ≤ Manual count (negation should reduce results)
```

## Integration Validation

### Backwards Compatibility
```bash
# Test: Existing queries still work identically
md-index query "tag:tutorial"
md-index query "author:John path:docs/*"
md-index query "published"
# Expected: Identical behavior to pre-negation version
```

### Shell Integration
```bash
# Test: Quoted negation
md-index query "!tag:draft"

# Test: Multiple arguments with negation
md-index query tag:ready !tag:draft

# Test: Complex quoted query
md-index query "author:\"John Doe\" !path:archive/*"
# Expected: All work correctly with proper argument parsing
```

## Success Criteria

✅ **Basic Negation**: `!key:value` excludes matching files  
✅ **Key Negation**: `!key` excludes files with key  
✅ **Path Negation**: `!path:pattern` excludes matching paths  
✅ **Combined Logic**: Positive AND negative criteria work together  
✅ **Error Handling**: Invalid syntax shows helpful errors  
✅ **Performance**: Queries execute in <100ms  
✅ **Backwards Compatibility**: Existing queries unchanged  
✅ **Output Formats**: All formats work with negation  

---
*Quickstart complete - ready for implementation*