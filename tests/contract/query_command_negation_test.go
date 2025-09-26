package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQueryCommandNegation(t *testing.T) {
	// Set up temporary test directory with database
	tempDir := t.TempDir()
	dbDir := t.TempDir()

	// Create test files with metadata
	testFile1 := filepath.Join(tempDir, "draft.md")
	err := os.WriteFile(testFile1, []byte(`---
title: Draft Document
tag: draft
author: John
---
# Draft Document
This is a draft document.`), 0644)
	require.NoError(t, err)

	testFile2 := filepath.Join(tempDir, "published.md")
	err = os.WriteFile(testFile2, []byte(`---
title: Published Document
tag: ready
author: John
---
# Published Document
This is a published document.`), 0644)
	require.NoError(t, err)

	// Create temp subdirectory and cache file
	tempSubdir := filepath.Join(tempDir, "temp")
	err = os.MkdirAll(tempSubdir, 0755)
	require.NoError(t, err)

	testFile3 := filepath.Join(tempSubdir, "cache.md")
	err = os.WriteFile(testFile3, []byte(`---
title: Cache File
category: temp
---
# Cache File
Temporary cache file.`), 0644)
	require.NoError(t, err)

	// Index the test files with separate database
	cmd := exec.Command("md-index", "index", tempDir, "--db-dir", dbDir)
	_, err = cmd.CombinedOutput()
	require.NoError(t, err, "Failed to index test files")

	t.Run("TestNegationTagDraft", func(t *testing.T) {
		// Test: md-index query "!tag:draft"
		// Should exclude draft.md, include published.md and temp/cache.md
		cmd := exec.Command("md-index", "query", "!tag:draft", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.NotContains(t, outputStr, "draft.md", "Should exclude draft file with !tag:draft")
		assert.Contains(t, outputStr, "published.md", "Should include published file")
		assert.Contains(t, outputStr, "cache.md", "Should include cache file")
	})

	t.Run("TestNegationPathPattern", func(t *testing.T) {
		// Test: md-index query "!path:*temp/*"
		// Should exclude temp/cache.md, include draft.md and published.md
		cmd := exec.Command("md-index", "query", "!path:*temp/*", "--db-dir", dbDir)
		output, err := cmd.CombinedOutput()

		assert.NoError(t, err, "Expected successful execution")
		assert.Equal(t, 0, cmd.ProcessState.ExitCode(), "Expected exit code 0")

		outputStr := string(output)
		assert.NotContains(t, outputStr, "cache.md", "Should exclude temp files with !path:*temp/*")
		assert.Contains(t, outputStr, "draft.md", "Should include draft file")
		assert.Contains(t, outputStr, "published.md", "Should include published file")
	})
}
