# Research: Query Negation with '!' Sign

**Feature**: Query Negation capability for md-index CLI  
**Branch**: `002-add-the-ability`  
**Date**: 2025-09-26

## Research Findings

### Existing Query System Analysis

**Decision**: Extend current parser-based query system in `src/services/query.go:ParseQuery`  
**Rationale**: 
- Current system already handles multiple query parts and criteria combination
- Existing `QueryCriteria` struct can be extended with negation fields
- Parser already supports complex syntax with quoted values and multiple terms
- Database queries use SQL with AND conditions, easily extendable to NOT conditions

**Alternatives considered**:
- Rewrite query system: Rejected due to unnecessary complexity and breaking changes
- External query language library: Rejected to maintain static linking and simplicity

### Negation Operator Research

**Decision**: Use '!' prefix for negation (e.g., `!tag:draft`)  
**Rationale**:
- Originally considered `-` prefix but conflicts with CLI flags (`-l`, `-v`, `-f`, etc.)
- `!` is commonly used for negation in programming and search systems
- Shell handles `!` safely in quoted strings and arguments
- Consistent with boolean logic conventions

**Alternatives considered**:
- `NOT` keyword: Rejected as too verbose
- `~` prefix: Rejected as less intuitive
- `-` prefix: Rejected due to CLI flag conflicts

### Query Logic Patterns

**Decision**: Use AND logic for all criteria (positive and negative)  
**Rationale**:
- Consistent with existing query behavior  
- Users expect intersection of criteria for precise filtering
- Simpler to understand and implement

**Examples**:
- `tag:important !tag:draft` → Files tagged "important" AND NOT tagged "draft"
- `author:John !path:archive/*` → Files by John AND NOT in archive directory

### SQL Implementation Strategy

**Decision**: Extend existing SQL query building with NOT EXISTS subqueries  
**Rationale**:
- Leverages existing `buildQuery` and `buildFileQuery` functions
- NOT EXISTS provides accurate negation semantics
- Maintains performance with proper indexing
- Clean separation of positive and negative criteria

**Query Pattern**:
```sql
SELECT f.* FROM files f 
WHERE f.id IN (SELECT file_id FROM metadata WHERE key = 'tag' AND value = 'important')
  AND f.id NOT IN (SELECT file_id FROM metadata WHERE key = 'tag' AND value = 'draft')
```

### Error Handling Strategy

**Decision**: Silently ignore negation of non-existent fields, return empty results gracefully  
**Rationale**:
- Consistent with search system expectations
- Prevents false positives from validation errors
- Maintains clean user experience

**Clarifications Resolved**:
- Non-existent field handling: Ignore silently ✓
- Empty result behavior: Success with empty results ✓  
- Double negation: Return error for `!!key` ✓
- Space handling: Shell responsibility ✓
- Logical relationships: AND for all criteria ✓

## Technical Dependencies

**Go Query Parsing**: Standard library `strings` package sufficient for parsing  
**SQLite NOT EXISTS**: Supported in modernc.org/sqlite driver  
**Testing Framework**: testify for assertions, existing test structure adequate

## Implementation Complexity

**Low to Medium Complexity**:
- Query parsing extension: ~50 lines
- SQL generation updates: ~30 lines  
- New test cases: ~100 lines
- Documentation updates: ~20 lines

**Risk Factors**: 
- SQL query performance with multiple negations (mitigated by existing indexing)
- Parser complexity increase (mitigated by structured approach)

## Performance Considerations

**Query Performance**: NOT EXISTS subqueries perform well with existing indexes on `metadata(file_id, key)`  
**Memory Impact**: Minimal - no additional data structures required  
**Parsing Overhead**: Negligible - single character prefix check

---
*Research complete - all technical unknowns resolved*