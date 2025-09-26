package cli

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"md-index/src/database"
	"md-index/src/services"
)

var indexCmd = &cobra.Command{
	Use:   "index [directory]",
	Short: "Index markdown files in a directory",
	Long: `Scan a directory for markdown files and index their metadata.
If no directory is specified, the current directory is used.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runIndexCommand,
}

var (
	indexRecursive bool
	indexPattern   string
	indexWorkers   int
	indexForce     bool
)

func init() {
	// Add flags
	indexCmd.Flags().BoolVarP(&indexRecursive, "recursive", "r", true, "Recursively scan subdirectories")
	indexCmd.Flags().StringVarP(&indexPattern, "pattern", "p", "*.md", "File pattern to match (glob syntax)")
	indexCmd.Flags().IntVarP(&indexWorkers, "workers", "w", 4, "Number of worker threads for concurrent processing")
	indexCmd.Flags().BoolVarP(&indexForce, "force", "f", false, "Force re-indexing of all files (ignore modification time)")

	// Bind flags to viper
	viper.BindPFlag("index.recursive", indexCmd.Flags().Lookup("recursive"))
	viper.BindPFlag("index.pattern", indexCmd.Flags().Lookup("pattern"))
	viper.BindPFlag("index.workers", indexCmd.Flags().Lookup("workers"))
	viper.BindPFlag("index.force", indexCmd.Flags().Lookup("force"))
}

func runIndexCommand(cmd *cobra.Command, args []string) error {
	logger := slog.Default()

	// Determine directory to index
	directory := "."
	if len(args) > 0 {
		directory = args[0]
	}

	// Resolve to absolute path
	absDir, err := filepath.Abs(directory)
	if err != nil {
		return fmt.Errorf("failed to resolve directory path: %w", err)
	}

	// Check if directory exists
	if stat, err := os.Stat(absDir); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("directory does not exist: %s", absDir)
		}
		return fmt.Errorf("failed to access directory: %w", err)
	} else if !stat.IsDir() {
		return fmt.Errorf("path is not a directory: %s", absDir)
	}

	logger.Info("Starting indexing operation",
		"directory", absDir,
		"recursive", indexRecursive,
		"pattern", indexPattern,
		"workers", indexWorkers,
		"force", indexForce,
	)

	// Initialize database
	dbPath := viper.GetString("database.path")
	if dbPath == "" {
		// Default to .md-index.db in home directory
		homeDir, err := os.UserHomeDir()
		if err != nil {
			homeDir = "."
		}
		dbPath = filepath.Join(homeDir, ".md-index.db")
	}

	conn, err := database.Connect(dbPath)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer conn.Close()

	// Initialize database schema
	if err := database.InitializeSchema(conn.DB); err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	// Create indexing service with config
	config := services.DefaultIndexerConfig()
	config.WorkerCount = indexWorkers
	config.MaxFileSize = 10 * 1024 * 1024 // 10MB
	config.ForceRebuild = indexForce

	indexer := services.NewIndexer(conn.DB, config, logger)

	// Start indexing
	startTime := time.Now()
	stats, err := indexer.IndexDirectory(absDir)
	if err != nil {
		return fmt.Errorf("indexing failed: %w", err)
	}

	duration := time.Since(startTime)

	// Display results
	fmt.Printf("\nIndexing completed in %v\n", duration)
	fmt.Printf("Files processed: %d\n", stats.ProcessedFiles)
	fmt.Printf("Files with frontmatter: %d\n", stats.FilesWithFrontmatter)
	fmt.Printf("Files skipped: %d\n", stats.SkippedFiles)
	fmt.Printf("Errors: %d\n", stats.ErrorCount)

	if stats.ErrorCount > 0 {
		fmt.Printf("\nSome files could not be processed. Use --verbose for details.\n")
		if viper.GetBool("verbose") {
			for _, err := range stats.Errors {
				fmt.Printf("  Error: %s\n", err)
			}
		}
	}

	// Show database statistics
	if viper.GetBool("verbose") {
		err = showDatabaseStats(conn.DB)
		if err != nil {
			logger.Warn("Failed to show database statistics", "error", err)
		}
	}

	return nil
}

// showDatabaseStats shows statistics about the database
func showDatabaseStats(db *sql.DB) error {
	var fileCount, metadataCount int64

	// Get file count
	err := db.QueryRow("SELECT COUNT(*) FROM files").Scan(&fileCount)
	if err != nil {
		return fmt.Errorf("failed to get file count: %w", err)
	}

	// Get metadata count
	err = db.QueryRow("SELECT COUNT(*) FROM metadata").Scan(&metadataCount)
	if err != nil {
		return fmt.Errorf("failed to get metadata count: %w", err)
	}

	fmt.Printf("\nDatabase Statistics:\n")
	fmt.Printf("Total files: %d\n", fileCount)
	fmt.Printf("Total metadata entries: %d\n", metadataCount)

	if fileCount > 0 {
		avgMetadata := float64(metadataCount) / float64(fileCount)
		fmt.Printf("Average metadata per file: %.1f\n", avgMetadata)
	}

	return nil
}

// AddIndexCommand adds the index command to the root command
func AddIndexCommand(rootCmd *cobra.Command) {
	rootCmd.AddCommand(indexCmd)
}
