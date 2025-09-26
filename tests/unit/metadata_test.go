package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetadataModel(t *testing.T) {
	t.Run("new_metadata_creation", func(t *testing.T) {
		fileID := int64(1)
		key := "title"
		value := "Test Document"

		metadata := NewMetadata(fileID, key, value)

		assert.Equal(t, fileID, metadata.FileID, "Should set correct file ID")
		assert.Equal(t, key, metadata.Key, "Should set correct key")
		assert.Equal(t, value, metadata.Value, "Should set correct value")
		assert.True(t, metadata.ID == 0, "ID should be 0 for new metadata")
		assert.False(t, metadata.CreatedAt.IsZero(), "CreatedAt should be set")
		assert.False(t, metadata.UpdatedAt.IsZero(), "UpdatedAt should be set")
	})

	t.Run("metadata_validation", func(t *testing.T) {
		t.Run("valid_metadata", func(t *testing.T) {
			metadata := &Metadata{
				FileID:    1,
				Key:       "title",
				Value:     "Test Document",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			err := metadata.Validate()
			assert.NoError(t, err, "Valid metadata should pass validation")
		})

		t.Run("zero_file_id", func(t *testing.T) {
			metadata := &Metadata{
				FileID:    0,
				Key:       "title",
				Value:     "Test Document",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			err := metadata.Validate()
			assert.Error(t, err, "Zero file ID should fail validation")
			assert.Contains(t, err.Error(), "file_id", "Error should mention file_id")
		})

		t.Run("empty_key", func(t *testing.T) {
			metadata := &Metadata{
				FileID:    1,
				Key:       "",
				Value:     "Test Document",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			err := metadata.Validate()
			assert.Error(t, err, "Empty key should fail validation")
			assert.Contains(t, err.Error(), "key", "Error should mention key")
		})

		t.Run("whitespace_only_key", func(t *testing.T) {
			metadata := &Metadata{
				FileID:    1,
				Key:       "   ",
				Value:     "Test Document",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			err := metadata.Validate()
			assert.Error(t, err, "Whitespace-only key should fail validation")
			assert.Contains(t, err.Error(), "key", "Error should mention key")
		})

		t.Run("empty_value_allowed", func(t *testing.T) {
			metadata := &Metadata{
				FileID:    1,
				Key:       "description",
				Value:     "",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			err := metadata.Validate()
			assert.NoError(t, err, "Empty value should be allowed")
		})
	})

	t.Run("metadata_equality", func(t *testing.T) {
		now := time.Now()
		metadata1 := &Metadata{
			ID:        1,
			FileID:    1,
			Key:       "title",
			Value:     "Test Document",
			CreatedAt: now,
			UpdatedAt: now,
		}

		metadata2 := &Metadata{
			ID:        1,
			FileID:    1,
			Key:       "title",
			Value:     "Test Document",
			CreatedAt: now,
			UpdatedAt: now,
		}

		metadata3 := &Metadata{
			ID:        2,
			FileID:    1,
			Key:       "author",
			Value:     "John Doe",
			CreatedAt: now,
			UpdatedAt: now,
		}

		assert.True(t, metadata1.Equals(metadata2), "Identical metadata should be equal")
		assert.False(t, metadata1.Equals(metadata3), "Different metadata should not be equal")
		assert.False(t, metadata1.Equals(nil), "Metadata should not equal nil")
	})

	t.Run("metadata_string_representation", func(t *testing.T) {
		metadata := &Metadata{
			ID:     1,
			FileID: 1,
			Key:    "title",
			Value:  "Test Document",
		}

		str := metadata.String()
		assert.Contains(t, str, "title", "Should contain key")
		assert.Contains(t, str, "Test Document", "Should contain value")
	})

	t.Run("metadata_key_normalization", func(t *testing.T) {
		testCases := []struct {
			input    string
			expected string
		}{
			{"Title", "title"},
			{"AUTHOR", "author"},
			{"snake_case", "snake_case"},
			{"kebab-case", "kebab-case"},
			{"Mixed_Case-Key", "mixed_case-key"},
			{"  spaced  ", "spaced"},
		}

		for _, tc := range testCases {
			metadata := &Metadata{Key: tc.input}
			normalized := metadata.NormalizedKey()
			assert.Equal(t, tc.expected, normalized, "Key normalization should be correct for: %s", tc.input)
		}
	})

	t.Run("metadata_value_parsing", func(t *testing.T) {
		t.Run("string_value", func(t *testing.T) {
			metadata := &Metadata{Value: "simple string"}
			result := metadata.ParsedValue()
			assert.Equal(t, "simple string", result, "String value should be returned as-is")
		})

		t.Run("json_array", func(t *testing.T) {
			metadata := &Metadata{Value: `["tag1", "tag2", "tag3"]`}
			result := metadata.ParsedValue()

			parsed, ok := result.([]interface{})
			require.True(t, ok, "Should parse as array")
			assert.Len(t, parsed, 3, "Should have 3 elements")
			assert.Equal(t, "tag1", parsed[0], "First element should be correct")
		})

		t.Run("json_object", func(t *testing.T) {
			metadata := &Metadata{Value: `{"name": "John", "age": 30}`}
			result := metadata.ParsedValue()

			parsed, ok := result.(map[string]interface{})
			require.True(t, ok, "Should parse as object")
			assert.Equal(t, "John", parsed["name"], "Name should be correct")
			assert.Equal(t, float64(30), parsed["age"], "Age should be correct")
		})

		t.Run("invalid_json_fallback_to_string", func(t *testing.T) {
			metadata := &Metadata{Value: `invalid json {`}
			result := metadata.ParsedValue()
			assert.Equal(t, `invalid json {`, result, "Invalid JSON should fallback to string")
		})
	})

	t.Run("metadata_is_array", func(t *testing.T) {
		testCases := []struct {
			value    string
			expected bool
		}{
			{`["tag1", "tag2"]`, true},
			{`[1, 2, 3]`, true},
			{`[]`, true},
			{`{"key": "value"}`, false},
			{"simple string", false},
			{"", false},
		}

		for _, tc := range testCases {
			metadata := &Metadata{Value: tc.value}
			assert.Equal(t, tc.expected, metadata.IsArray(), "IsArray should be correct for value: %s", tc.value)
		}
	})

	t.Run("metadata_is_object", func(t *testing.T) {
		testCases := []struct {
			value    string
			expected bool
		}{
			{`{"key": "value"}`, true},
			{`{"name": "John", "age": 30}`, true},
			{`{}`, true},
			{`["tag1", "tag2"]`, false},
			{"simple string", false},
			{"", false},
		}

		for _, tc := range testCases {
			metadata := &Metadata{Value: tc.value}
			assert.Equal(t, tc.expected, metadata.IsObject(), "IsObject should be correct for value: %s", tc.value)
		}
	})

	t.Run("metadata_array_contains", func(t *testing.T) {
		metadata := &Metadata{Value: `["go", "programming", "tutorial"]`}

		assert.True(t, metadata.ArrayContains("go"), "Should find 'go' in array")
		assert.True(t, metadata.ArrayContains("programming"), "Should find 'programming' in array")
		assert.False(t, metadata.ArrayContains("python"), "Should not find 'python' in array")

		nonArrayMetadata := &Metadata{Value: "simple string"}
		assert.False(t, nonArrayMetadata.ArrayContains("simple"), "Non-array should not contain anything")
	})

	t.Run("metadata_update_value", func(t *testing.T) {
		metadata := &Metadata{
			FileID:    1,
			Key:       "title",
			Value:     "Old Title",
			UpdatedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		}

		newValue := "New Title"
		oldUpdatedAt := metadata.UpdatedAt

		metadata.UpdateValue(newValue)

		assert.Equal(t, newValue, metadata.Value, "Value should be updated")
		assert.True(t, metadata.UpdatedAt.After(oldUpdatedAt), "UpdatedAt should be refreshed")
	})

	t.Run("metadata_touch", func(t *testing.T) {
		metadata := &Metadata{
			FileID:    1,
			Key:       "title",
			Value:     "Test Title",
			UpdatedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		}

		oldUpdatedAt := metadata.UpdatedAt
		time.Sleep(1 * time.Millisecond) // Ensure different timestamp

		metadata.Touch()

		assert.True(t, metadata.UpdatedAt.After(oldUpdatedAt), "UpdatedAt should be refreshed by Touch")
	})

	t.Run("metadata_json_serialization", func(t *testing.T) {
		metadata := &Metadata{
			ID:        1,
			FileID:    5,
			Key:       "title",
			Value:     "Test Document",
			CreatedAt: time.Date(2023, 12, 1, 0, 0, 0, 0, time.UTC),
			UpdatedAt: time.Date(2023, 12, 25, 10, 30, 0, 0, time.UTC),
		}

		data, err := metadata.ToJSON()
		require.NoError(t, err, "Should serialize to JSON without error")

		var parsed map[string]interface{}
		err = json.Unmarshal(data, &parsed)
		require.NoError(t, err, "Should parse JSON without error")

		assert.Equal(t, float64(1), parsed["id"], "Should contain correct ID")
		assert.Equal(t, float64(5), parsed["file_id"], "Should contain correct file ID")
		assert.Equal(t, "title", parsed["key"], "Should contain correct key")
		assert.Equal(t, "Test Document", parsed["value"], "Should contain correct value")
	})

	t.Run("metadata_collection_operations", func(t *testing.T) {
		metadata1 := &Metadata{FileID: 1, Key: "title", Value: "First Document"}
		metadata2 := &Metadata{FileID: 1, Key: "author", Value: "John Doe"}
		metadata3 := &Metadata{FileID: 1, Key: "tags", Value: `["go", "programming"]`}

		collection := MetadataCollection{metadata1, metadata2, metadata3}

		t.Run("find_by_key", func(t *testing.T) {
			found := collection.FindByKey("author")
			require.NotNil(t, found, "Should find metadata by key")
			assert.Equal(t, "John Doe", found.Value, "Should return correct metadata")

			notFound := collection.FindByKey("nonexistent")
			assert.Nil(t, notFound, "Should not find non-existent key")
		})

		t.Run("get_keys", func(t *testing.T) {
			keys := collection.GetKeys()
			assert.Len(t, keys, 3, "Should return all keys")
			assert.Contains(t, keys, "title", "Should contain title key")
			assert.Contains(t, keys, "author", "Should contain author key")
			assert.Contains(t, keys, "tags", "Should contain tags key")
		})

		t.Run("filter_by_key_pattern", func(t *testing.T) {
			filtered := collection.FilterByKeyPattern("^[at]")
			assert.Len(t, filtered, 2, "Should filter by key pattern")

			keys := filtered.GetKeys()
			assert.Contains(t, keys, "author", "Should contain author")
			assert.Contains(t, keys, "tags", "Should contain tags")
			assert.NotContains(t, keys, "title", "Should not contain title")
		})

		t.Run("to_map", func(t *testing.T) {
			metadataMap := collection.ToMap()
			assert.Len(t, metadataMap, 3, "Should create map with all entries")
			assert.Equal(t, "First Document", metadataMap["title"], "Should map title correctly")
			assert.Equal(t, "John Doe", metadataMap["author"], "Should map author correctly")
			assert.Equal(t, `["go", "programming"]`, metadataMap["tags"], "Should map tags correctly")
		})
	})
}
