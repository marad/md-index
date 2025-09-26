package cli

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"md-index/src/database"
	"md-index/src/utils"
)

var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "Show database information and statistics",
	Long:  `Display information about the indexed files database including file counts, metadata statistics, and index health.`,
	RunE:  runInfoCommand,
}

var (
	infoFormat   string
	infoDetailed bool
)

func init() {
	// Add flags
	infoCmd.Flags().StringVarP(&infoFormat, "format", "f", "table", "Output format (table, json)")
	infoCmd.Flags().BoolVarP(&infoDetailed, "detailed", "d", false, "Show detailed statistics")

	// Bind flags to viper
	viper.BindPFlag("info.format", infoCmd.Flags().Lookup("format"))
	viper.BindPFlag("info.detailed", infoCmd.Flags().Lookup("detailed"))
}

type DatabaseInfo struct {
	DatabasePath    string           `json:"database_path"`
	DatabaseSize    int64            `json:"database_size_bytes"`
	DatabaseSizeStr string           `json:"database_size_human"`
	TotalFiles      int64            `json:"total_files"`
	FilesWithMeta   int64            `json:"files_with_metadata"`
	TotalMetadata   int64            `json:"total_metadata_entries"`
	UniqueKeys      int64            `json:"unique_metadata_keys"`
	AvgMetaPerFile  float64          `json:"avg_metadata_per_file"`
	LastIndexed     *time.Time       `json:"last_indexed,omitempty"`
	OldestFile      *time.Time       `json:"oldest_file,omitempty"`
	NewestFile      *time.Time       `json:"newest_file,omitempty"`
	TopKeys         []KeyStatistic   `json:"top_metadata_keys,omitempty"`
	TopDirectories  []DirectoryStats `json:"top_directories,omitempty"`
	FileSizeStats   *FileSizeStats   `json:"file_size_stats,omitempty"`
}

type KeyStatistic struct {
	Key   string `json:"key"`
	Count int64  `json:"count"`
}

type DirectoryStats struct {
	Directory string `json:"directory"`
	FileCount int64  `json:"file_count"`
}

type FileSizeStats struct {
	TotalSize int64    `json:"total_size_bytes"`
	MinSize   *int64   `json:"min_size_bytes,omitempty"`
	MaxSize   *int64   `json:"max_size_bytes,omitempty"`
	AvgSize   *float64 `json:"avg_size_bytes,omitempty"`
}

func runInfoCommand(cmd *cobra.Command, args []string) error {
	logger := slog.Default()

	// Validate output format
	if !isValidInfoFormat(infoFormat) {
		appErr := utils.ValidationError("format", infoFormat, "unsupported output format").
			WithRecovery("Use one of: table, json")
		utils.HandleError(appErr, logger)
		return appErr
	}

	// Initialize database connection
	dbPath := viper.GetString("database.path")
	if dbPath == "" {
		// Default to .md-index.db in home directory
		homeDir, err := os.UserHomeDir()
		if err != nil {
			homeDir = "."
		}
		dbPath = filepath.Join(homeDir, ".md-index.db")
	}

	// Check if database exists
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		appErr := utils.FileSystemError(dbPath, "access database", err).
			WithRecovery("Run 'md-index index' first to create and populate the database")
		utils.HandleError(appErr, logger)
		return appErr
	}

	conn, err := database.Connect(dbPath)
	if err != nil {
		appErr := utils.DatabaseError("connect", err).
			WithRecovery("Check database file permissions and ensure it's not corrupted")
		utils.HandleError(appErr, logger)

		// Attempt recovery
		if recoveryErr := utils.AttemptRecovery(appErr, logger); recoveryErr == nil {
			// Retry connection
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

	// Check database health
	if err := conn.IsHealthy(); err != nil {
		appErr := utils.DatabaseError("health check", err).
			WithRecovery("Try running 'md-index index --force' to rebuild the database")
		utils.HandleError(appErr, logger)
		return appErr
	}

	// Gather database information with error handling
	info, err := gatherDatabaseInfo(conn, dbPath, logger)
	if err != nil {
		appErr := utils.DatabaseError("gather database info", err)
		utils.HandleError(appErr, logger)
		return appErr
	}

	// Output results based on format
	if err := outputDatabaseInfo(info, infoFormat); err != nil {
		appErr := utils.ClassifyError(err, fmt.Sprintf("outputting info in %s format", infoFormat))
		utils.HandleError(appErr, logger)
		return appErr
	}

	return nil
}

// isValidInfoFormat checks if the info output format is supported
func isValidInfoFormat(format string) bool {
	validFormats := []string{"table", "json"}
	for _, valid := range validFormats {
		if format == valid {
			return true
		}
	}
	return false
}

// outputDatabaseInfo outputs database info in the specified format
func outputDatabaseInfo(info *DatabaseInfo, format string) error {
	switch format {
	case "json":
		return outputInfoJSON(info)
	case "table":
		fallthrough
	default:
		return outputInfoTable(info)
	}
}

func gatherDatabaseInfo(conn *database.Connection, dbPath string, logger *slog.Logger) (*DatabaseInfo, error) {
	info := &DatabaseInfo{
		DatabasePath: dbPath,
	}

	// Get database file size
	if stat, err := os.Stat(dbPath); err == nil {
		info.DatabaseSize = stat.Size()
		info.DatabaseSizeStr = formatFileSize(stat.Size())
	}

	// Basic counts
	queries := []struct {
		query  string
		target *int64
	}{
		{"SELECT COUNT(*) FROM files", &info.TotalFiles},
		{"SELECT COUNT(DISTINCT file_id) FROM metadata", &info.FilesWithMeta},
		{"SELECT COUNT(*) FROM metadata", &info.TotalMetadata},
		{"SELECT COUNT(DISTINCT key) FROM metadata", &info.UniqueKeys},
	}

	for _, q := range queries {
		if err := conn.DB.QueryRow(q.query).Scan(q.target); err != nil {
			logger.Warn("Failed to execute query", "query", q.query, "error", err)
		}
	}

	// Calculate average metadata per file
	if info.TotalFiles > 0 {
		info.AvgMetaPerFile = float64(info.TotalMetadata) / float64(info.TotalFiles)
	}

	// Get date statistics
	var lastIndexedUnix, oldestFileUnix, newestFileUnix sql.NullInt64
	conn.DB.QueryRow("SELECT MAX(indexed_at) FROM files").Scan(&lastIndexedUnix)
	conn.DB.QueryRow("SELECT MIN(last_modified) FROM files").Scan(&oldestFileUnix)
	conn.DB.QueryRow("SELECT MAX(last_modified) FROM files").Scan(&newestFileUnix)

	if lastIndexedUnix.Valid {
		t := time.Unix(lastIndexedUnix.Int64, 0)
		info.LastIndexed = &t
	}
	if oldestFileUnix.Valid {
		t := time.Unix(oldestFileUnix.Int64, 0)
		info.OldestFile = &t
	}
	if newestFileUnix.Valid {
		t := time.Unix(newestFileUnix.Int64, 0)
		info.NewestFile = &t
	}

	if infoDetailed {
		// Get top metadata keys
		if err := getTopMetadataKeys(conn, &info.TopKeys); err != nil {
			logger.Warn("Failed to get top metadata keys", "error", err)
		}

		// Get top directories
		if err := getTopDirectories(conn, &info.TopDirectories); err != nil {
			logger.Warn("Failed to get top directories", "error", err)
		}

		// Get file size statistics
		if err := getFileSizeStats(conn, &info.FileSizeStats); err != nil {
			logger.Warn("Failed to get file size stats", "error", err)
		}
	}

	return info, nil
}

func getTopMetadataKeys(conn *database.Connection, topKeys *[]KeyStatistic) error {
	rows, err := conn.DB.Query(`
		SELECT key, COUNT(*) as count 
		FROM metadata 
		GROUP BY key 
		ORDER BY count DESC 
		LIMIT 10
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var key string
		var count int64
		if err := rows.Scan(&key, &count); err != nil {
			return err
		}
		*topKeys = append(*topKeys, KeyStatistic{Key: key, Count: count})
	}
	return rows.Err()
}

func getTopDirectories(conn *database.Connection, topDirs *[]DirectoryStats) error {
	rows, err := conn.DB.Query(`
		SELECT 
			CASE 
				WHEN instr(path, '/') > 0 THEN 
					substr(path, 1, instr(path, '/') - 1)
				ELSE 
					'.'
			END as directory,
			COUNT(*) as count
		FROM files 
		GROUP BY directory 
		ORDER BY count DESC 
		LIMIT 10
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var directory string
		var count int64
		if err := rows.Scan(&directory, &count); err != nil {
			return err
		}
		*topDirs = append(*topDirs, DirectoryStats{Directory: directory, FileCount: count})
	}
	return rows.Err()
}

func getFileSizeStats(conn *database.Connection, stats **FileSizeStats) error {
	*stats = &FileSizeStats{}

	row := conn.DB.QueryRow(`
		SELECT 
			COALESCE(SUM(file_size), 0),
			MIN(file_size),
			MAX(file_size),
			AVG(file_size)
		FROM files 
		WHERE file_size IS NOT NULL
	`)

	var totalSize int64
	var minSize, maxSize sql.NullInt64
	var avgSize sql.NullFloat64

	if err := row.Scan(&totalSize, &minSize, &maxSize, &avgSize); err != nil {
		return err
	}

	(*stats).TotalSize = totalSize
	if minSize.Valid {
		(*stats).MinSize = &minSize.Int64
	}
	if maxSize.Valid {
		(*stats).MaxSize = &maxSize.Int64
	}
	if avgSize.Valid {
		(*stats).AvgSize = &avgSize.Float64
	}

	return nil
}

func outputInfoJSON(info *DatabaseInfo) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(info)
}

func outputInfoTable(info *DatabaseInfo) error {
	fmt.Printf("Database Information\n")
	fmt.Printf("===================\n\n")

	fmt.Printf("Database Path: %s\n", info.DatabasePath)
	fmt.Printf("Database Size: %s (%d bytes)\n", info.DatabaseSizeStr, info.DatabaseSize)
	fmt.Println()

	fmt.Printf("File Statistics\n")
	fmt.Printf("---------------\n")
	fmt.Printf("Total Files: %d\n", info.TotalFiles)
	fmt.Printf("Files with Metadata: %d\n", info.FilesWithMeta)
	if info.TotalFiles > 0 {
		percentage := float64(info.FilesWithMeta) * 100.0 / float64(info.TotalFiles)
		fmt.Printf("Coverage: %.1f%%\n", percentage)
	}
	fmt.Println()

	fmt.Printf("Metadata Statistics\n")
	fmt.Printf("------------------\n")
	fmt.Printf("Total Metadata Entries: %d\n", info.TotalMetadata)
	fmt.Printf("Unique Metadata Keys: %d\n", info.UniqueKeys)
	fmt.Printf("Average Metadata per File: %.1f\n", info.AvgMetaPerFile)
	fmt.Println()

	if info.LastIndexed != nil {
		fmt.Printf("Index Information\n")
		fmt.Printf("----------------\n")
		fmt.Printf("Last Indexed: %s\n", info.LastIndexed.Format(time.RFC3339))

		if info.OldestFile != nil {
			fmt.Printf("Oldest File: %s\n", info.OldestFile.Format(time.RFC3339))
		}
		if info.NewestFile != nil {
			fmt.Printf("Newest File: %s\n", info.NewestFile.Format(time.RFC3339))
		}
		fmt.Println()
	}

	if infoDetailed && len(info.TopKeys) > 0 {
		fmt.Printf("Top Metadata Keys\n")
		fmt.Printf("----------------\n")
		for i, key := range info.TopKeys {
			if i >= 10 {
				break
			}
			fmt.Printf("%2d. %-20s (%d files)\n", i+1, key.Key, key.Count)
		}
		fmt.Println()
	}

	if infoDetailed && len(info.TopDirectories) > 0 {
		fmt.Printf("Top Directories\n")
		fmt.Printf("---------------\n")
		for i, dir := range info.TopDirectories {
			if i >= 10 {
				break
			}
			displayDir := dir.Directory
			if displayDir == "" || displayDir == "." {
				displayDir = "<root>"
			}
			fmt.Printf("%2d. %-30s (%d files)\n", i+1, displayDir, dir.FileCount)
		}
		fmt.Println()
	}

	if infoDetailed && info.FileSizeStats != nil {
		fmt.Printf("File Size Statistics\n")
		fmt.Printf("-------------------\n")
		fmt.Printf("Total Size: %s\n", formatFileSize(info.FileSizeStats.TotalSize))
		if info.FileSizeStats.MinSize != nil {
			fmt.Printf("Smallest File: %s\n", formatFileSize(*info.FileSizeStats.MinSize))
		}
		if info.FileSizeStats.MaxSize != nil {
			fmt.Printf("Largest File: %s\n", formatFileSize(*info.FileSizeStats.MaxSize))
		}
		if info.FileSizeStats.AvgSize != nil {
			fmt.Printf("Average Size: %s\n", formatFileSize(int64(*info.FileSizeStats.AvgSize)))
		}
		fmt.Println()
	}

	if info.TotalFiles == 0 {
		fmt.Printf("No files have been indexed yet.\n")
		fmt.Printf("Run 'md-index index <directory>' to start indexing.\n")
	} else if info.FilesWithMeta == 0 {
		fmt.Printf("No metadata found in indexed files.\n")
		fmt.Printf("Make sure your markdown files have YAML frontmatter.\n")
	}

	return nil
}

// AddInfoCommand adds the info command to the root command
func AddInfoCommand(rootCmd *cobra.Command) {
	rootCmd.AddCommand(infoCmd)
}
