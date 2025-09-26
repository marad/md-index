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
	"md-index/src/utils"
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
		appErr := utils.FileSystemError(directory, "resolve path", err)
		utils.HandleError(appErr, logger)
		return appErr
	}

	// Check if directory exists
	if stat, err := os.Stat(absDir); err != nil {
		if os.IsNotExist(err) {
			appErr := utils.FileSystemError(absDir, "access directory", err).
				WithRecovery("Verify the directory path exists")
			utils.HandleError(appErr, logger)
			return appErr
		}
		appErr := utils.FileSystemError(absDir, "stat directory", err)
		utils.HandleError(appErr, logger)
		return appErr
	} else if !stat.IsDir() {
		appErr := utils.ValidationError("directory", absDir, "path is not a directory").
			WithRecovery("Provide a valid directory path")
		utils.HandleError(appErr, logger)
		return appErr
	}

	logger.Info("Starting indexing operation",
		"directory", absDir,
		"recursive", indexRecursive,
		"pattern", indexPattern,
		"workers", indexWorkers,
		"force", indexForce,
	)

	// Initialize database with error recovery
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
		appErr := utils.DatabaseError("connect", err).
			WithRecovery("Check database file permissions and disk space")
		utils.HandleError(appErr, logger)

		// Attempt recovery
		if recoveryErr := utils.AttemptRecovery(appErr, logger); recoveryErr == nil {
			// Retry connection after recovery
			conn, err = database.Connect(dbPath)
			if err != nil {
				utils.HandleError(utils.DatabaseError("connect after recovery", err), logger)
				return err
			}
		} else {
			return appErr
		}
	}
	defer func() {
		if closeErr := conn.Close(); closeErr != nil {
			utils.HandleError(utils.DatabaseError("close connection", closeErr), logger)
		}
	}()

	// Initialize database schema
	if err := database.InitializeSchema(conn.DB); err != nil {
		appErr := utils.DatabaseError("initialize schema", err).
			WithRecovery("Try deleting the database file and re-running the command")
		utils.HandleError(appErr, logger)
		return appErr
	}

	// Create indexing service with config
	config := services.DefaultIndexerConfig()
	config.WorkerCount = indexWorkers
	config.MaxFileSize = 10 * 1024 * 1024 // 10MB
	config.ForceRebuild = indexForce

	indexer := services.NewIndexer(conn.DB, config, logger)

	// Start indexing with recovery handling
	startTime := time.Now()
	stats, err := indexer.IndexDirectory(absDir)
	if err != nil {
		appErr := utils.ClassifyError(err, fmt.Sprintf("indexing directory %s", absDir))
		utils.HandleError(appErr, logger)

		// For indexing errors, we can show partial results if available
		if stats != nil {
			logger.Info("Showing partial indexing results due to error")
			showIndexingResults(stats, time.Since(startTime))
		}

		return appErr
	}

	duration := time.Since(startTime)
	showIndexingResults(stats, duration)

	// Show database statistics
	if viper.GetBool("verbose") {
		err = showDatabaseStats(conn.DB)
		if err != nil {
			utils.HandleError(utils.DatabaseError("show stats", err), logger)
		}
	}

	return nil
}

// showIndexingResults displays the results of indexing operation
func showIndexingResults(stats *services.IndexResult, duration time.Duration) {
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
