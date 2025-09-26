package models_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"md-index/src/models"
)

func TestNewFile(t *testing.T) {
	// Create a temporary file for testing
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	content := "# Test\nSome content"

	err := os.WriteFile(testFile, []byte(content), 0644)
	require.NoError(t, err)

	t.Run("successful_file_creation", func(t *testing.T) {
		file, err := models.NewFile(testFile)
		require.NoError(t, err)
		require.NotNil(t, file)

		assert.Equal(t, testFile, file.Path)
		assert.False(t, file.LastModified.IsZero())
		assert.False(t, file.IndexedAt.IsZero())
		assert.NotNil(t, file.FileSize)
		assert.Equal(t, int64(len(content)), *file.FileSize)
		assert.False(t, file.HasFrontmatter) // Default value
		assert.Equal(t, int64(0), file.ID)   // Not set until saved to DB
	})

	t.Run("nonexistent_file", func(t *testing.T) {
		nonexistentFile := filepath.Join(tmpDir, "nonexistent.md")

		file, err := models.NewFile(nonexistentFile)
		assert.Error(t, err)
		assert.Nil(t, file)
		assert.Contains(t, err.Error(), "failed to get file info")
	})
}

func TestFile_NeedsReindexing(t *testing.T) {
	// Create a temporary file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	err := os.WriteFile(testFile, []byte("content"), 0644)
	require.NoError(t, err)

	t.Run("file_modified_after_indexing", func(t *testing.T) {
		file := &models.File{
			Path:         testFile,
			LastModified: time.Now().Add(-1 * time.Hour), // 1 hour ago
			IndexedAt:    time.Now().Add(-2 * time.Hour), // 2 hours ago (indexed before modification)
		}

		// Modify the file
		time.Sleep(10 * time.Millisecond)
		err := os.WriteFile(testFile, []byte("new content"), 0644)
		require.NoError(t, err)

		assert.True(t, file.NeedsReindexing())
	})

	t.Run("file_not_modified_after_indexing", func(t *testing.T) {
		fileInfo, err := os.Stat(testFile)
		require.NoError(t, err)

		file := &models.File{
			Path:         testFile,
			LastModified: fileInfo.ModTime(),
			IndexedAt:    time.Now(), // Indexed after the file modification
		}

		assert.False(t, file.NeedsReindexing())
	})

	t.Run("nonexistent_file_needs_reindexing", func(t *testing.T) {
		nonexistentFile := filepath.Join(tmpDir, "gone.md")
		file := &models.File{
			Path:         nonexistentFile,
			LastModified: time.Now().Add(-1 * time.Hour),
			IndexedAt:    time.Now().Add(-30 * time.Minute),
		}

		assert.True(t, file.NeedsReindexing())
	})
}

func TestFile_IsStale(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("existing_file_not_stale", func(t *testing.T) {
		testFile := filepath.Join(tmpDir, "existing.md")
		err := os.WriteFile(testFile, []byte("content"), 0644)
		require.NoError(t, err)

		file := &models.File{Path: testFile}
		assert.False(t, file.IsStale())
	})

	t.Run("nonexistent_file_is_stale", func(t *testing.T) {
		nonexistentFile := filepath.Join(tmpDir, "nonexistent.md")
		file := &models.File{Path: nonexistentFile}
		assert.True(t, file.IsStale())
	})
}
