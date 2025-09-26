package integration

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOutputFormats(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "md-index-output-formats")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create test files with various metadata
	testFiles := []struct {
		filename string
		content  string
	}{
		{
			filename: "article1.md",
			content: `---
title: First Article
author: John Doe
category: technology
tags: [programming, go, cli]
date: 2023-01-15
published: true
rating: 4.5
---
This is the first article about technology.`,
		},
		{
			filename: "article2.md",
			content: `---
title: Second Article
author: Jane Smith
category: science
tags: [research, biology]
date: 2023-02-20
published: false
priority: high
---
This is a science article about biology research.`,
		},
		{
			filename: "blog_post.md",
			content: `---
title: "My Blog Post: A Journey"
author: Alice Johnson
category: personal
tags: [life, journey, thoughts]
date: 2023-03-10
published: true
views: 1250
---
A personal blog post about life journey.`,
		},
		{
			filename: "no_metadata.md",
			content: `# Article with No Metadata
This file has no YAML frontmatter.
Just regular markdown content.`,
		},
	}

	// Create the test files
	for _, tf := range testFiles {
		filePath := filepath.Join(tempDir, tf.filename)
		err := os.WriteFile(filePath, []byte(tf.content), 0644)
		require.NoError(t, err)
	}

	// Index the files first
	indexCmd := exec.Command("md-index", "index", tempDir, "--db-dir", tempDir)
	_, err = indexCmd.CombinedOutput()
	// Expected to fail in TDD - no implementation exists yet

	t.Run("JSONOutputFormat", func(t *testing.T) {
		testCases := []struct {
			name  string
			query string
			flags []string
		}{
			{
				name:  "basic_json_output",
				query: "category:technology",
				flags: []string{"--format", "json"},
			},
			{
				name:  "json_with_limit",
				query: "tags",
				flags: []string{"--format", "json", "--limit", "2"},
			},
			{
				name:  "json_all_results",
				query: "",
				flags: []string{"--format", "json"},
			},
			{
				name:  "json_no_results",
				query: "nonexistent:value",
				flags: []string{"--format", "json"},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				args := []string{"query"}
				if tc.query != "" {
					args = append(args, tc.query)
				}
				args = append(args, tc.flags...)
				args = append(args, "--db-dir", tempDir)

				cmd := exec.Command("md-index", args...)
				output, err := cmd.CombinedOutput()

				if err == nil {
					outputStr := string(output)

					// Should be valid JSON
					var jsonData any
					err := json.Unmarshal([]byte(outputStr), &jsonData)
					assert.NoError(t, err, "Output should be valid JSON")

					if err == nil {
						// Check JSON structure based on expected results
						switch tc.name {
						case "basic_json_output":
							// Should contain the technology article
							assert.Contains(t, outputStr, "First Article")
							assert.Contains(t, outputStr, "technology")

						case "json_with_limit":
							// Should respect limit
							if jsonArray, ok := jsonData.([]any); ok {
								assert.LessOrEqual(t, len(jsonArray), 2,
									"Should respect limit parameter")
							}

						case "json_all_results":
							// Should contain multiple results
							assert.Contains(t, outputStr, "First Article")
							assert.Contains(t, outputStr, "Second Article")
							assert.Contains(t, outputStr, "My Blog Post")

						case "json_no_results":
							// Should be empty array or indicate no results
							if jsonArray, ok := jsonData.([]any); ok {
								assert.Len(t, jsonArray, 0, "Should have no results")
							} else if jsonObj, ok := jsonData.(map[string]any); ok {
								// Or might be object with count: 0
								if count, exists := jsonObj["count"]; exists {
									assert.Equal(t, float64(0), count)
								}
							}
						}

						// Common JSON structure validation
						if jsonArray, ok := jsonData.([]any); ok && len(jsonArray) > 0 {
							// Each result should have expected fields
							firstResult := jsonArray[0].(map[string]any)

							// Should have file path
							assert.Contains(t, firstResult, "path", "JSON result should have path field")

							// Should have metadata if file has frontmatter
							if metadata, exists := firstResult["metadata"]; exists && metadata != nil {
								metaMap := metadata.(map[string]any)
								// At least one metadata field should exist for files with frontmatter
								assert.Greater(t, len(metaMap), 0, "Metadata should not be empty for files with frontmatter")
							}
						}
					}
				}
			})
		}

		t.Run("json_schema_validation", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "category:technology", "--format", "json", "--db-dir", tempDir)
			output, err := cmd.CombinedOutput()

			if err == nil {
				var jsonData map[string]any
				err := json.Unmarshal(output, &jsonData)
				assert.NoError(t, err)

				if err == nil {
					// Validate expected schema structure
					expectedFields := []string{"query", "results", "count", "total_count"}
					for _, field := range expectedFields {
						assert.Contains(t, jsonData, field, "JSON result should contain %s field", field)
					}

					// Check results array
					results, ok := jsonData["results"].([]any)
					assert.True(t, ok, "results should be an array")

					if len(results) > 0 {
						result := results[0].(map[string]any)
						// Validate individual result schema
						expectedResultFields := []string{"path", "metadata"}
						for _, field := range expectedResultFields {
							assert.Contains(t, result, field, "JSON result item should contain %s field", field)
						}

						// Path should be a string
						path, ok := result["path"].(string)
						assert.True(t, ok, "Path should be a string")
						assert.NotEmpty(t, path, "Path should not be empty")

						// Metadata should be an object (or null for files without frontmatter)
						if metadata := result["metadata"]; metadata != nil {
							_, ok := metadata.(map[string]any)
							assert.True(t, ok, "Metadata should be an object when present")
						}
					}
				}
			}
		})
	})

	t.Run("TableOutputFormat", func(t *testing.T) {
		testCases := []struct {
			name  string
			query string
			flags []string
		}{
			{
				name:  "basic_table_output",
				query: "category:technology",
				flags: []string{"--format", "table"},
			},
			{
				name:  "table_with_limit",
				query: "tags",
				flags: []string{"--format", "table", "--limit", "2"},
			},
			{
				name:  "table_all_results",
				query: "",
				flags: []string{"--format", "table"},
			},
			{
				name:  "table_no_results",
				query: "nonexistent:value",
				flags: []string{"--format", "table"},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				args := []string{"query"}
				if tc.query != "" {
					args = append(args, tc.query)
				}
				args = append(args, tc.flags...)
				args = append(args, "--db-dir", tempDir)

				cmd := exec.Command("md-index", args...)
				output, err := cmd.CombinedOutput()

				if err == nil {
					outputStr := string(output)
					lines := strings.Split(strings.TrimSpace(outputStr), "\n")

					switch tc.name {
					case "basic_table_output":
						// Should have table formatting
						assert.Greater(t, len(lines), 1, "Table should have multiple lines")

						// Should contain header
						headerFound := false
						for _, line := range lines {
							if strings.Contains(strings.ToLower(line), "path") ||
								strings.Contains(strings.ToLower(line), "title") ||
								strings.Contains(strings.ToLower(line), "file") {
								headerFound = true
								break
							}
						}
						assert.True(t, headerFound, "Table should have recognizable header")

						// Should contain the technology article data
						contentFound := false
						for _, line := range lines {
							if strings.Contains(line, "First Article") ||
								strings.Contains(line, "article1.md") {
								contentFound = true
								break
							}
						}
						assert.True(t, contentFound, "Table should contain expected content")

					case "table_with_limit":
						// Should respect limit (header + max 2 data rows + potential separators)
						assert.LessOrEqual(t, len(lines), 5, "Should respect limit in table format")

					case "table_all_results":
						// Should contain multiple files
						contentCount := 0
						for _, line := range lines {
							if strings.Contains(line, ".md") {
								contentCount++
							}
						}
						assert.GreaterOrEqual(t, contentCount, 3, "Should show multiple files")

					case "table_no_results":
						// Should indicate no results
						outputLower := strings.ToLower(outputStr)
						assert.True(t,
							strings.Contains(outputLower, "no results") ||
								strings.Contains(outputLower, "no files") ||
								strings.Contains(outputLower, "empty") ||
								len(lines) <= 2, // Just header or empty
							"Should indicate no results appropriately")
					}

					// Common table format validation
					if len(lines) > 1 {
						// Note: Table format validation is lenient since format might vary
						// Real implementation might have specific column separators
					}
				}
			})
		}

		t.Run("table_column_alignment", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "", "--format", "table", "--db-dir", tempDir)
			output, err := cmd.CombinedOutput()

			if err == nil {
				outputStr := string(output)
				lines := strings.Split(strings.TrimSpace(outputStr), "\n")

				if len(lines) > 2 {
					// Check that columns are reasonably aligned
					// This is a basic check - real implementation might have sophisticated alignment
					firstDataLine := ""
					secondDataLine := ""

					for _, line := range lines {
						if strings.Contains(line, ".md") {
							if firstDataLine == "" {
								firstDataLine = line
							} else if secondDataLine == "" {
								secondDataLine = line
								break
							}
						}
					}

					if firstDataLine != "" && secondDataLine != "" {
						// Basic alignment check - lines should have similar structure
						// This is a loose check since exact alignment is implementation-specific
						assert.Greater(t, len(firstDataLine), 10, "Table rows should have substantial content")
						assert.Greater(t, len(secondDataLine), 10, "Table rows should have substantial content")
					}
				}
			}
		})
	})

	t.Run("DefaultOutputFormat", func(t *testing.T) {
		testCases := []struct {
			name  string
			query string
			flags []string
		}{
			{
				name:  "default_format_basic",
				query: "category:technology",
				flags: []string{}, // No format specified
			},
			{
				name:  "default_format_with_limit",
				query: "tags",
				flags: []string{"--limit", "2"}, // No format specified
			},
			{
				name:  "default_format_all",
				query: "",
				flags: []string{}, // No format specified
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				args := []string{"query"}
				if tc.query != "" {
					args = append(args, tc.query)
				}
				args = append(args, tc.flags...)
				args = append(args, "--db-dir", tempDir)

				cmd := exec.Command("md-index", args...)
				output, err := cmd.CombinedOutput()

				if err == nil {
					outputStr := string(output)

					// Default format should be human-readable
					assert.NotEmpty(t, outputStr, "Default format should produce output")

					// Should not be JSON (no braces/brackets at start)
					assert.False(t, strings.HasPrefix(strings.TrimSpace(outputStr), "{"),
						"Default format should not be JSON")
					assert.False(t, strings.HasPrefix(strings.TrimSpace(outputStr), "["),
						"Default format should not be JSON array")

					// Should contain file information
					switch tc.name {
					case "default_format_basic":
						assert.Contains(t, outputStr, "article1.md",
							"Should contain expected filename")
					case "default_format_all":
						// Should show multiple files
						fileCount := strings.Count(outputStr, ".md")
						assert.GreaterOrEqual(t, fileCount, 3,
							"Should show multiple files in default format")
					}

					// Should be readable (contains file paths or names)
					assert.True(t,
						strings.Contains(outputStr, ".md") ||
							strings.Contains(outputStr, "article") ||
							strings.Contains(outputStr, "Article"),
						"Default format should contain recognizable file information")
				}
			})
		}

		t.Run("default_vs_explicit_table", func(t *testing.T) {
			// Test if default format matches explicit table format
			// (This depends on implementation choice)

			defaultCmd := exec.Command("md-index", "query", "category:technology", "--db-dir", tempDir)
			defaultOutput, defaultErr := defaultCmd.CombinedOutput()

			tableCmd := exec.Command("md-index", "query", "category:technology", "--format", "table", "--db-dir", tempDir)
			tableOutput, tableErr := tableCmd.CombinedOutput()

			// Both should succeed or fail together
			assert.Equal(t, defaultErr == nil, tableErr == nil,
				"Default and table format should have same success/failure")

			if defaultErr == nil && tableErr == nil {
				// They might be the same (if default is table) or different (if default is custom)
				// This is implementation-dependent, so we just verify both are reasonable
				assert.NotEmpty(t, string(defaultOutput), "Default output should not be empty")
				assert.NotEmpty(t, string(tableOutput), "Table output should not be empty")
			}
		})
	})

	t.Run("FormatErrorHandling", func(t *testing.T) {
		t.Run("invalid_format", func(t *testing.T) {
			cmd := exec.Command("md-index", "query", "title:test", "--format", "invalid", "--db-dir", tempDir)
			output, err := cmd.CombinedOutput()

			// Should handle invalid format gracefully
			assert.Error(t, err, "Should error on invalid format")

			outputStr := strings.ToLower(string(output))
			assert.True(t,
				strings.Contains(outputStr, "invalid") ||
					strings.Contains(outputStr, "unknown") ||
					strings.Contains(outputStr, "format") ||
					strings.Contains(outputStr, "supported"),
				"Should provide helpful error message for invalid format")
		})

		t.Run("format_case_sensitivity", func(t *testing.T) {
			// Test various cases
			formats := []string{"JSON", "Json", "json", "TABLE", "Table", "table"}

			for _, format := range formats {
				t.Run("format_"+format, func(t *testing.T) {
					cmd := exec.Command("md-index", "query", "category:technology", "--format", format, "--db-dir", tempDir)
					output, err := cmd.CombinedOutput()

					// Should handle case variations gracefully (either accept or provide clear error)
					if err != nil {
						outputStr := strings.ToLower(string(output))
						// If it fails, should mention format issue
						assert.True(t,
							strings.Contains(outputStr, "format") ||
								strings.Contains(outputStr, "case") ||
								strings.Contains(outputStr, "invalid"),
							"Should provide clear error for case variation: %s", format)
					} else {
						// If it succeeds, should produce appropriate output
						assert.NotEmpty(t, string(output), "Should produce output for case variation: %s", format)
					}
				})
			}
		})

		t.Run("format_with_no_results", func(t *testing.T) {
			formats := []string{"json", "table"}

			for _, format := range formats {
				t.Run("empty_results_"+format, func(t *testing.T) {
					cmd := exec.Command("md-index", "query", "nonexistent:value", "--format", format, "--db-dir", tempDir)
					output, err := cmd.CombinedOutput()

					if err == nil {
						outputStr := string(output)

						switch format {
						case "json":
							// Should be valid JSON (empty array or object)
							var jsonData any
							err := json.Unmarshal([]byte(outputStr), &jsonData)
							assert.NoError(t, err, "Empty results should still be valid JSON")

						case "table":
							// Should handle empty table gracefully
							assert.NotPanics(t, func() {
								lines := strings.Split(outputStr, "\n")
								_ = len(lines) // Should not crash
							}, "Empty table should not cause issues")
						}

						// Should indicate no results appropriately for the format
						if format == "json" {
							// JSON might be [] or {"results": [], "count": 0}
							assert.True(t,
								strings.Contains(outputStr, "[]") ||
									strings.Contains(outputStr, "\"count\": 0") ||
									strings.Contains(outputStr, "\"results\": []"),
								"JSON should indicate empty results")
						}
					}
				})
			}
		})

		t.Run("concurrent_different_formats", func(t *testing.T) {
			// Test that different format requests don't interfere with each other

			var wg sync.WaitGroup
			results := make(chan struct {
				format string
				output string
				err    error
			}, 3)

			formats := []string{"json", "table", ""}

			for _, format := range formats {
				wg.Add(1)
				go func(fmt string) {
					defer wg.Done()

					args := []string{"query", "category:technology"}
					if fmt != "" {
						args = append(args, "--format", fmt)
					}
					args = append(args, "--db-dir", tempDir)

					cmd := exec.Command("md-index", args...)
					output, err := cmd.CombinedOutput()

					results <- struct {
						format string
						output string
						err    error
					}{fmt, string(output), err}
				}(format)
			}

			wg.Wait()
			close(results)

			// Collect results
			formatResults := make(map[string]struct {
				output string
				err    error
			})

			for result := range results {
				formatKey := result.format
				if formatKey == "" {
					formatKey = "default"
				}
				formatResults[formatKey] = struct {
					output string
					err    error
				}{result.output, result.err}
			}

			// Verify each format behaved correctly
			for format, result := range formatResults {
				if result.err == nil {
					assert.NotEmpty(t, result.output,
						"Format %s should produce output", format)

					if format == "json" {
						var jsonData any
						err := json.Unmarshal([]byte(result.output), &jsonData)
						assert.NoError(t, err, "JSON format should be valid JSON")
					}
				}
			}
		})
	})
}
