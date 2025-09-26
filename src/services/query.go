package services

import (
	"database/sql"
	"fmt"
	"log/slog"
	"md-index/src/models"
	"regexp"
	"strings"
	"time"
)

// QueryCriteria represents search criteria
type QueryCriteria struct {
	KeyFilter       *string `json:"key_filter,omitempty"`        // Filter by metadata key
	ValueFilter     *string `json:"value_filter,omitempty"`      // Filter by metadata value
	KeyExists       *string `json:"key_exists,omitempty"`        // Files that have specified key
	FilePathPattern *string `json:"file_path_pattern,omitempty"` // Filter by file path pattern
	Limit           int     `json:"limit,omitempty"`             // Maximum results
	Offset          int     `json:"offset,omitempty"`            // Pagination offset
}

// QueryResult represents a file result with metadata
type QueryResult struct {
	Path         string         `json:"path"`
	LastModified time.Time      `json:"last_modified"`
	Metadata     map[string]any `json:"metadata"`
	FileSize     *int64         `json:"file_size,omitempty"`
}

// QueryResults contains the results of a query operation
type QueryResults struct {
	Query      string         `json:"query"`
	Criteria   *QueryCriteria `json:"criteria"`
	Results    []*QueryResult `json:"results"`
	Count      int            `json:"count"`
	TotalCount int            `json:"total_count,omitempty"` // Total matches (for pagination)
	ExecutedAt time.Time      `json:"executed_at"`
	Duration   time.Duration  `json:"duration"`
}

// QueryEngine handles search operations
type QueryEngine struct {
	db           *sql.DB
	fileRepo     *models.FileRepository
	metadataRepo *models.MetadataRepository
	logger       *slog.Logger
}

// NewQueryEngine creates a new QueryEngine instance
func NewQueryEngine(db *sql.DB, logger *slog.Logger) *QueryEngine {
	if logger == nil {
		logger = slog.Default()
	}

	return &QueryEngine{
		db:           db,
		fileRepo:     models.NewFileRepository(db),
		metadataRepo: models.NewMetadataRepository(db),
		logger:       logger,
	}
}

// ParseQuery parses a query string into QueryCriteria
// Supported formats:
// - key:value - Files with metadata key matching exact value
// - key - Files that have the specified metadata key
// - path:pattern - Files with path matching glob pattern
// - * - All files
func (q *QueryEngine) ParseQuery(queryString string) (*QueryCriteria, error) {
	queryString = strings.TrimSpace(queryString)
	if queryString == "" {
		return nil, fmt.Errorf("empty query string")
	}

	criteria := &QueryCriteria{}

	// Handle special case: "*" means all files
	if queryString == "*" {
		// Return criteria that matches all files - no filters
		return criteria, nil
	}

	// Parse query with quote support
	parts, err := parseQueryParts(queryString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse query: %w", err)
	}

	for _, part := range parts {
		part = strings.TrimSpace(part)

		if strings.Contains(part, ":") {
			// key:value or path:pattern format
			colonIndex := strings.Index(part, ":")
			key := part[:colonIndex]
			value := part[colonIndex+1:]

			if key == "" || value == "" {
				return nil, fmt.Errorf("invalid key:value format: '%s'", part)
			}

			// Remove quotes from value if present
			if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
				value = value[1 : len(value)-1]
			}

			if key == "path" {
				criteria.FilePathPattern = &value
			} else {
				criteria.KeyFilter = &key
				criteria.ValueFilter = &value
			}
		} else {
			// Key existence format
			criteria.KeyExists = &part
		}
	}

	// Validate that we have at least one criterion (except for "*" case)
	if criteria.KeyFilter == nil && criteria.KeyExists == nil && criteria.FilePathPattern == nil {
		return nil, fmt.Errorf("no valid search criteria found in query: '%s'", queryString)
	}

	return criteria, nil
}

// parseQueryParts parses a query string into parts, respecting quoted values
func parseQueryParts(queryString string) ([]string, error) {
	var parts []string
	var current strings.Builder
	inQuotes := false

	for _, r := range queryString {
		switch r {
		case '"':
			inQuotes = !inQuotes
			current.WriteRune(r)
		case ' ':
			if inQuotes {
				current.WriteRune(r)
			} else {
				if current.Len() > 0 {
					parts = append(parts, current.String())
					current.Reset()
				}
			}
		default:
			current.WriteRune(r)
		}
	}

	if inQuotes {
		return nil, fmt.Errorf("unclosed quote in query")
	}

	if current.Len() > 0 {
		parts = append(parts, current.String())
	}

	return parts, nil
}

// ExecuteQuery executes a query and returns results
func (q *QueryEngine) ExecuteQuery(queryString string, limit, offset int) (*QueryResults, error) {
	startTime := time.Now()

	results := &QueryResults{
		Query:      queryString,
		ExecutedAt: startTime,
	}

	// Parse query
	criteria, err := q.ParseQuery(queryString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse query: %w", err)
	}

	// Set pagination
	criteria.Limit = limit
	criteria.Offset = offset
	results.Criteria = criteria

	// Execute query
	queryResults, totalCount, err := q.executeQueryCriteria(criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	results.Results = queryResults
	results.Count = len(queryResults)
	results.TotalCount = totalCount
	results.Duration = time.Since(startTime)

	q.logger.Debug("Query executed",
		"query", queryString,
		"results", results.Count,
		"total", results.TotalCount,
		"duration", results.Duration,
	)

	return results, nil
}

// executeQueryCriteria executes the actual database query
func (q *QueryEngine) executeQueryCriteria(criteria *QueryCriteria) ([]*QueryResult, int, error) {
	// Build SQL query based on criteria
	query, args := q.buildQuery(criteria)

	// Execute query
	rows, err := q.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("database query failed: %w", err)
	}
	defer rows.Close()

	// Parse results
	var results []*QueryResult
	fileMetadata := make(map[int64]*QueryResult)

	for rows.Next() {
		var fileID int64
		var path string
		var lastModified int64
		var fileSize sql.NullInt64
		var metadataKey sql.NullString
		var metadataValue sql.NullString
		var valueType sql.NullString

		err := rows.Scan(&fileID, &path, &lastModified, &fileSize,
			&metadataKey, &metadataValue, &valueType)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan result row: %w", err)
		}

		// Get or create result for this file
		result, exists := fileMetadata[fileID]
		if !exists {
			result = &QueryResult{
				Path:         path,
				LastModified: time.Unix(lastModified, 0),
				Metadata:     make(map[string]any),
			}
			if fileSize.Valid {
				result.FileSize = &fileSize.Int64
			}
			fileMetadata[fileID] = result
		}

		// Add metadata if present
		if metadataKey.Valid && metadataValue.Valid {
			// Deserialize value based on type
			var value any
			metadata := &models.Metadata{
				Key:       metadataKey.String,
				Value:     metadataValue.String,
				ValueType: models.ValueType(valueType.String),
			}
			value, _ = metadata.GetValue() // Ignore errors for query results
			result.Metadata[metadataKey.String] = value
		}
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error reading result rows: %w", err)
	}

	// Convert map to slice
	for _, result := range fileMetadata {
		results = append(results, result)
	}

	// Get total count (without pagination)
	totalCount := len(results)
	if criteria.Limit > 0 && len(results) == criteria.Limit {
		// There might be more results, run count query
		countQuery, countArgs := q.buildCountQuery(criteria)
		err = q.db.QueryRow(countQuery, countArgs...).Scan(&totalCount)
		if err != nil {
			q.logger.Warn("Failed to get total count", "error", err)
			totalCount = len(results)
		}
	}

	return results, totalCount, nil
}

// buildQuery constructs the SQL query based on criteria
func (q *QueryEngine) buildQuery(criteria *QueryCriteria) (string, []any) {
	var args []any

	// First, build a subquery to get the file IDs that match our criteria with proper pagination
	fileQuery, fileArgs := q.buildFileQuery(criteria)
	args = append(args, fileArgs...)

	// Then join with metadata to get all metadata for the matching files
	baseQuery := fmt.Sprintf(`
		SELECT f.id, f.path, f.last_modified, f.file_size,
		       m.key, m.value, m.value_type
		FROM (%s) f
		LEFT JOIN metadata m ON f.id = m.file_id
		ORDER BY f.path, m.key
	`, fileQuery)

	return baseQuery, args
}

// buildFileQuery builds the subquery to get files that match criteria with pagination
func (q *QueryEngine) buildFileQuery(criteria *QueryCriteria) (string, []any) {
	var whereConditions []string
	var args []any

	baseQuery := "SELECT id, path, last_modified, file_size FROM files"

	// Add WHERE conditions
	if criteria.KeyExists != nil {
		whereConditions = append(whereConditions, "id IN (SELECT file_id FROM metadata WHERE key = ?)")
		args = append(args, *criteria.KeyExists)
	}

	if criteria.KeyFilter != nil && criteria.ValueFilter != nil {
		// Use LIKE for partial matching by default
		whereConditions = append(whereConditions, "id IN (SELECT file_id FROM metadata WHERE key = ? AND value LIKE ?)")
		// Wrap value with % for partial matching
		pattern := "%" + *criteria.ValueFilter + "%"
		args = append(args, *criteria.KeyFilter, pattern)
	}

	if criteria.FilePathPattern != nil {
		// Convert glob pattern to SQL LIKE pattern
		pattern := strings.ReplaceAll(*criteria.FilePathPattern, "*", "%")
		pattern = strings.ReplaceAll(pattern, "?", "_")
		whereConditions = append(whereConditions, "path LIKE ?")
		args = append(args, pattern)
	}

	// Add WHERE clause
	if len(whereConditions) > 0 {
		baseQuery += " WHERE " + strings.Join(whereConditions, " AND ")
	}

	// Add ORDER BY
	baseQuery += " ORDER BY path"

	// Add pagination
	if criteria.Limit > 0 {
		baseQuery += " LIMIT ?"
		args = append(args, criteria.Limit)

		if criteria.Offset > 0 {
			baseQuery += " OFFSET ?"
			args = append(args, criteria.Offset)
		}
	}

	return baseQuery, args
}

// buildCountQuery constructs a count query for pagination
func (q *QueryEngine) buildCountQuery(criteria *QueryCriteria) (string, []any) {
	var whereConditions []string
	var args []any

	baseQuery := "SELECT COUNT(DISTINCT f.id) FROM files f"

	// Add JOIN if we need metadata
	needsJoin := criteria.KeyExists != nil || (criteria.KeyFilter != nil && criteria.ValueFilter != nil)
	if needsJoin {
		baseQuery += " JOIN metadata m ON f.id = m.file_id"
	}

	// Add WHERE conditions (same as buildQuery)
	if criteria.KeyExists != nil {
		whereConditions = append(whereConditions, "m.key = ?")
		args = append(args, *criteria.KeyExists)
	}

	if criteria.KeyFilter != nil && criteria.ValueFilter != nil {
		whereConditions = append(whereConditions, "m.key = ? AND m.value = ?")
		args = append(args, *criteria.KeyFilter, *criteria.ValueFilter)
	}

	if criteria.FilePathPattern != nil {
		pattern := strings.ReplaceAll(*criteria.FilePathPattern, "*", "%")
		pattern = strings.ReplaceAll(pattern, "?", "_")
		whereConditions = append(whereConditions, "f.path LIKE ?")
		args = append(args, pattern)
	}

	// Add WHERE clause
	if len(whereConditions) > 0 {
		baseQuery += " WHERE " + strings.Join(whereConditions, " AND ")
	}

	return baseQuery, args
}

// FindByPath finds files matching a path pattern (glob-style)
func (q *QueryEngine) FindByPath(pattern string) ([]*QueryResult, error) {
	criteria := &QueryCriteria{
		FilePathPattern: &pattern,
	}

	results, _, err := q.executeQueryCriteria(criteria)
	return results, err
}

// FindByKey finds all files that have a specific metadata key
func (q *QueryEngine) FindByKey(key string) ([]*QueryResult, error) {
	criteria := &QueryCriteria{
		KeyExists: &key,
	}

	results, _, err := q.executeQueryCriteria(criteria)
	return results, err
}

// FindByKeyValue finds files with specific key-value metadata
func (q *QueryEngine) FindByKeyValue(key, value string) ([]*QueryResult, error) {
	criteria := &QueryCriteria{
		KeyFilter:   &key,
		ValueFilter: &value,
	}

	results, _, err := q.executeQueryCriteria(criteria)
	return results, err
}

// ValidateQuery validates a query string without executing it
func (q *QueryEngine) ValidateQuery(queryString string) error {
	_, err := q.ParseQuery(queryString)
	return err
}

// GetQueryExamples returns example query strings
func (q *QueryEngine) GetQueryExamples() []string {
	return []string{
		"author:John Doe",         // Find files by author
		"tags",                    // Find files that have tags
		"author:John title:Guide", // Multiple criteria (AND)
		"path:*.md",               // Find markdown files
		"path:docs/*",             // Find files in docs directory
		"category:tutorial",       // Find files by category
		"published:true",          // Find published files
	}
}

// GetQuerySyntaxHelp returns help text for query syntax
func (q *QueryEngine) GetQuerySyntaxHelp() string {
	return `Query Syntax:
  key:value    - Files with metadata key matching exact value
  key          - Files that have the specified metadata key  
  path:pattern - Files with path matching pattern (* for wildcard)
  
Examples:
  author:"John Doe"    - Files authored by John Doe
  tags                 - Files that have a tags field
  path:*.md            - All markdown files
  author:John tags     - Files by John that have tags (AND logic)`
}

// CompilePathPattern compiles a glob pattern for path matching
func CompilePathPattern(pattern string) (*regexp.Regexp, error) {
	// Escape special regex characters except * and ?
	escaped := regexp.QuoteMeta(pattern)

	// Convert glob wildcards to regex
	escaped = strings.ReplaceAll(escaped, `\*`, ".*")
	escaped = strings.ReplaceAll(escaped, `\?`, ".")

	// Anchor the pattern
	escaped = "^" + escaped + "$"

	return regexp.Compile(escaped)
}
