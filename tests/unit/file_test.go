package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileModel(t *testing.T) {
	t.Run("new_file_creation", func(t *testing.T) {
		path := "/path/to/test.md"
		size := int64(1024)
		modTime := time.Now().UTC()

		file := NewFile(path, size, modTime)

		assert.Equal(t, path, file.Path, "Should set correct path")
		assert.Equal(t, size, file.Size, "Should set correct size")
		assert.Equal(t, modTime.Unix(), file.ModTime.Unix(), "Should set correct modification time")
		assert.True(t, file.ID == 0, "ID should be 0 for new file")
		assert.False(t, file.CreatedAt.IsZero(), "CreatedAt should be set")
		assert.False(t, file.UpdatedAt.IsZero(), "UpdatedAt should be set")
	})

	t.Run("file_validation", func(t *testing.T) {
		t.Run("valid_file", func(t *testing.T) {
			file := &File{
				Path:      "/valid/path.md",
				Size:      100,
				ModTime:   time.Now(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			err := file.Validate()
			assert.NoError(t, err, "Valid file should pass validation")
		})

		t.Run("empty_path", func(t *testing.T) {
			file := &File{
				Path:      "",
				Size:      100,
				ModTime:   time.Now(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			err := file.Validate()
			assert.Error(t, err, "Empty path should fail validation")
			assert.Contains(t, err.Error(), "path", "Error should mention path")
		})

		t.Run("negative_size", func(t *testing.T) {
			file := &File{
				Path:      "/valid/path.md",
				Size:      -1,
				ModTime:   time.Now(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			err := file.Validate()
			assert.Error(t, err, "Negative size should fail validation")
			assert.Contains(t, err.Error(), "size", "Error should mention size")
		})

		t.Run("zero_modtime", func(t *testing.T) {
			file := &File{
				Path:      "/valid/path.md",
				Size:      100,
				ModTime:   time.Time{},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			err := file.Validate()
			assert.Error(t, err, "Zero modtime should fail validation")
			assert.Contains(t, err.Error(), "modification time", "Error should mention modification time")
		})
	})

	t.Run("file_equality", func(t *testing.T) {
		now := time.Now()
		file1 := &File{
			ID:        1,
			Path:      "/path/to/test.md",
			Size:      100,
			ModTime:   now,
			CreatedAt: now,
			UpdatedAt: now,
		}

		file2 := &File{
			ID:        1,
			Path:      "/path/to/test.md",
			Size:      100,
			ModTime:   now,
			CreatedAt: now,
			UpdatedAt: now,
		}

		file3 := &File{
			ID:        2,
			Path:      "/path/to/different.md",
			Size:      200,
			ModTime:   now,
			CreatedAt: now,
			UpdatedAt: now,
		}

		assert.True(t, file1.Equals(file2), "Identical files should be equal")
		assert.False(t, file1.Equals(file3), "Different files should not be equal")
		assert.False(t, file1.Equals(nil), "File should not equal nil")
	})

	t.Run("file_string_representation", func(t *testing.T) {
		file := &File{
			ID:      1,
			Path:    "/path/to/test.md",
			Size:    1024,
			ModTime: time.Date(2023, 12, 25, 10, 30, 0, 0, time.UTC),
		}

		str := file.String()
		assert.Contains(t, str, "test.md", "Should contain filename")
		assert.Contains(t, str, "1024", "Should contain size")
		assert.Contains(t, str, "/path/to/test.md", "Should contain full path")
	})

	t.Run("file_basename", func(t *testing.T) {
		testCases := []struct {
			path     string
			expected string
		}{
			{"/path/to/test.md", "test.md"},
			{"test.md", "test.md"},
			{"/path/to/dir/", "dir"},
			{"/", ""},
			{"", ""},
		}

		for _, tc := range testCases {
			file := &File{Path: tc.path}
			assert.Equal(t, tc.expected, file.Basename(), "Basename should be correct for path: %s", tc.path)
		}
	})

	t.Run("file_extension", func(t *testing.T) {
		testCases := []struct {
			path     string
			expected string
		}{
			{"/path/to/test.md", ".md"},
			{"/path/to/test.txt", ".txt"},
			{"/path/to/test", ""},
			{"/path/to/test.", "."},
			{"", ""},
		}

		for _, tc := range testCases {
			file := &File{Path: tc.path}
			assert.Equal(t, tc.expected, file.Extension(), "Extension should be correct for path: %s", tc.path)
		}
	})

	t.Run("file_is_markdown", func(t *testing.T) {
		testCases := []struct {
			path     string
			expected bool
		}{
			{"/path/to/test.md", true},
			{"/path/to/test.markdown", true},
			{"/path/to/TEST.MD", true},
			{"/path/to/test.txt", false},
			{"/path/to/test", false},
			{"", false},
		}

		for _, tc := range testCases {
			file := &File{Path: tc.path}
			assert.Equal(t, tc.expected, file.IsMarkdown(), "IsMarkdown should be correct for path: %s", tc.path)
		}
	})

	t.Run("file_relative_path", func(t *testing.T) {
		testCases := []struct {
			filePath string
			basePath string
			expected string
			hasError bool
		}{
			{"/home/user/docs/test.md", "/home/user", "docs/test.md", false},
			{"/home/user/docs/test.md", "/home/user/docs", "test.md", false},
			{"/home/user/docs/test.md", "/different/path", "", true},
			{"relative/path.md", "/absolute/path", "", true},
		}

		for _, tc := range testCases {
			file := &File{Path: tc.filePath}
			result, err := file.RelativePath(tc.basePath)

			if tc.hasError {
				assert.Error(t, err, "Should have error for file path: %s, base: %s", tc.filePath, tc.basePath)
			} else {
				assert.NoError(t, err, "Should not have error for file path: %s, base: %s", tc.filePath, tc.basePath)
				assert.Equal(t, tc.expected, result, "Relative path should be correct")
			}
		}
	})

	t.Run("file_update_modification_time", func(t *testing.T) {
		file := &File{
			Path:      "/path/to/test.md",
			Size:      100,
			ModTime:   time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			UpdatedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		}

		newModTime := time.Date(2023, 12, 25, 10, 30, 0, 0, time.UTC)
		oldUpdatedAt := file.UpdatedAt

		file.UpdateModificationTime(newModTime)

		assert.Equal(t, newModTime.Unix(), file.ModTime.Unix(), "ModTime should be updated")
		assert.True(t, file.UpdatedAt.After(oldUpdatedAt), "UpdatedAt should be refreshed")
	})

	t.Run("file_touch", func(t *testing.T) {
		file := &File{
			Path:      "/path/to/test.md",
			Size:      100,
			ModTime:   time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			UpdatedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		}

		oldUpdatedAt := file.UpdatedAt
		time.Sleep(1 * time.Millisecond) // Ensure different timestamp

		file.Touch()

		assert.True(t, file.UpdatedAt.After(oldUpdatedAt), "UpdatedAt should be refreshed by Touch")
	})

	t.Run("file_json_serialization", func(t *testing.T) {
		file := &File{
			ID:        1,
			Path:      "/path/to/test.md",
			Size:      1024,
			ModTime:   time.Date(2023, 12, 25, 10, 30, 0, 0, time.UTC),
			CreatedAt: time.Date(2023, 12, 1, 0, 0, 0, 0, time.UTC),
			UpdatedAt: time.Date(2023, 12, 25, 10, 30, 0, 0, time.UTC),
		}

		data, err := file.ToJSON()
		require.NoError(t, err, "Should serialize to JSON without error")

		var parsed map[string]interface{}
		err = json.Unmarshal(data, &parsed)
		require.NoError(t, err, "Should parse JSON without error")

		assert.Equal(t, float64(1), parsed["id"], "Should contain correct ID")
		assert.Equal(t, "/path/to/test.md", parsed["path"], "Should contain correct path")
		assert.Equal(t, float64(1024), parsed["size"], "Should contain correct size")
	})
}
