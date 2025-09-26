# Query Service Contract: Negation Support

**Service**: QueryEngine  
**Feature**: Query Negation with '!' Sign  
**Branch**: `002-add-the-ability`  

## Method Contracts

### ParseQuery(queryString string) (*QueryCriteria, error)

**Purpose**: Parse query string with negation support into structured criteria

**Input Contract**:
```go
queryString string // Query with optional negation prefixes
```

**Valid Input Examples**:
- `"tag:important !tag:draft"`
- `"!path:archive/*"`  
- `"author:John !category:old"`
- `"tags !published:false"`

**Output Contract**:
```go
*QueryCriteria {
    // Positive criteria (unchanged)
    KeyFilter       *string
    ValueFilter     *string
    KeyExists       *string  
    FilePathPattern *string
    
    // Negative criteria (new)
    NegatedKeyFilter       *string
    NegatedValueFilter     *string
    NegatedKeyExists       *string
    NegatedFilePathPattern *string
    
    Limit  int
    Offset int
}
```

**Error Conditions**:
- Empty query string → `"empty query string"`
- Double negation `!!key` → `"invalid double negation: !!key"`
- Malformed syntax → `"invalid key:value format: 'term'"`
- No valid criteria → `"no valid search criteria found in query"`

**Examples**:

Input: `"tag:important !tag:draft"`  
Output: 
```go
&QueryCriteria{
    KeyFilter: &"tag",
    ValueFilter: &"important", 
    NegatedKeyFilter: &"tag",
    NegatedValueFilter: &"draft"
}
```

Input: `"!path:*.tmp"`  
Output:
```go
&QueryCriteria{
    NegatedFilePathPattern: &"*.tmp"
}
```

### ExecuteQuery(queryString string, limit, offset int) (*QueryResults, error)

**Purpose**: Execute query with negation support and return results

**Input Contract**:
```go
queryString string // Query string with optional negation
limit       int    // Maximum results (0 = default 100)
offset      int    // Pagination offset
```

**Output Contract**:
```go
*QueryResults {
    Query      string         // Original query string
    Criteria   *QueryCriteria // Parsed criteria with negation
    Results    []*QueryResult // Matching files
    Count      int            // Number of results returned
    TotalCount int            // Total matches (for pagination)
    ExecutedAt time.Time      // Execution timestamp
    Duration   time.Duration  // Query execution time
}
```

**Behavior Contract**:
- AND logic: All positive criteria AND none of negative criteria
- Non-existent negated fields: Ignored silently (no error)
- Empty results: Success with Count=0, empty Results array
- Performance: <100ms for typical queries

**Error Conditions**:
- Parse errors → Forwarded from ParseQuery
- Database errors → `"database query failed: %w"`
- Invalid pagination → `"offset/limit cannot be negative"`

## SQL Generation Contract

### buildQuery(criteria *QueryCriteria) (string, []any)

**Purpose**: Generate SQL with negation support

**Input**: QueryCriteria with positive and/or negative criteria  
**Output**: SQL query string with parameter placeholders and argument array

**SQL Pattern**:
```sql
SELECT f.id, f.path, f.last_modified, f.file_size,
       m.key, m.value, m.value_type
FROM (
    SELECT id, path, last_modified, file_size FROM files
    WHERE 1=1
    -- Positive criteria
    AND id IN (SELECT file_id FROM metadata WHERE key = ? AND value LIKE ?)
    -- Negative criteria  
    AND id NOT IN (SELECT file_id FROM metadata WHERE key = ? AND value LIKE ?)
    ORDER BY path
    LIMIT ? OFFSET ?
) f
LEFT JOIN metadata m ON f.id = m.file_id
ORDER BY f.path, m.key
```

**Negation SQL Patterns**:
- `!key:value` → `AND id NOT IN (SELECT file_id FROM metadata WHERE key = ? AND value LIKE ?)`
- `!key` → `AND id NOT IN (SELECT file_id FROM metadata WHERE key = ?)`  
- `!path:pattern` → `AND path NOT LIKE ?`

## Backwards Compatibility Contract

**Existing Query Behavior**: UNCHANGED  
- All current query syntax continues to work
- No breaking changes to QueryCriteria public interface
- Existing tests pass without modification

**New Query Behavior**: ADDITIVE  
- Queries without `!` prefix behave identically to before
- New negation syntax is opt-in only

---
*Contract complete - ready for test generation*