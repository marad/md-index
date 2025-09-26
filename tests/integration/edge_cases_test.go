package integration

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEdgeCases(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "md-index-edge-cases")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	t.Run("MalformedYAMLFrontmatter", func(t *testing.T) {
		testCases := []struct {
			name     string
			content  string
			expected string // expected behavior or error pattern
		}{
			{
				name: "unclosed_frontmatter",
				content: `---
title: Test Document
author: John Doe
# Content without closing ---
This is the document content.`,
				expected: "should handle gracefully",
			},
			{
				name: "invalid_yaml_syntax",
				content: `---
title: Test Document
author: [invalid yaml syntax
tags: unclosed bracket
---
Document content here.`,
				expected: "should report YAML parsing error",
			},
			{
				name: "empty_frontmatter",
				content: `---
---
Just content, no metadata.`,
				expected: "should create file with no metadata",
			},
			{
				name: "no_frontmatter",
				content: `# Just a regular markdown file
With no YAML frontmatter at all.`,
				expected: "should create file with no metadata",
			},
			{
				name: "multiple_frontmatter_blocks",
				content: `---
title: First Block
---
Some content here.
---
author: Second Block
---
More content.`,
				expected: "should only process first block",
			},
			{
				name: "frontmatter_not_at_start",
				content: `Some text before frontmatter.
---
title: Test
---
More content.`,
				expected: "should ignore frontmatter not at start",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				filePath := filepath.Join(tempDir, tc.name+".md")
				err := os.WriteFile(filePath, []byte(tc.content), 0644)
				require.NoError(t, err)

				// Test indexing malformed files
				cmd := exec.Command("md-index", "index", tempDir, "--db-dir", tempDir)
				output, err := cmd.CombinedOutput()

				// Should not crash - either succeed or fail gracefully
				if err != nil {
					// If it fails, should have informative error message
					assert.Contains(t, string(output), "error",
						"Expected error message for %s", tc.name)
				} else {
					// If it succeeds, should show completion message
					outputStr := string(output)
					assert.True(t,
						strings.Contains(outputStr, "Indexing completed") ||
							strings.Contains(outputStr, "Files processed"),
						"Expected success message for %s, got: %s", tc.name, outputStr)
				}
			})
		}
	})

	t.Run("FilePermissionErrors", func(t *testing.T) {
		t.Run("unreadable_file", func(t *testing.T) {
			if os.Getuid() == 0 {
				t.Skip("Running as root - cannot test permission errors")
			}

			unreadableFile := filepath.Join(tempDir, "unreadable.md")
			content := `---
title: Unreadable File
---
This file will be made unreadable.`

			err := os.WriteFile(unreadableFile, []byte(content), 0644)
			require.NoError(t, err)

			// Make file unreadable
			err = os.Chmod(unreadableFile, 0000)
			require.NoError(t, err)
			defer os.Chmod(unreadableFile, 0644) // cleanup

			cmd := exec.Command("md-index", "index", "--db-dir", tempDir, tempDir)
			output, err := cmd.CombinedOutput()

			// Should handle permission error gracefully
			if err != nil {
				assert.Contains(t, string(output), "permission",
					"Should report permission error")
			} else {
				// If no error, should skip unreadable files
				assert.Contains(t, string(output), "skipped",
					"Should report skipped files")
			}
		})

		t.Run("unreadable_directory", func(t *testing.T) {
			if os.Getuid() == 0 {
				t.Skip("Running as root - cannot test permission errors")
			}

			unreadableDir := filepath.Join(tempDir, "unreadable_dir")
			err := os.Mkdir(unreadableDir, 0755)
			require.NoError(t, err)

			// Create a file in the directory
			testFile := filepath.Join(unreadableDir, "test.md")
			err = os.WriteFile(testFile, []byte("---\ntitle: Test\n---\nContent"), 0644)
			require.NoError(t, err)

			// Make directory unreadable
			err = os.Chmod(unreadableDir, 0000)
			require.NoError(t, err)
			defer os.Chmod(unreadableDir, 0755) // cleanup

			cmd := exec.Command("md-index", "index", tempDir, "--db-dir", tempDir)
			output, err := cmd.CombinedOutput()

			// Should handle directory permission error gracefully
			if err != nil {
				assert.Contains(t, string(output), "permission",
					"Should report permission error for directory")
			}
		})

		t.Run("database_permission_error", func(t *testing.T) {
			if os.Getuid() == 0 {
				t.Skip("Running as root - cannot test permission errors")
			}

			readOnlyDir := filepath.Join(tempDir, "readonly")
			err := os.Mkdir(readOnlyDir, 0555) // read-only directory
			require.NoError(t, err)
			defer os.Chmod(readOnlyDir, 0755) // cleanup

			// Create a markdown file
			testFile := filepath.Join(tempDir, "test.md")
			err = os.WriteFile(testFile, []byte("---\ntitle: Test\n---\nContent"), 0644)
			require.NoError(t, err)

			// Try to create database in read-only directory
			cmd := exec.Command("md-index", "index", "--db-dir", readOnlyDir, tempDir)
			output, err := cmd.CombinedOutput()

			// Should fail with permission error
			assert.Error(t, err, "Should fail to create database in read-only directory")
			assert.Contains(t, string(output), "permission",
				"Should report database permission error")
		})
	})

	t.Run("LargeFileHandling", func(t *testing.T) {
		t.Run("large_frontmatter", func(t *testing.T) {
			// Create file with very large frontmatter
			var largeFrontmatter strings.Builder
			largeFrontmatter.WriteString("---\n")
			largeFrontmatter.WriteString("title: Large Frontmatter Test\n")
			largeFrontmatter.WriteString("tags:\n")

			// Add 10,000 tags
			for i := 0; i < 10000; i++ {
				largeFrontmatter.WriteString(fmt.Sprintf("  - tag%d\n", i))
			}
			largeFrontmatter.WriteString("---\n")
			largeFrontmatter.WriteString("Document content.")

			largeFile := filepath.Join(tempDir, "large_frontmatter.md")
			err := os.WriteFile(largeFile, []byte(largeFrontmatter.String()), 0644)
			require.NoError(t, err)

			cmd := exec.Command("md-index", "index", tempDir, "--db-dir", tempDir)
			output, err := cmd.CombinedOutput()

			// Should handle large frontmatter (either succeed or fail gracefully with size limit)
			if err != nil {
				// If size limit implemented, should have informative error
				outputStr := string(output)
				assert.True(t,
					strings.Contains(outputStr, "too large") ||
						strings.Contains(outputStr, "size limit") ||
						strings.Contains(outputStr, "memory"),
					"Should report size-related error for large frontmatter")
			} else {
				// If successful, should show completion message
				outputStr := string(output)
				assert.True(t,
					strings.Contains(outputStr, "Indexing completed") ||
						strings.Contains(outputStr, "Files processed"),
					"Expected completion message, got: %s", outputStr)
			}
		})

		t.Run("large_file_content", func(t *testing.T) {
			// Create file with large content (10MB)
			var largeContent strings.Builder
			largeContent.WriteString("---\ntitle: Large Content Test\n---\n")

			// Add 10MB of content
			chunk := strings.Repeat("This is a line of content that will be repeated many times.\n", 100)
			for i := 0; i < 1000; i++ {
				largeContent.WriteString(chunk)
			}

			largeFile := filepath.Join(tempDir, "large_content.md")
			err := os.WriteFile(largeFile, []byte(largeContent.String()), 0644)
			require.NoError(t, err)

			cmd := exec.Command("md-index", "index", tempDir, "--db-dir", tempDir)
			output, err := cmd.CombinedOutput()

			// Should handle large files (content shouldn't matter, only frontmatter is indexed)
			if err != nil {
				// If there's a file size limit, should be reported
				assert.Contains(t, string(output), "size",
					"Should report file size issue")
			} else {
				// Should succeed since we only process frontmatter
				outputStr := string(output)
				assert.True(t,
					strings.Contains(outputStr, "Indexing completed") ||
						strings.Contains(outputStr, "Files processed"),
					"Expected completion message, got: %s", outputStr)
			}
		})
	})

	t.Run("ConcurrentDatabaseAccess", func(t *testing.T) {
		// Create test files
		for i := 0; i < 10; i++ {
			content := fmt.Sprintf(`---
title: Concurrent Test File %d
author: Author %d
category: test
---
Content for file %d.`, i, i, i)

			filePath := filepath.Join(tempDir, fmt.Sprintf("concurrent_%d.md", i))
			err := os.WriteFile(filePath, []byte(content), 0644)
			require.NoError(t, err)
		}

		// Test concurrent indexing
		var wg sync.WaitGroup
		results := make(chan error, 5)

		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				cmd := exec.Command("md-index", "index", tempDir, "--db-dir", tempDir)
				_, err := cmd.CombinedOutput()
				results <- err
			}(i)
		}

		wg.Wait()
		close(results)

		// Check results - at least some should succeed
		successCount := 0
		errorCount := 0
		for err := range results {
			if err == nil {
				successCount++
			} else {
				errorCount++
			}
		}

		// Should handle concurrent access gracefully
		assert.True(t, successCount > 0,
			"At least some concurrent operations should succeed")

		// If there are errors, they should be related to database locking
		if errorCount > 0 {
			t.Logf("Concurrent access had %d errors out of 5 operations", errorCount)
		}

		// Test concurrent querying
		wg = sync.WaitGroup{}
		queryResults := make(chan error, 5)

		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				cmd := exec.Command("md-index", "query", "--db-dir", tempDir, "--metadata", "category:test")
				output, err := cmd.CombinedOutput()
				if err == nil && !strings.Contains(string(output), "Concurrent Test") {
					err = fmt.Errorf("query didn't return expected results")
				}
				queryResults <- err
			}(i)
		}

		wg.Wait()
		close(queryResults)

		// Most queries should succeed (reads should be mostly concurrent)
		// SQLite may have some locking under high concurrency, but most should work
		queryErrorCount := 0
		for err := range queryResults {
			if err != nil {
				queryErrorCount++
			}
		}
		assert.LessOrEqual(t, queryErrorCount, 2, "Most concurrent queries should succeed (at most 2 failures allowed)")
		assert.GreaterOrEqual(t, 5-queryErrorCount, 3, "At least 3 out of 5 queries should succeed")
	})

	t.Run("DatabaseCorruptionRecovery", func(t *testing.T) {
		dbPath := filepath.Join(tempDir, "corruption_test.db")

		// Create some test files
		testFile := filepath.Join(tempDir, "corruption_test.md")
		content := `---
title: Corruption Test
author: Test Author
---
Test content.`
		err := os.WriteFile(testFile, []byte(content), 0644)
		require.NoError(t, err)

		// First, create a proper database
		cmd := exec.Command("md-index", "index", "--db-dir", tempDir, testFile)
		_, err = cmd.CombinedOutput()
		// May fail since md-index doesn't exist yet, but that's expected in TDD

		// Corrupt the database by writing garbage to it
		dbPath = filepath.Join(tempDir, ".md-index.db")
		err = os.WriteFile(dbPath, []byte("This is not a valid SQLite database file"), 0644)
		require.NoError(t, err)

		// Try to query the corrupted database
		cmd = exec.Command("md-index", "query", "--db-dir", tempDir, "title:Corruption")
		output, err := cmd.CombinedOutput()

		// Should handle corruption gracefully
		if err != nil {
			outputStr := string(output)
			assert.True(t,
				strings.Contains(outputStr, "corrupt") ||
					strings.Contains(outputStr, "invalid") ||
					strings.Contains(outputStr, "database") ||
					strings.Contains(outputStr, "error"),
				"Should report database corruption error")
		}

		// Try to reindex with corrupted database (should recreate or recover)
		cmd = exec.Command("md-index", "index", "--db-dir", tempDir, "--force", testFile)
		output, err = cmd.CombinedOutput()

		// Should either recreate database or report clear error
		if err != nil {
			assert.Contains(t, string(output), "database",
				"Should mention database in error message")
		}
	})

	t.Run("UnicodeAndSpecialCharacters", func(t *testing.T) {
		testCases := []struct {
			name    string
			content string
		}{
			{
				name: "unicode_filename",
				content: `---
title: Unicode Test 测试
author: José María
tags: [中文, العربية, русский]
emoji: 🚀📚✨
---
Content with unicode: 你好世界 مرحبا بالعالم Привет мир`,
			},
			{
				name: "special_characters",
				content: `---
title: "Special: Chars & Symbols"
path: "some/path with spaces/file-name_123.md"
quoted_value: "Value with \"quotes\" and 'apostrophes'"
url: "https://example.com/path?param=value&other=123"
---
Content with special characters: @#$%^&*()[]{}|;:'"<>?/`,
			},
			{
				name: "yaml_edge_cases",
				content: `---
null_value: null
empty_string: ""
boolean_true: true
boolean_false: false
number: 42
float: 3.14
scientific: 1.23e-4
multiline: |
  This is a multiline
  string value
  with multiple lines
folded: >
  This is a folded
  string that should
  be on one line
---
Edge case content.`,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				filePath := filepath.Join(tempDir, tc.name+".md")
				err := os.WriteFile(filePath, []byte(tc.content), 0644)
				require.NoError(t, err)

				// Test indexing unicode files
				cmd := exec.Command("md-index", "index", "--db-dir", tempDir, tempDir)
				output, err := cmd.CombinedOutput()

				// Should handle unicode gracefully
				if err != nil {
					// If it fails, should not be due to unicode issues
					outputStr := string(output)
					assert.False(t,
						strings.Contains(outputStr, "encoding") ||
							strings.Contains(outputStr, "unicode") ||
							strings.Contains(outputStr, "utf"),
						"Should not fail due to unicode issues: %s", outputStr)
				} else {
					outputStr := string(output)
					assert.True(t,
						strings.Contains(outputStr, "Indexing completed") ||
							strings.Contains(outputStr, "Files processed"),
						"Expected indexing completion message: %s", outputStr)
				}

				// Test querying unicode content
				if tc.name == "unicode_filename" {
					cmd = exec.Command("md-index", "query", "--db-dir", tempDir, "author:José")
					output, err = cmd.CombinedOutput()
					// Should be able to search unicode content
					if err == nil {
						assert.Contains(t, string(output), "Unicode Test")
					}
				}
			})
		}
	})

	t.Run("DatabaseLockingAndRecovery", func(t *testing.T) {
		// Create test file
		testFile := filepath.Join(tempDir, "locking_test.md")
		content := `---
title: Locking Test
---
Test content.`
		err := os.WriteFile(testFile, []byte(content), 0644)
		require.NoError(t, err)

		// Simulate database being locked by creating a long-running operation
		cmd1 := exec.Command("md-index", "index", "--db-dir", tempDir, testFile)

		// Start first command but don't wait for it
		err = cmd1.Start()
		if err == nil {
			// While first command is running, try second command
			time.Sleep(100 * time.Millisecond) // Brief delay

			cmd2 := exec.Command("md-index", "index", "--db-dir", tempDir, testFile)
			output2, err2 := cmd2.CombinedOutput()

			// Second command should either wait and succeed, or fail gracefully
			if err2 != nil {
				outputStr := string(output2)
				assert.True(t,
					strings.Contains(outputStr, "lock") ||
						strings.Contains(outputStr, "busy") ||
						strings.Contains(outputStr, "database"),
					"Should report database locking issue: %s", outputStr)
			}

			// Wait for first command to complete
			cmd1.Wait()
		}
	})

	t.Run("MemoryAndResourceLimits", func(t *testing.T) {
		// Create separate temp directory for this test to avoid database conflicts
		resourceTestDir, err := os.MkdirTemp("", "md-index-resource-test")
		require.NoError(t, err)
		defer os.RemoveAll(resourceTestDir)

		// Test with many small files
		manyFilesDir := filepath.Join(resourceTestDir, "many_files")
		err = os.Mkdir(manyFilesDir, 0755)
		require.NoError(t, err)

		// Create 1000 small files
		for i := 0; i < 1000; i++ {
			content := fmt.Sprintf(`---
title: File %d
number: %d
category: bulk_test
---
Content for file number %d.`, i, i, i)

			filePath := filepath.Join(manyFilesDir, fmt.Sprintf("file_%04d.md", i))
			err := os.WriteFile(filePath, []byte(content), 0644)
			require.NoError(t, err)
		}

		// Test indexing many files
		start := time.Now()
		cmd := exec.Command("md-index", "index", "--db-dir", resourceTestDir, manyFilesDir)
		output, err := cmd.CombinedOutput()
		duration := time.Since(start)

		// Should handle many files reasonably efficiently
		assert.NoError(t, err, "Should successfully index many files without errors: %s", string(output))
		assert.Contains(t, string(output), "Indexing completed")
		assert.Less(t, duration, 30*time.Second,
			"Should index 1000 files in reasonable time")

		// Test querying with many results
		cmd = exec.Command("md-index", "query", "--db-dir", resourceTestDir, "category:bulk_test", "--limit", "50")
		output, err = cmd.CombinedOutput()

		if err == nil {
			// Should limit results appropriately
			lines := strings.Split(strings.TrimSpace(string(output)), "\n")
			assert.LessOrEqual(t, len(lines), 52, // 50 results + header + maybe footer
				"Should respect limit parameter")
		}
	})
}
