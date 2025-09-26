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

func TestQueryCommand(t *testing.T) {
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
---
# Second Document
This is the second test document.
`), 0644)
	require.NoError(t, err)

	// Index the files first
	cmd := exec.Command("md-index", "index", tempDir, "--db-dir", dbDir)
	_, err = cmd.CombinedOutput()
	require.NoError(t, err, "Failed to index test files")

	// Test basic query with single key-value pair
	t.Run("basic_key_value_query", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "author:John", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "doc1.md", "Should find matching file")
		assert.NotContains(t, outputStr, "doc2.md", "Should not find non-matching file")
	})

	// Test key existence query
	t.Run("key_existence_query", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "tags", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "doc1.md", "Should find files with tags")
		assert.Contains(t, outputStr, "doc2.md", "Should find files with tags")
	})

	// Test path pattern query
	t.Run("path_pattern_query", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "path:*.md", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "doc1.md", "Should match markdown files")
		assert.Contains(t, outputStr, "doc2.md", "Should match markdown files")
	})

	// Test complex query with multiple criteria
	t.Run("complex_query", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "author:John", "tags:go", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "doc1.md", "Should find file matching all criteria")
		assert.NotContains(t, outputStr, "doc2.md", "Should not find file not matching all criteria")
	})

	// Test JSON output format
	t.Run("json_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "author:John", "--format", "json", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "{", "Should contain JSON")
		assert.Contains(t, outputStr, "path", "Should contain path field")
		assert.Contains(t, outputStr, "metadata", "Should contain metadata field")
	})

	// Test table output format (default)
	t.Run("table_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "tags", "--format", "table", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "Path", "Should contain path column header")
		assert.Contains(t, outputStr, "Modified", "Should contain modified column header")
	})

	// Test custom database directory
	t.Run("custom_database_directory", func(t *testing.T) {
		customDBDir := t.TempDir()
		cmd := exec.Command("md-index", "query", "author:John", "--db-dir", customDBDir)
		output, err := cmd.CombinedOutput()

		// Should fail because custom database doesn't exist
		assert.Error(t, err, "Expected error for non-existent database")
		assert.NotEqual(t, 0, cmd.ProcessState.ExitCode(), "Expected non-zero exit code")

		outputStr := string(output)
		assert.Contains(t, strings.ToLower(outputStr), "database", "Should mention database error")
	})

	// Test no results found
	t.Run("no_results_found", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "author:NonExistent", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "No files found", "Should indicate no results")
	})

	// Test invalid query syntax
	t.Run("invalid_query_syntax", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "invalid=syntax", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for invalid syntax")
		assert.NotEqual(t, 0, cmd.ProcessState.ExitCode(), "Expected non-zero exit code")

		outputStr := string(output)
		assert.Contains(t, strings.ToLower(outputStr), "syntax", "Should mention syntax error")
	})

	// Test missing query criteria
	t.Run("missing_query_criteria", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for missing criteria")
		assert.NotEqual(t, 0, cmd.ProcessState.ExitCode(), "Expected non-zero exit code")

		outputStr := string(output)
		assert.Contains(t, strings.ToLower(outputStr), "arg", "Should indicate argument is required")
	})

	// Test limit flag
	t.Run("limit_results", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "tags", "--limit", "1", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		// Count the actual result files in the output (exclude headers and metadata)
		lines := strings.Split(strings.TrimSpace(outputStr), "\n")
		resultLines := 0
		for _, line := range lines {
			// Look for lines containing our test files (doc1.md or doc2.md)
			if strings.Contains(line, "doc1.md") || strings.Contains(line, "doc2.md") {
				resultLines++
			}
		}
		assert.Equal(t, 1, resultLines, "Should limit results to 1")
	})

	// Test invalid output format
	t.Run("invalid_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "tags", "--format", "invalid", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for invalid format")
		assert.NotEqual(t, 0, cmd.ProcessState.ExitCode(), "Expected non-zero exit code")

		outputStr := string(output)
		assert.Contains(t, strings.ToLower(outputStr), "format", "Should mention format error")
	})
}
