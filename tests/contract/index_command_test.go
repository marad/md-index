package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIndexCommand(t *testing.T) {
	// Set up temporary test directory
	tempDir := t.TempDir()

	// Create test files with YAML frontmatter
	testFile := filepath.Join(tempDir, "test.md")
	err := os.WriteFile(testFile, []byte(`---
title: Test Document
author: Test Author
---
# Content
This is test content.
`), 0644)
	require.NoError(t, err)

	// Test successful indexing
	t.Run("successful_indexing", func(t *testing.T) {
		cmd := exec.Command("md-index", "index", tempDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Starting indexing operation", "Should show indexing start")
		assert.Contains(t, outputStr, "Found files to process", "Should show files found")
		assert.Contains(t, outputStr, "Files processed:", "Should show processing results")
		assert.Contains(t, outputStr, "Indexing completed", "Should show completion")
	})

	// Test with --verbose flag
	t.Run("verbose_mode", func(t *testing.T) {
		cmd := exec.Command("md-index", "index", tempDir, "--verbose", "--force")
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Using config file:", "Verbose should show config info")
		assert.Contains(t, outputStr, "Processed file", "Verbose should show individual file processing")
	})

	// Test with --force flag (instead of --quiet which doesn't exist)
	t.Run("force_mode", func(t *testing.T) {
		// First index the files normally
		cmd := exec.Command("md-index", "index", tempDir)
		_, err := cmd.CombinedOutput()
		require.NoError(t, err)

		// Then force re-index
		cmd = exec.Command("md-index", "index", tempDir, "--force")
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Files processed:", "Force mode should show processing results")
	})

	// Test with workers flag (instead of --dry-run which doesn't exist)
	t.Run("workers_option", func(t *testing.T) {
		cmd := exec.Command("md-index", "index", tempDir, "--workers", "2")
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "workers=2", "Should show worker configuration")
	})

	// Test custom database directory (using --db-dir for new database)
	t.Run("custom_database_dir", func(t *testing.T) {
		// Use a completely separate temp directory for this test
		separateTempDir := t.TempDir()
		customDBDir := filepath.Join(separateTempDir, "db")
		err := os.MkdirAll(customDBDir, 0755)
		require.NoError(t, err)

		// Create test file in the separate directory
		testFile := filepath.Join(separateTempDir, "test.md")
		err = os.WriteFile(testFile, []byte(`---
title: Test Document
author: Test Author
---
# Content
This is test content.
`), 0644)
		require.NoError(t, err)

		cmd := exec.Command("md-index", "index", separateTempDir, "--db-dir", customDBDir)
		_, err = cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		// Database should be created in custom directory
		dbPath := filepath.Join(customDBDir, ".md-index.db")
		_, err = os.Stat(dbPath)
		assert.NoError(t, err, "Custom database should be created")
	})

	// Test invalid directory
	t.Run("invalid_directory", func(t *testing.T) {
		cmd := exec.Command("md-index", "index", "/nonexistent/directory")
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for invalid directory")
		assert.Equal(t, 1, cmd.ProcessState.ExitCode(), "Expected exit code 1")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Error:", "Should show error message")
		assert.Contains(t, outputStr, "no such file or directory", "Should show specific error")
	})

	// Test missing directory argument - should use current directory
	t.Run("missing_directory_argument", func(t *testing.T) {
		// Change to temp directory and run index without arguments
		oldDir, err := os.Getwd()
		require.NoError(t, err)
		defer os.Chdir(oldDir)

		err = os.Chdir(tempDir)
		require.NoError(t, err)

		cmd := exec.Command("md-index", "index")
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Should use current directory when no directory specified")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Files processed:", "Should process files in current directory")
	})

	// Test permission denied scenario
	t.Run("permission_denied", func(t *testing.T) {
		if os.Getuid() == 0 {
			t.Skip("Running as root, cannot test permission denied")
		}

		// Create directory with no read permissions
		restrictedDir := filepath.Join(tempDir, "restricted")
		err := os.Mkdir(restrictedDir, 0000)
		require.NoError(t, err)
		defer os.Chmod(restrictedDir, 0755) // Restore permissions for cleanup

		cmd := exec.Command("md-index", "index", restrictedDir)
		output, err := cmd.CombinedOutput()

		// The app handles permission errors gracefully, so it doesn't exit with error
		assert.NoError(t, err, "App handles permission errors gracefully")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Error accessing path", "Should show permission warning")
		assert.Contains(t, outputStr, "permission denied", "Should show permission error details")
	})

	// Test --force flag (renamed from --force-rebuild)
	t.Run("force_rebuild", func(t *testing.T) {
		// First, create initial index
		cmd := exec.Command("md-index", "index", tempDir)
		_, err := cmd.CombinedOutput()
		require.NoError(t, err)

		// Then force rebuild using --force flag
		cmd = exec.Command("md-index", "index", tempDir, "--force")
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful rebuild")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Starting indexing operation", "Should show indexing message")
		assert.Contains(t, outputStr, "force=true", "Should show force mode enabled")
	})
}
