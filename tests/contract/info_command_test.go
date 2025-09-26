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
	dbDir := t.TempDir()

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

	// Index the files first
	cmd := exec.Command("md-index", "index", tempDir, "--db-dir", dbDir)
	_, err = cmd.CombinedOutput()
	require.NoError(t, err, "Failed to index test files")

	// Test basic info output
	t.Run("basic_info_output", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Database Information", "Should show database info section")
		assert.Contains(t, outputStr, "Total Files:", "Should show total files count")
		assert.Contains(t, outputStr, "Total Metadata Entries:", "Should show metadata count")
		assert.Contains(t, outputStr, "Last Indexed:", "Should show last indexed time")
	})

	// Test detailed info with --detailed flag
	t.Run("detailed_info_output", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--detailed", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Database Size:", "Should show database size")
		assert.Contains(t, outputStr, "Top Metadata Keys", "Should list top metadata keys")
		assert.Contains(t, outputStr, "File Size Statistics", "Should show file size stats")
		assert.Contains(t, outputStr, "Top Directories", "Should show directory stats")
	})

	// Test JSON output format
	t.Run("json_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--format", "json", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "{", "Should contain JSON")
		assert.Contains(t, outputStr, "database_path", "Should contain database path field")
		assert.Contains(t, outputStr, "total_files", "Should contain total files field")
		assert.Contains(t, outputStr, "total_metadata_entries", "Should contain metadata entries field")
		assert.Contains(t, outputStr, "last_indexed", "Should contain last indexed field")
	})

	// Test table output format (default)
	t.Run("table_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--format", "table", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Database Information", "Should contain structured sections")
		assert.Contains(t, outputStr, "File Statistics", "Should contain file statistics section")
		assert.Contains(t, outputStr, "Metadata Statistics", "Should contain metadata section")
	})

	// Test custom database directory
	t.Run("custom_database_directory", func(t *testing.T) {
		customDBDir := t.TempDir()
		cmd := exec.Command("md-index", "info", "--db-dir", customDBDir)
		output, err := cmd.CombinedOutput()

		// Should fail because custom database doesn't exist
		assert.Error(t, err, "Expected error for non-existent database")
		assert.NotEqual(t, 0, cmd.ProcessState.ExitCode(), "Expected non-zero exit code")

		outputStr := string(output)
		assert.Contains(t, strings.ToLower(outputStr), "database", "Should mention database error")
	})

	// Test with non-existent default database
	t.Run("non_existent_default_database", func(t *testing.T) {
		nonExistentDir := "/tmp/non-existent-md-index-db-dir"
		cmd := exec.Command("md-index", "info", "--db-dir", nonExistentDir)
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for non-existent database")
		assert.NotEqual(t, 0, cmd.ProcessState.ExitCode(), "Expected non-zero exit code")

		outputStr := string(output)
		assert.Contains(t, strings.ToLower(outputStr), "database", "Should mention database not found")
	})

	// Test invalid output format
	t.Run("invalid_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--format", "invalid", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for invalid format")
		assert.NotEqual(t, 0, cmd.ProcessState.ExitCode(), "Expected non-zero exit code")

		outputStr := string(output)
		assert.Contains(t, strings.ToLower(outputStr), "format", "Should mention format error")
	})

	// Test database path display
	t.Run("database_path_display", func(t *testing.T) {
		cmd := exec.Command("md-index", "info", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Database Path:", "Should show database path label")
	})
}
