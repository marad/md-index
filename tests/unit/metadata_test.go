package models_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"md-index/src/models"
)

func TestNewMetadata(t *testing.T) {
	t.Run("string_value", func(t *testing.T) {
		fileID := int64(1)
		key := "title"
		value := "Test Document"

		metadata, err := models.NewMetadata(fileID, key, value)
		require.NoError(t, err)
		require.NotNil(t, metadata)

		assert.Equal(t, fileID, metadata.FileID)
		assert.Equal(t, key, metadata.Key)
		assert.Equal(t, value, metadata.Value)
		assert.Equal(t, models.ValueTypeString, metadata.ValueType)
		assert.False(t, metadata.CreatedAt.IsZero())
		assert.Equal(t, int64(0), metadata.ID) // Not set until saved to DB
	})

	t.Run("number_value", func(t *testing.T) {
		metadata, err := models.NewMetadata(1, "count", 42)
		require.NoError(t, err)

		assert.Equal(t, "42", metadata.Value)
		assert.Equal(t, models.ValueTypeNumber, metadata.ValueType)
	})

	t.Run("boolean_value", func(t *testing.T) {
		metadata, err := models.NewMetadata(1, "published", true)
		require.NoError(t, err)

		assert.Equal(t, "true", metadata.Value)
		assert.Equal(t, models.ValueTypeBoolean, metadata.ValueType)
	})

	t.Run("array_value", func(t *testing.T) {
		tags := []string{"go", "programming", "tutorial"}
		metadata, err := models.NewMetadata(1, "tags", tags)
		require.NoError(t, err)

		assert.Equal(t, models.ValueTypeArray, metadata.ValueType)
		assert.Contains(t, metadata.Value, "go")
		assert.Contains(t, metadata.Value, "programming")
	})

	t.Run("empty_key", func(t *testing.T) {
		metadata, err := models.NewMetadata(1, "", "value")
		assert.Error(t, err)
		assert.Nil(t, metadata)
		assert.Contains(t, err.Error(), "key cannot be empty")
	})
}

func TestMetadata_GetValue(t *testing.T) {
	t.Run("string_value", func(t *testing.T) {
		metadata := &models.Metadata{
			Value:     "test string",
			ValueType: models.ValueTypeString,
		}

		value, err := metadata.GetValue()
		require.NoError(t, err)
		assert.Equal(t, "test string", value)
	})

	t.Run("number_value_integer", func(t *testing.T) {
		metadata := &models.Metadata{
			Value:     "42",
			ValueType: models.ValueTypeNumber,
		}

		value, err := metadata.GetValue()
		require.NoError(t, err)
		assert.Equal(t, int64(42), value)
	})

	t.Run("number_value_float", func(t *testing.T) {
		metadata := &models.Metadata{
			Value:     "3.14",
			ValueType: models.ValueTypeNumber,
		}

		value, err := metadata.GetValue()
		require.NoError(t, err)
		assert.Equal(t, 3.14, value)
	})

	t.Run("boolean_value", func(t *testing.T) {
		metadata := &models.Metadata{
			Value:     "true",
			ValueType: models.ValueTypeBoolean,
		}

		value, err := metadata.GetValue()
		require.NoError(t, err)
		assert.Equal(t, true, value)
	})

	t.Run("array_value", func(t *testing.T) {
		metadata := &models.Metadata{
			Value:     `["tag1", "tag2", "tag3"]`,
			ValueType: models.ValueTypeArray,
		}

		value, err := metadata.GetValue()
		require.NoError(t, err)

		array, ok := value.([]any)
		require.True(t, ok)
		assert.Len(t, array, 3)
		assert.Equal(t, "tag1", array[0])
	})

	t.Run("invalid_number", func(t *testing.T) {
		metadata := &models.Metadata{
			Value:     "not-a-number",
			ValueType: models.ValueTypeNumber,
		}

		value, err := metadata.GetValue()
		assert.Error(t, err)
		assert.Nil(t, value)
		assert.Contains(t, err.Error(), "invalid number format")
	})
}

func TestMetadata_SetValue(t *testing.T) {
	metadata := &models.Metadata{}

	t.Run("set_string", func(t *testing.T) {
		err := metadata.SetValue("test string")
		require.NoError(t, err)

		assert.Equal(t, "test string", metadata.Value)
		assert.Equal(t, models.ValueTypeString, metadata.ValueType)
	})

	t.Run("set_integer", func(t *testing.T) {
		err := metadata.SetValue(42)
		require.NoError(t, err)

		assert.Equal(t, "42", metadata.Value)
		assert.Equal(t, models.ValueTypeNumber, metadata.ValueType)
	})

	t.Run("set_float", func(t *testing.T) {
		err := metadata.SetValue(3.14)
		require.NoError(t, err)

		assert.Equal(t, "3.14", metadata.Value)
		assert.Equal(t, models.ValueTypeNumber, metadata.ValueType)
	})

	t.Run("set_boolean", func(t *testing.T) {
		err := metadata.SetValue(true)
		require.NoError(t, err)

		assert.Equal(t, "true", metadata.Value)
		assert.Equal(t, models.ValueTypeBoolean, metadata.ValueType)
	})

	t.Run("set_array", func(t *testing.T) {
		tags := []string{"go", "programming"}
		err := metadata.SetValue(tags)
		require.NoError(t, err)

		assert.Equal(t, models.ValueTypeArray, metadata.ValueType)
		assert.Contains(t, metadata.Value, "go")
	})

	t.Run("set_nil", func(t *testing.T) {
		err := metadata.SetValue(nil)
		require.NoError(t, err)

		assert.Equal(t, "", metadata.Value)
		assert.Equal(t, models.ValueTypeString, metadata.ValueType)
	})
}

func TestDetectValueType(t *testing.T) {
	testCases := []struct {
		value    any
		expected models.ValueType
	}{
		{"string", models.ValueTypeString},
		{42, models.ValueTypeNumber},
		{3.14, models.ValueTypeNumber},
		{true, models.ValueTypeBoolean},
		{[]string{"a", "b"}, models.ValueTypeArray},
		{map[string]any{"key": "value"}, models.ValueTypeObject},
		{nil, models.ValueTypeString},
	}

	for _, tc := range testCases {
		result := models.DetectValueType(tc.value)
		assert.Equal(t, tc.expected, result, "Value type detection failed for: %v", tc.value)
	}
}

func TestToMap(t *testing.T) {
	// Create test metadata
	metadata1 := &models.Metadata{
		Key:       "title",
		Value:     "Test Document",
		ValueType: models.ValueTypeString,
	}
	metadata2 := &models.Metadata{
		Key:       "count",
		Value:     "42",
		ValueType: models.ValueTypeNumber,
	}
	metadata3 := &models.Metadata{
		Key:       "published",
		Value:     "true",
		ValueType: models.ValueTypeBoolean,
	}

	metadataList := []*models.Metadata{metadata1, metadata2, metadata3}

	result, err := models.ToMap(metadataList)
	require.NoError(t, err)

	assert.Len(t, result, 3)
	assert.Equal(t, "Test Document", result["title"])
	assert.Equal(t, int64(42), result["count"])
	assert.Equal(t, true, result["published"])
}

func TestNewMetadataCollection(t *testing.T) {
	fileID := int64(123)
	collection := models.NewMetadataCollection(fileID)

	assert.Equal(t, fileID, collection.FileID)
	assert.NotNil(t, collection.Metadata)
	assert.Len(t, collection.Metadata, 0)
}
