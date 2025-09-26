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
---
# Second Document
This is the second test document.
`), 0644)
	require.NoError(t, err)

	// Test basic query with single key-value pair
	t.Run("basic_key_value_query", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "author:John")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "doc1.md", "Should find matching file")
		assert.NotContains(t, outputStr, "doc2.md", "Should not find non-matching file")
	})

	// Test key existence query
	t.Run("key_existence_query", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "tags")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "doc1.md", "Should find files with tags")
		assert.Contains(t, outputStr, "doc2.md", "Should find files with tags")
	})

	// Test path pattern query
	t.Run("path_pattern_query", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "path:*.md")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "doc1.md", "Should match markdown files")
		assert.Contains(t, outputStr, "doc2.md", "Should match markdown files")
	})

	// Test complex query with multiple criteria
	t.Run("complex_query", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "author:John", "tags:go")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "doc1.md", "Should find file matching all criteria")
		assert.NotContains(t, outputStr, "doc2.md", "Should not find file not matching all criteria")
	})

	// Test JSON output format
	t.Run("json_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "author:John", "--format", "json")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "{", "Should contain JSON")
		assert.Contains(t, outputStr, "path", "Should contain path field")
		assert.Contains(t, outputStr, "metadata", "Should contain metadata field")
	})

	// Test table output format
	t.Run("table_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "tags", "--format", "table")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "|", "Should contain table separators")
		assert.Contains(t, outputStr, "Path", "Should contain table headers")
	})

	// Test custom database path
	t.Run("custom_database_path", func(t *testing.T) {
		customDB := filepath.Join(tempDir, "custom.db")
		cmd := exec.Command("md-index", "query", "author:John", "--database-path", customDB)
		output, err := cmd.CombinedOutput()

		// Should fail because custom database doesn't exist
		assert.Error(t, err, "Expected error for non-existent database")
		assert.Equal(t, 2, cmd.ProcessState.ExitCode(), "Expected exit code 2")

		outputStr := string(output)
		assert.Contains(t, outputStr, "database", "Should mention database error")
	})

	// Test no results found
	t.Run("no_results_found", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "author:NonExistent")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.Contains(t, outputStr, "No files found", "Should indicate no results")
	})

	// Test invalid query syntax
	t.Run("invalid_query_syntax", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "invalid=syntax")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for invalid syntax")
		assert.Equal(t, 1, cmd.ProcessState.ExitCode(), "Expected exit code 1")

		outputStr := string(output)
		assert.Contains(t, outputStr, "syntax", "Should mention syntax error")
	})

	// Test missing query criteria
	t.Run("missing_query_criteria", func(t *testing.T) {
		cmd := exec.Command("md-index", "query")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for missing criteria")
		assert.Equal(t, 1, cmd.ProcessState.ExitCode(), "Expected exit code 1")

		outputStr := string(output)
		assert.Contains(t, outputStr, "required", "Should indicate criteria is required")
	})

	// Test limit flag
	t.Run("limit_results", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "tags", "--limit", "1")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		lines := strings.Split(strings.TrimSpace(outputStr), "\n")
		// Should have limited number of results (exact count depends on format)
		assert.LessOrEqual(t, len(lines), 5, "Should limit results")
	})

	// Test sort flag
	t.Run("sort_results", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "tags", "--sort", "path")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		// Should contain both files in sorted order
		doc1Pos := strings.Index(outputStr, "doc1.md")
		doc2Pos := strings.Index(outputStr, "doc2.md")
		assert.Less(t, doc1Pos, doc2Pos, "Results should be sorted by path")
	})

	// Test invalid output format
	t.Run("invalid_output_format", func(t *testing.T) {
		cmd := exec.Command("md-index", "query", "tags", "--format", "invalid")
		cmd.Env = append(os.Environ(), "MD_INDEX_DATABASE="+dbPath)
		output, err := cmd.CombinedOutput()

		assert.Error(t, err, "Expected error for invalid format")
		assert.Equal(t, 1, cmd.ProcessState.ExitCode(), "Expected exit code 1")

		outputStr := string(output)
		assert.Contains(t, outputStr, "format", "Should mention format error")
	})
}
