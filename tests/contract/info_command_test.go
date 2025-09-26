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

func TestInfoCommand(t *testing.T) {
	// Set up temporary test directory with database
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, ".md-index.db")

	// Create test files with YAML frontmatter
	testFile1 := filepath.Join(tempDir, "doc1.md")
	err := os.WriteFile(testFile1, []byte(`---
title: First Document
author: John Doe
tags: [go, programming]
---
# First Document
This is the first test document.
`), 0644)
	require.NoError(t, err)

	testFile2 := filepath.Join(tempDir, "doc2.md")
	err = os.WriteFile(testFile2, []byte(`---
title: Second Document  
author: Jane Smith
tags: [python, data]
category: tutorial
---
# Second Document
This is the second test document.
`), 0644)
	require.NoError(t, err)

	// Test basic info output
	t.Run("basic_info_output", func(t *testing.T) {
		cmd := exec.Command("md-index", "info")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Database:", "Should show database info")
		assert.Contains(t, outputStr, "Total files:", "Should show total files count")
		assert.Contains(t, outputStr, "Total metadata entries:", "Should show metadata count")
		assert.Contains(t, outputStr, "Last updated:", "Should show last update time")
	})

	// Test detailed info with --verbose flag
	t.Run("verbose_info_output", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--verbose")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Database version:", "Should show database version")
		assert.Contains(t, outputStr, "Schema version:", "Should show schema version")
		assert.Contains(t, outputStr, "Database size:", "Should show database file size")
		assert.Contains(t, outputStr, "Available metadata keys:", "Should list metadata keys")
	})

	// Test JSON output format
	t.Run("json_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--format", "json")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "{", "Should contain JSON")
		assert.Contains(t, outputStr, "database_path", "Should contain database path field")
		assert.Contains(t, outputStr, "total_files", "Should contain total files field")
		assert.Contains(t, outputStr, "metadata_entries", "Should contain metadata entries field")
		assert.Contains(t, outputStr, "last_updated", "Should contain last updated field")
	})

	// Test table output format
	t.Run("table_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--format", "table")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "|", "Should contain table separators")
		assert.Contains(t, outputStr, "Property", "Should contain table headers")
		assert.Contains(t, outputStr, "Value", "Should contain table headers")
	})

	// Test custom database path
	t.Run("custom_database_path", func(t *testing.T) {
		customDB := filepath.Join(tempDir, "custom.db")
		cmd := exec.Command("md-index", "info", "--database-path", customDB)
		output, err := cmd.CombinedOutput()

		// Should fail because custom database doesn't exist
		assert.Error(t, err, "Expected error for non-existent database")
		assert.Equal(t, 2, cmd.ProcessState.ExitCode(), "Expected exit code 2")

		outputStr := string(output)
		assert.Contains(t, outputStr, "database", "Should mention database error")
	})

	// Test with non-existent default database
	t.Run("non_existent_default_database", func(t *testing.T) {
		emptyDir := t.TempDir()
		cmd := exec.Command("md-index", "info")
		cmd.Dir = emptyDir
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for non-existent database")
		assert.Equal(t, 2, cmd.ProcessState.ExitCode(), "Expected exit code 2")

		outputStr := string(output)
		assert.Contains(t, outputStr, "database", "Should mention database not found")
	})

	// Test metadata statistics
	t.Run("metadata_statistics", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--stats")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Metadata key statistics:", "Should show metadata statistics")
		assert.Contains(t, outputStr, "title:", "Should list title key statistics")
		assert.Contains(t, outputStr, "author:", "Should list author key statistics")
		assert.Contains(t, outputStr, "tags:", "Should list tags key statistics")
	})

	// Test file type distribution
	t.Run("file_type_distribution", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--files")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "File distribution:", "Should show file distribution")
		assert.Contains(t, outputStr, ".md", "Should show markdown file count")
		assert.Contains(t, outputStr, "Total size:", "Should show total size of indexed files")
	})

	// Test database health check
	t.Run("database_health_check", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--health")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Database health:", "Should show health check")
		assert.Contains(t, outputStr, "OK", "Should indicate healthy database")
		assert.Contains(t, outputStr, "Integrity check:", "Should perform integrity check")
	})

	// Test invalid output format
	t.Run("invalid_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--format", "invalid")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for invalid format")
		assert.Equal(t, 1, cmd.ProcessState.ExitCode(), "Expected exit code 1")

		outputStr := string(output)
		assert.Contains(t, outputStr, "format", "Should mention format error")
	})

	// Test combined flags
	t.Run("combined_flags", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--verbose", "--stats", "--files")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Database version:", "Should show verbose info")
		assert.Contains(t, outputStr, "Metadata key statistics:", "Should show statistics")
		assert.Contains(t, outputStr, "File distribution:", "Should show file distribution")
	})

	// Test quiet mode (minimal output)
	t.Run("quiet_mode", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--quiet")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := strings.TrimSpace(string(output))
		lines := strings.Split(outputStr, "\n")
		assert.LessOrEqual(t, len(lines), 3, "Quiet mode should have minimal output")
	})

	// Test database path display
	t.Run("database_path_display", func(t *testing.T) {
		cmd := exec.Command("md-index", "info")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, dbPath, "Should show correct database path")
	})
}
