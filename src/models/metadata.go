package models

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"time"
)

// ValueType represents the original YAML data type
type ValueType string

const (
	ValueTypeString  ValueType = "string"
	ValueTypeNumber  ValueType = "number"
	ValueTypeBoolean ValueType = "boolean"
	ValueTypeArray   ValueType = "array"
	ValueTypeObject  ValueType = "object"
)

// Metadata represents a key-value pair from YAML frontmatter
type Metadata struct {
	ID        int64     `json:"id"`
	FileID    int64     `json:"file_id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	ValueType ValueType `json:"value_type"`
	CreatedAt time.Time `json:"created_at"`
}

// NewMetadata creates a new Metadata instance
func NewMetadata(fileID int64, key string, value interface{}) (*Metadata, error) {
	if key == "" {
		return nil, fmt.Errorf("metadata key cannot be empty")
	}

	metadata := &Metadata{
		FileID:    fileID,
		Key:       key,
		CreatedAt: time.Now(),
	}

	// Determine value type and serialize value
	if err := metadata.SetValue(value); err != nil {
		return nil, fmt.Errorf("failed to set metadata value: %w", err)
	}

	return metadata, nil
}

// SetValue sets the value and determines its type
func (m *Metadata) SetValue(value interface{}) error {
	if value == nil {
		m.Value = ""
		m.ValueType = ValueTypeString
		return nil
	}

	switch v := value.(type) {
	case string:
		m.Value = v
		m.ValueType = ValueTypeString
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		m.Value = fmt.Sprintf("%v", v)
		m.ValueType = ValueTypeNumber
	case float32, float64:
		m.Value = fmt.Sprintf("%v", v)
		m.ValueType = ValueTypeNumber
	case bool:
		m.Value = strconv.FormatBool(v)
		m.ValueType = ValueTypeBoolean
	case []interface{}, []string, []int, []float64, []bool:
		jsonData, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("failed to serialize array value: %w", err)
		}
		m.Value = string(jsonData)
		m.ValueType = ValueTypeArray
	case map[interface{}]interface{}, map[string]interface{}:
		jsonData, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("failed to serialize object value: %w", err)
		}
		m.Value = string(jsonData)
		m.ValueType = ValueTypeObject
	default:
		// Try to serialize as JSON for unknown types
		jsonData, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("unsupported value type: %T", v)
		}
		m.Value = string(jsonData)
		m.ValueType = ValueTypeObject
	}

	return nil
}

// GetValue deserializes the stored value back to its original type
func (m *Metadata) GetValue() (interface{}, error) {
	switch m.ValueType {
	case ValueTypeString:
		return m.Value, nil
	case ValueTypeNumber:
		// Try integer first
		if intVal, err := strconv.ParseInt(m.Value, 10, 64); err == nil {
			return intVal, nil
		}
		// Fall back to float
		if floatVal, err := strconv.ParseFloat(m.Value, 64); err == nil {
			return floatVal, nil
		}
		return nil, fmt.Errorf("invalid number format: %s", m.Value)
	case ValueTypeBoolean:
		boolVal, err := strconv.ParseBool(m.Value)
		if err != nil {
			return nil, fmt.Errorf("invalid boolean format: %s", m.Value)
		}
		return boolVal, nil
	case ValueTypeArray:
		var arrayVal interface{}
		err := json.Unmarshal([]byte(m.Value), &arrayVal)
		if err != nil {
			return nil, fmt.Errorf("failed to deserialize array: %w", err)
		}
		return arrayVal, nil
	case ValueTypeObject:
		var objectVal interface{}
		err := json.Unmarshal([]byte(m.Value), &objectVal)
		if err != nil {
			return nil, fmt.Errorf("failed to deserialize object: %w", err)
		}
		return objectVal, nil
	default:
		return nil, fmt.Errorf("unknown value type: %s", m.ValueType)
	}
}

// MetadataRepository handles database operations for metadata
type MetadataRepository struct {
	db *sql.DB
}

// NewMetadataRepository creates a new MetadataRepository
func NewMetadataRepository(db *sql.DB) *MetadataRepository {
	return &MetadataRepository{db: db}
}

// Create inserts a new metadata record
func (r *MetadataRepository) Create(metadata *Metadata) error {
	query := `
		INSERT INTO metadata (file_id, key, value, value_type, created_at)
		VALUES (?, ?, ?, ?, ?)
	`

	result, err := r.db.Exec(query,
		metadata.FileID,
		metadata.Key,
		metadata.Value,
		metadata.ValueType,
		metadata.CreatedAt.Unix(),
	)
	if err != nil {
		return fmt.Errorf("failed to create metadata record: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert ID: %w", err)
	}
	metadata.ID = id

	return nil
}

// GetByFileID retrieves all metadata for a specific file
func (r *MetadataRepository) GetByFileID(fileID int64) ([]*Metadata, error) {
	query := `
		SELECT id, file_id, key, value, value_type, created_at
		FROM metadata
		WHERE file_id = ?
		ORDER BY key
	`

	rows, err := r.db.Query(query, fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to get metadata by file ID: %w", err)
	}
	defer rows.Close()

	var metadataList []*Metadata
	for rows.Next() {
		metadata := &Metadata{}
		var createdAt int64
		var valueType string

		err := rows.Scan(
			&metadata.ID,
			&metadata.FileID,
			&metadata.Key,
			&metadata.Value,
			&valueType,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan metadata row: %w", err)
		}

		metadata.ValueType = ValueType(valueType)
		metadata.CreatedAt = time.Unix(createdAt, 0)
		metadataList = append(metadataList, metadata)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating metadata rows: %w", err)
	}

	return metadataList, nil
}

// DeleteByFileID removes all metadata for a specific file
func (r *MetadataRepository) DeleteByFileID(fileID int64) error {
	query := `DELETE FROM metadata WHERE file_id = ?`

	_, err := r.db.Exec(query, fileID)
	if err != nil {
		return fmt.Errorf("failed to delete metadata by file ID: %w", err)
	}

	return nil
}

// UpsertForFile replaces all metadata for a file with new metadata
func (r *MetadataRepository) UpsertForFile(fileID int64, metadataMap map[string]interface{}) error {
	// Start transaction for atomic operation
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Delete existing metadata for this file
	deleteQuery := `DELETE FROM metadata WHERE file_id = ?`
	if _, err := tx.Exec(deleteQuery, fileID); err != nil {
		return fmt.Errorf("failed to delete existing metadata: %w", err)
	}

	// Insert new metadata
	insertQuery := `
		INSERT INTO metadata (file_id, key, value, value_type, created_at)
		VALUES (?, ?, ?, ?, ?)
	`

	now := time.Now().Unix()
	for key, value := range metadataMap {
		metadata, err := NewMetadata(fileID, key, value)
		if err != nil {
			return fmt.Errorf("failed to create metadata for key %s: %w", key, err)
		}

		_, err = tx.Exec(insertQuery,
			metadata.FileID,
			metadata.Key,
			metadata.Value,
			metadata.ValueType,
			now,
		)
		if err != nil {
			return fmt.Errorf("failed to insert metadata for key %s: %w", key, err)
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit metadata upsert: %w", err)
	}

	return nil
}

// FindByKeyValue finds files that have metadata matching key and value
func (r *MetadataRepository) FindByKeyValue(key, value string) ([]*Metadata, error) {
	query := `
		SELECT id, file_id, key, value, value_type, created_at
		FROM metadata
		WHERE key = ? AND value = ?
		ORDER BY file_id
	`

	rows, err := r.db.Query(query, key, value)
	if err != nil {
		return nil, fmt.Errorf("failed to find metadata by key-value: %w", err)
	}
	defer rows.Close()

	var metadataList []*Metadata
	for rows.Next() {
		metadata := &Metadata{}
		var createdAt int64
		var valueType string

		err := rows.Scan(
			&metadata.ID,
			&metadata.FileID,
			&metadata.Key,
			&metadata.Value,
			&valueType,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan metadata row: %w", err)
		}

		metadata.ValueType = ValueType(valueType)
		metadata.CreatedAt = time.Unix(createdAt, 0)
		metadataList = append(metadataList, metadata)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating metadata rows: %w", err)
	}

	return metadataList, nil
}

// FindByKey finds files that have a specific metadata key
func (r *MetadataRepository) FindByKey(key string) ([]*Metadata, error) {
	query := `
		SELECT id, file_id, key, value, value_type, created_at
		FROM metadata
		WHERE key = ?
		ORDER BY file_id
	`

	rows, err := r.db.Query(query, key)
	if err != nil {
		return nil, fmt.Errorf("failed to find metadata by key: %w", err)
	}
	defer rows.Close()

	var metadataList []*Metadata
	for rows.Next() {
		metadata := &Metadata{}
		var createdAt int64
		var valueType string

		err := rows.Scan(
			&metadata.ID,
			&metadata.FileID,
			&metadata.Key,
			&metadata.Value,
			&valueType,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan metadata row: %w", err)
		}

		metadata.ValueType = ValueType(valueType)
		metadata.CreatedAt = time.Unix(createdAt, 0)
		metadataList = append(metadataList, metadata)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating metadata rows: %w", err)
	}

	return metadataList, nil
}

// GetTopKeys returns the most common metadata keys with their counts
func (r *MetadataRepository) GetTopKeys(limit int) (map[string]int64, error) {
	query := `
		SELECT key, COUNT(*) as count
		FROM metadata
		GROUP BY key
		ORDER BY count DESC
		LIMIT ?
	`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top metadata keys: %w", err)
	}
	defer rows.Close()

	keyCount := make(map[string]int64)
	for rows.Next() {
		var key string
		var count int64

		err := rows.Scan(&key, &count)
		if err != nil {
			return nil, fmt.Errorf("failed to scan key count row: %w", err)
		}

		keyCount[key] = count
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating key count rows: %w", err)
	}

	return keyCount, nil
}

// MetadataCollection represents a collection of metadata for a file
type MetadataCollection struct {
	FileID   int64                  `json:"file_id"`
	Metadata map[string]interface{} `json:"metadata"`
}

// NewMetadataCollection creates a new MetadataCollection
func NewMetadataCollection(fileID int64) *MetadataCollection {
	return &MetadataCollection{
		FileID:   fileID,
		Metadata: make(map[string]interface{}),
	}
}

// ToMap converts metadata list to a map for easier access
func ToMap(metadataList []*Metadata) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	for _, m := range metadataList {
		value, err := m.GetValue()
		if err != nil {
			return nil, fmt.Errorf("failed to deserialize metadata for key %s: %w", m.Key, err)
		}
		result[m.Key] = value
	}

	return result, nil
}

// DetectValueType determines the ValueType of a Go value
func DetectValueType(value interface{}) ValueType {
	if value == nil {
		return ValueTypeString
	}

	switch reflect.TypeOf(value).Kind() {
	case reflect.String:
		return ValueTypeString
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return ValueTypeNumber
	case reflect.Bool:
		return ValueTypeBoolean
	case reflect.Slice, reflect.Array:
		return ValueTypeArray
	case reflect.Map, reflect.Struct:
		return ValueTypeObject
	default:
		return ValueTypeObject
	}
}
