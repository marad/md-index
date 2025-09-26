# Data Model: Query Negation with '!' Sign

**Feature**: Query Negation capability for md-index CLI  
**Branch**: `002-add-the-ability`  
**Date**: 2025-09-26

## Entity Changes

### Extended QueryCriteria (src/models/file.go)

**Existing Structure**:
```go
type QueryCriteria struct {
    KeyFilter       *string // Filter by metadata key
    ValueFilter     *string // Filter by metadata value  
    KeyExists       *string // Files that have specified key
    FilePathPattern *string // Filter by file path pattern
    Limit           int     // Maximum results
    Offset          int     // Pagination offset
}
```

**Extended Structure**:
```go
type QueryCriteria struct {
    // Existing positive criteria
    KeyFilter       *string // Filter by metadata key
    ValueFilter     *string // Filter by metadata value  
    KeyExists       *string // Files that have specified key
    FilePathPattern *string // Filter by file path pattern
    
    // New negative criteria
    NegatedKeyFilter       *string // Exclude files with metadata key
    NegatedValueFilter     *string // Exclude files with metadata value
    NegatedKeyExists       *string // Exclude files that have specified key  
    NegatedFilePathPattern *string // Exclude files matching path pattern
    
    // Pagination (unchanged)
    Limit  int // Maximum results
    Offset int // Pagination offset
}
```

## Field Definitions

| Field | Type | Purpose | Validation Rules |
|-------|------|---------|------------------|
| `NegatedKeyFilter` | *string | Metadata key to exclude | Must be non-empty if present |
| `NegatedValueFilter` | *string | Metadata value to exclude | Must be paired with NegatedKeyFilter |
| `NegatedKeyExists` | *string | Metadata key existence to exclude | Must be non-empty if present |
| `NegatedFilePathPattern` | *string | File path pattern to exclude | Must be valid glob pattern |

## Relationships

### Query Criteria Relationships

**Positive + Negative Criteria**: Combined with AND logic  
- Positive criteria: Files MUST match all specified conditions
- Negative criteria: Files MUST NOT match any specified conditions  
- Example: `tag:important !tag:draft` → Files WITH "important" tag AND WITHOUT "draft" tag

### Database Query Translation

**SQL Generation Pattern**:
```sql
SELECT DISTINCT f.id, f.path, f.last_modified, f.file_size
FROM files f
WHERE 1=1
  -- Positive criteria (existing)
  AND f.id IN (SELECT file_id FROM metadata WHERE key = ? AND value = ?)
  -- Negative criteria (new)  
  AND f.id NOT IN (SELECT file_id FROM metadata WHERE key = ? AND value = ?)
```

## State Transitions

### Query Parsing States

1. **Parse Query String** → Split into positive/negative terms
2. **Identify Negation** → Check for '!' prefix on each term  
3. **Validate Syntax** → Ensure no double negation (`!!key`)
4. **Populate Criteria** → Map to positive/negative fields
5. **Execute Query** → Generate SQL with AND/NOT logic

### Error States

| Error Condition | Validation Rule | Response |
|-----------------|-----------------|-----------|
| Double negation (`!!key`) | No `!` after first `!` | Validation error with clear message |
| Invalid key:value format | Must have exactly one `:` | Validation error |  
| Empty negated key | Negated key must be non-empty | Validation error |
| Malformed query | At least one valid criterion | Validation error |

## Validation Rules

### Query Syntax Validation

- **Negation Prefix**: Single `!` character only
- **Key-Value Format**: Standard `key:value` after negation prefix  
- **Path Patterns**: Valid glob patterns for `!path:pattern`
- **Key Existence**: Valid key names for `!keyname`

### Data Integrity

- **Consistency**: Cannot have both positive and negative criteria for same key-value pair
- **Completeness**: Must have at least one positive or negative criterion
- **Format**: All existing validation rules apply to negated criteria

## Performance Considerations

### Database Indexing

**Existing Indexes** (sufficient):
- `metadata(file_id, key)` - Supports both IN and NOT IN subqueries
- `files(path)` - Supports path pattern matching  
- `files(id)` - Primary key for joins

### Query Optimization

**Subquery Strategy**: Use NOT IN subqueries for negation
- Leverages existing indexes effectively
- Maintains performance with reasonable file counts
- SQL optimizer handles subquery efficiency

---
*Data model complete - ready for contract generation*