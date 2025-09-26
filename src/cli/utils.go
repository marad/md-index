package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// formatFileSize formats file size in human readable format
func formatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%dB", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// getDatabasePath resolves the database path considering --db-dir flag and config
func getDatabasePath() string {
	// First check if --db-dir flag was provided
	dbDir := viper.GetString("database.dir")
	if dbDir != "" {
		return filepath.Join(dbDir, ".md-index.db")
	}

	// Then check if database.path is configured
	dbPath := viper.GetString("database.path")
	if dbPath != "" {
		return dbPath
	}

	// Default to .md-index.db in home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	return filepath.Join(homeDir, ".md-index.db")
}
