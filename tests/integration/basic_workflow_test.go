package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBasicWorkflow(t *testing.T) {
	// Set up temporary test directory
	tempDir := t.TempDir()

	// Create test directory structure with markdown files
	docsDir := filepath.Join(tempDir, "docs")
	err := os.MkdirAll(docsDir, 0755)
	require.NoError(t, err)

	// Create test files with YAML frontmatter
	testFiles := map[string]string{
		"doc1.md": `---
title: Getting Started Guide
author: John Doe
tags: [tutorial, beginner]
category: guide
date: 2023-12-25
---
# Getting Started

This is a comprehensive guide to get started with our tool.

## Installation

Follow these steps to install...
`,
		"doc2.md": `---
title: Advanced Features
author: Jane Smith  
tags: [advanced, features]
category: guide
difficulty: expert
---
# Advanced Features

Learn about the advanced capabilities...

## Configuration

Advanced configuration options...
`,
		"api/reference.md": `---
title: API Reference
author: John Doe
tags: [api, reference, development]
category: reference
version: 1.0
---
# API Reference

Complete API documentation...

## Endpoints

### GET /api/files
`,
		"README.md": `---
title: Project README
author: Team Lead
tags: [documentation, readme]
category: overview
---
# md-index Project

This is the main project documentation...
`,
	}

	// Create files and directory structure
	for filePath, content := range testFiles {
		fullPath := filepath.Join(docsDir, filePath)
		dir := filepath.Dir(fullPath)
		err := os.MkdirAll(dir, 0755)
		require.NoError(t, err)

		err = os.WriteFile(fullPath, []byte(content), 0644)
		require.NoError(t, err)
	}

	// Test the complete workflow: index -> query -> info
	t.Run("complete_workflow", func(t *testing.T) {
		// Step 1: Index the documentation directory
		t.Run("step1_index_directory", func(t *testing.T) {
			cmd := exec.Command("md-index", "index", docsDir)
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Index command should succeed")
			assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Should exit with code 0")

			outputStr := string(output)
			assert.Contains(t, outputStr, "Indexing directory:", "Should show indexing message")
			assert.Contains(t, outputStr, "4 files processed", "Should process all 4 files")
			assert.Contains(t, outputStr, "Database:", "Should show database location")

			// Verify database file was created
			dbPath := filepath.Join(docsDir, ".md-index.db")
			_, err = os.Stat(dbPath)
			assert.NoError(t, err, "Database file should be created")
		})

		// Step 2: Query by author
		t.Run("step2_query_by_author", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "author:John")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Query command should succeed")
			assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Should exit with code 0")

			outputStr := string(output)
			assert.Contains(t, outputStr, "doc1.md", "Should find doc1.md")
			assert.Contains(t, outputStr, "reference.md", "Should find reference.md")
			assert.NotContains(t, outputStr, "doc2.md", "Should not find doc2.md")
		})

		// Step 3: Query by tag
		t.Run("step3_query_by_tag", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "tags:tutorial")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Query command should succeed")
			assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Should exit with code 0")

			outputStr := string(output)
			assert.Contains(t, outputStr, "doc1.md", "Should find tutorial document")
			assert.NotContains(t, outputStr, "doc2.md", "Should not find non-tutorial docs")
		})

		// Step 4: Query by category
		t.Run("step4_query_by_category", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "category:guide")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Query command should succeed")
			assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Should exit with code 0")

			outputStr := string(output)
			assert.Contains(t, outputStr, "doc1.md", "Should find guide documents")
			assert.Contains(t, outputStr, "doc2.md", "Should find guide documents")
			assert.NotContains(t, outputStr, "reference.md", "Should not find reference docs")
		})

		// Step 5: Complex query with multiple criteria
		t.Run("step5_complex_query", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "author:John", "category:reference")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Query command should succeed")
			assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Should exit with code 0")

			outputStr := string(output)
			assert.Contains(t, outputStr, "reference.md", "Should find matching reference doc")
			assert.NotContains(t, outputStr, "doc1.md", "Should not find non-reference docs")
			assert.NotContains(t, outputStr, "doc2.md", "Should not find docs by other authors")
		})

		// Step 6: Path pattern query
		t.Run("step6_path_pattern_query", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "path:api/*")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Query command should succeed")
			assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Should exit with code 0")

			outputStr := string(output)
			assert.Contains(t, outputStr, "reference.md", "Should find files in api directory")
			assert.NotContains(t, outputStr, "doc1.md", "Should not find root-level docs")
		})

		// Step 7: Get database info
		t.Run("step7_database_info", func(t *testing.T) {
			cmd := exec.Command("md-index", "info")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Info command should succeed")
			assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Should exit with code 0")

			outputStr := string(output)
			assert.Contains(t, outputStr, "Total files: 4", "Should show correct file count")
			assert.Contains(t, outputStr, "Database:", "Should show database path")
			assert.Contains(t, outputStr, "Last updated:", "Should show last update time")
		})

		// Step 8: Update a file and re-index
		t.Run("step8_update_and_reindex", func(t *testing.T) {
			// Modify one of the test files
			updatedContent := `---
title: Getting Started Guide (Updated)
author: John Doe
tags: [tutorial, beginner, updated]
category: guide
date: 2023-12-26
---
# Getting Started (Updated)

This guide has been updated with new information...
`
			updatedFilePath := filepath.Join(docsDir, "doc1.md")
			err := os.WriteFile(updatedFilePath, []byte(updatedContent), 0644)
			require.NoError(t, err)

			// Re-index
			cmd := exec.Command("md-index", "index", docsDir)
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Re-index should succeed")
			assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Should exit with code 0")

			// Query for the updated content
			cmd = exec.Command("md-index", "query", "tags:updated")
			cmd.Dir = docsDir
			output, err = cmd.CombinedOutput()

			assert.NoError(t, err, "Query for updated tag should succeed")
			outputStr := string(output)
			assert.Contains(t, outputStr, "doc1.md", "Should find updated document")
		})
	})

	t.Run("workflow_with_different_formats", func(t *testing.T) {
		// Test JSON output format
		t.Run("json_output", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "category:guide", "--format", "json")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "JSON query should succeed")
			outputStr := string(output)
			assert.Contains(t, outputStr, `"path"`, "Should contain path field")
			assert.Contains(t, outputStr, `"metadata"`, "Should contain metadata field")
		})

		// Test table output format
		t.Run("table_output", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "author:John", "--format", "table")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Table query should succeed")
			outputStr := string(output)
			assert.Contains(t, outputStr, "|", "Should contain table separators")
			assert.Contains(t, outputStr, "Path", "Should contain table headers")
		})
	})

	t.Run("workflow_with_limits_and_sorting", func(t *testing.T) {
		// Test result limiting
		t.Run("limit_results", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "category:guide", "--limit", "1")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Limited query should succeed")
			outputStr := string(output)
			lines := strings.Split(strings.TrimSpace(outputStr), "\n")
			// Should have limited results (exact count depends on format)
			assert.LessOrEqual(t, len(lines), 3, "Should limit output lines")
		})

		// Test result sorting
		t.Run("sort_results", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "tags", "--sort", "path")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Sorted query should succeed")
			outputStr := string(output)

			// Find positions of different files to verify sort order
			readmePos := strings.Index(outputStr, "README.md")
			doc1Pos := strings.Index(outputStr, "doc1.md")

			if readmePos != -1 && doc1Pos != -1 {
				assert.Less(t, readmePos, doc1Pos, "Results should be sorted by path (README before doc1)")
			}
		})
	})

	t.Run("workflow_error_handling", func(t *testing.T) {
		// Test querying non-existent metadata
		t.Run("query_nonexistent_metadata", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "nonexistent:value")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Query should succeed even with no results")
			assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Should exit with code 0")

			outputStr := string(output)
			assert.Contains(t, outputStr, "No files found", "Should indicate no results")
		})

		// Test info on fresh database
		t.Run("info_after_operations", func(t *testing.T) {
			cmd := exec.Command("md-index", "info", "--verbose")
			cmd.Dir = docsDir
			output, err := cmd.CombinedOutput()

			assert.NoError(t, err, "Info command should succeed")
			outputStr := string(output)
			assert.Contains(t, outputStr, "Total files: 4", "Should show correct file count")
			assert.Contains(t, outputStr, "Available metadata keys:", "Should show available keys")
		})
	})
}
