package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
		assert.Contains(t, outputStr, "Indexing directory:", "Should show indexing directory")
		assert.Contains(t, outputStr, "Found", "Should show files found")
		assert.Contains(t, outputStr, "processed", "Should show processing results")
		assert.Contains(t, outputStr, "Database:", "Should show database info")
	})

	// Test with --verbose flag
	t.Run("verbose_mode", func(t *testing.T) {
		cmd := exec.Command("md-index", "index", tempDir, "--verbose")
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Processed:", "Verbose should show individual files")
	})

	// Test with --quiet flag
	t.Run("quiet_mode", func(t *testing.T) {
		cmd := exec.Command("md-index", "index", tempDir, "--quiet")
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Empty(t, strings.TrimSpace(outputStr), "Quiet mode should suppress output")
	})

	// Test with --dry-run flag
	t.Run("dry_run_mode", func(t *testing.T) {
		cmd := exec.Command("md-index", "index", tempDir, "--dry-run")
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "would be", "Dry run should show what would happen")

		// Database should not be created in dry run mode
		dbPath := filepath.Join(tempDir, ".md-index.db")
		_, err = os.Stat(dbPath)
		assert.True(t, os.IsNotExist(err), "Database should not be created in dry run")
	})

	// Test custom database path
	t.Run("custom_database_path", func(t *testing.T) {
		customDB := filepath.Join(tempDir, "custom.db")
		cmd := exec.Command("md-index", "index", tempDir, "--database-path", customDB)
		_, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		// Custom database should be created
		_, err = os.Stat(customDB)
		assert.NoError(t, err, "Custom database should be created")
	})

	// Test invalid directory
	t.Run("invalid_directory", func(t *testing.T) {
		cmd := exec.Command("md-index", "index", "/nonexistent/directory")
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for invalid directory")
		assert.Equal(t, 1, cmd.ProcessState.ExitCode(), "Expected exit code 1")

		outputStr := string(output)
		assert.Contains(t, outputStr, "error", "Should show error message")
	})

	// Test missing directory argument
	t.Run("missing_directory_argument", func(t *testing.T) {
		cmd := exec.Command("md-index", "index")
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for missing directory")
		assert.Equal(t, 1, cmd.ProcessState.ExitCode(), "Expected exit code 1")

		outputStr := string(output)
		assert.Contains(t, outputStr, "required", "Should indicate directory is required")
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

		assert.Error(t, err, "Expected error for permission denied")
		assert.Equal(t, 3, cmd.ProcessState.ExitCode(), "Expected exit code 3 for permission denied")

		outputStr := string(output)
		assert.Contains(t, outputStr, "permission", "Should show permission error")
	})

	// Test --force-rebuild flag
	t.Run("force_rebuild", func(t *testing.T) {
		// First, create initial index
		cmd := exec.Command("md-index", "index", tempDir)
		_, err := cmd.CombinedOutput()
		require.NoError(t, err)

		// Then force rebuild
		cmd = exec.Command("md-index", "index", tempDir, "--force-rebuild")
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful rebuild")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Indexing directory:", "Should show indexing message")
	})
}
