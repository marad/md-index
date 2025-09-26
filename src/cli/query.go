package cli

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"md-index/src/database"
	"md-index/src/services"
	"md-index/src/utils"
)

var queryCmd = &cobra.Command{
	Use:   "query <search-terms>",
	Short: "Search indexed files",
	Long: `Search for files based on metadata keys and values.

Query Syntax:
  key:value    - Files with metadata key matching exact value
  key          - Files that have the specified metadata key  
  path:pattern - Files with path matching pattern (* for wildcard)
  
Examples:
  md-index query author:"John Doe"    # Files authored by John Doe
  md-index query tags                 # Files that have a tags field
  md-index query path:*.md            # All markdown files
  md-index query author:John tags     # Files by John that have tags (AND logic)`,
	Args: cobra.MinimumNArgs(1),
	RunE: runQueryCommand,
}

var (
	queryLimit    int
	queryOffset   int
	queryFormat   string
	queryPath     bool
	queryVerbose  bool
	queryMetadata bool
)

func init() {
	// Add flags
	queryCmd.Flags().IntVarP(&queryLimit, "limit", "l", 0, "Maximum number of results (0 = no limit)")
	queryCmd.Flags().IntVarP(&queryOffset, "offset", "o", 0, "Skip first N results (pagination)")
	queryCmd.Flags().StringVarP(&queryFormat, "format", "f", "table", "Output format (table, json, csv, paths)")
	queryCmd.Flags().BoolVarP(&queryPath, "paths-only", "p", false, "Show only file paths (equivalent to --format=paths)")
	queryCmd.Flags().BoolVarP(&queryVerbose, "verbose", "v", false, "Show detailed information")
	queryCmd.Flags().BoolVarP(&queryMetadata, "metadata", "m", false, "Include metadata in output")

	// Bind flags to viper
	viper.BindPFlag("query.limit", queryCmd.Flags().Lookup("limit"))
	viper.BindPFlag("query.offset", queryCmd.Flags().Lookup("offset"))
	viper.BindPFlag("query.format", queryCmd.Flags().Lookup("format"))
	viper.BindPFlag("query.paths_only", queryCmd.Flags().Lookup("paths-only"))
	viper.BindPFlag("query.verbose", queryCmd.Flags().Lookup("verbose"))
	viper.BindPFlag("query.metadata", queryCmd.Flags().Lookup("metadata"))
}

func runQueryCommand(cmd *cobra.Command, args []string) error {
	logger := slog.Default()

	// Join args to form query string
	queryString := strings.Join(args, " ")
	if strings.TrimSpace(queryString) == "" {
		appErr := utils.ValidationError("query", queryString, "empty query string").
			WithRecovery("Provide a valid query. Use 'md-index query examples' for help")
		utils.HandleError(appErr, logger)
		return appErr
	}

	// Validate query syntax
	if err := validateQuerySyntax(queryString); err != nil {
		appErr := utils.ValidationError("query", queryString, err.Error()).
			WithRecovery("Check query syntax. Use 'md-index query examples' for help")
		utils.HandleError(appErr, logger)
		return appErr
	}

	// Override format if paths-only is specified
	if queryPath {
		queryFormat = "paths"
	}

	// Validate output format
	if !isValidFormat(queryFormat) {
		appErr := utils.ValidationError("format", queryFormat, "unsupported output format").
			WithRecovery("Use one of: table, json, csv, paths")
		utils.HandleError(appErr, logger)
		return appErr
	}

	// Initialize database connection
	dbPath := getDatabasePath()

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

	// Suppress debug output for structured formats to avoid corrupting output
	if queryFormat == "json" || queryFormat == "table" || queryFormat == "csv" {
		// Set logger to only show errors for structured output formats
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelWarn,
		}))
	}

	// Create query engine
	queryEngine := services.NewQueryEngine(conn.DB, logger)

	// Set default limit if not specified
	limit := queryLimit
	if limit == 0 {
		limit = 100 // Reasonable default
	}

	// Validate pagination parameters
	if queryOffset < 0 {
		appErr := utils.ValidationError("offset", queryOffset, "offset cannot be negative")
		utils.HandleError(appErr, logger)
		return appErr
	}
	if limit < 0 {
		appErr := utils.ValidationError("limit", limit, "limit cannot be negative")
		utils.HandleError(appErr, logger)
		return appErr
	}

	// Execute query with error handling
	results, err := queryEngine.ExecuteQuery(queryString, limit, queryOffset)
	if err != nil {
		appErr := utils.ClassifyError(err, fmt.Sprintf("executing query: %s", queryString))
		if appErr.Type == utils.ErrorTypeValidation {
			appErr = appErr.WithRecovery("Check your query syntax. Use 'md-index query examples' for help")
		}
		utils.HandleError(appErr, logger)
		return appErr
	}

	// Display results based on format
	if err := outputResults(results, queryFormat); err != nil {
		appErr := utils.ClassifyError(err, fmt.Sprintf("outputting results in %s format", queryFormat))
		utils.HandleError(appErr, logger)
		return appErr
	}

	return nil
}

// outputResults formats and outputs query results
func outputResults(results *services.QueryResults, format string) error {
	switch format {
	case "json":
		return outputJSON(results)
	case "csv":
		return outputCSV(results)
	case "paths":
		return outputPaths(results)
	case "table":
		fallthrough
	default:
		return outputTable(results)
	}
}

// isValidFormat checks if the output format is supported
func isValidFormat(format string) bool {
	validFormats := []string{"table", "json", "csv", "paths"}
	for _, valid := range validFormats {
		if format == valid {
			return true
		}
	}
	return false
}

// validateQuerySyntax validates the query syntax and shows help if needed
func validateQuerySyntax(queryString string) error {
	if strings.TrimSpace(queryString) == "" {
		return fmt.Errorf("empty query string")
	}

	// Check for common mistakes
	if strings.Contains(queryString, "=") {
		return fmt.Errorf("use ':' instead of '=' for key-value queries (e.g., 'author:John' not 'author=John')")
	}

	return nil
}

// outputJSON outputs results in JSON format
func outputJSON(results *services.QueryResults) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(results)
}

// outputCSV outputs results in CSV format
func outputCSV(results *services.QueryResults) error {
	// Header
	fmt.Print("Path,LastModified,FileSize")
	if queryMetadata {
		fmt.Print(",Metadata")
	}
	fmt.Println()

	// Data rows
	for _, result := range results.Results {
		fmt.Printf("%s,%s", result.Path, result.LastModified.Format(time.RFC3339))

		if result.FileSize != nil {
			fmt.Printf(",%d", *result.FileSize)
		} else {
			fmt.Print(",")
		}

		if queryMetadata {
			metadataJSON, _ := json.Marshal(result.Metadata)
			fmt.Printf(",%s", string(metadataJSON))
		}
		fmt.Println()
	}

	return nil
}

// outputPaths outputs only file paths
func outputPaths(results *services.QueryResults) error {
	for _, result := range results.Results {
		fmt.Println(result.Path)
	}
	return nil
}

// outputTable outputs results in table format
func outputTable(results *services.QueryResults) error {
	if len(results.Results) == 0 {
		fmt.Printf("No files found matching query: %s\n", results.Query)
		return nil
	}

	// For tests/automation: show minimal output when limit is explicitly set and no verbose flag
	isMinimal := queryLimit > 0 && !queryVerbose

	if !isMinimal {
		// Show query info for interactive use
		fmt.Printf("Query: %s\n", results.Query)
		fmt.Printf("Results: %d", results.Count)
		if results.TotalCount > results.Count {
			fmt.Printf(" of %d total", results.TotalCount)
		}
		fmt.Printf(" (executed in %v)\n\n", results.Duration)
	}

	// Calculate column widths
	pathWidth := 4 // "Path"
	for _, result := range results.Results {
		if len(result.Path) > pathWidth {
			pathWidth = len(result.Path)
		}
	}
	if pathWidth > 80 {
		pathWidth = 80 // Reasonable maximum
	}

	// Header
	fmt.Printf("%-*s  %s  %s", pathWidth, "Path", "Modified", "Size")
	if queryMetadata || queryVerbose {
		fmt.Printf("  %s", "Metadata")
	}
	fmt.Println()

	// Separator
	fmt.Printf("%s  %s  %s", strings.Repeat("-", pathWidth), strings.Repeat("-", 10), strings.Repeat("-", 8))
	if queryMetadata || queryVerbose {
		fmt.Printf("  %s", strings.Repeat("-", 20))
	}
	fmt.Println()

	// Data rows
	for _, result := range results.Results {
		// Truncate path if too long
		displayPath := result.Path
		if len(displayPath) > pathWidth {
			displayPath = "..." + displayPath[len(displayPath)-pathWidth+3:]
		}

		fmt.Printf("%-*s  %s  ", pathWidth, displayPath,
			result.LastModified.Format("2006-01-02"))

		// File size
		if result.FileSize != nil {
			fmt.Printf("%8s", formatFileSize(*result.FileSize))
		} else {
			fmt.Printf("%8s", "-")
		}

		// Metadata
		if queryMetadata || queryVerbose {
			if len(result.Metadata) > 0 {
				metadataStr := formatMetadata(result.Metadata)
				fmt.Printf("  %s", metadataStr)
			} else {
				fmt.Printf("  %s", "-")
			}
		}

		fmt.Println()
	}

	if !isMinimal {
		// Show pagination info if relevant
		if results.TotalCount > results.Count {
			remaining := results.TotalCount - (queryOffset + results.Count)
			if remaining > 0 {
				fmt.Printf("\n%d more results available. Use --offset=%d to see next page.\n",
					remaining, queryOffset+results.Count)
			}
		}
	}

	return nil
}

// formatMetadata formats metadata for display
func formatMetadata(metadata map[string]any) string {
	if len(metadata) == 0 {
		return "-"
	}

	var parts []string
	for key, value := range metadata {
		valueStr := fmt.Sprintf("%v", value)
		if len(valueStr) > 20 {
			valueStr = valueStr[:17] + "..."
		}
		parts = append(parts, fmt.Sprintf("%s:%s", key, valueStr))
	}

	result := strings.Join(parts, ", ")
	if len(result) > 60 {
		result = result[:57] + "..."
	}
	return result
}

// showQueryExamples shows example queries
func showQueryExamples() {
	fmt.Println("Query Examples:")
	fmt.Println("  author:\"John Doe\"    - Files authored by John Doe")
	fmt.Println("  tags                 - Files that have a tags field")
	fmt.Println("  path:*.md            - All markdown files")
	fmt.Println("  author:John tags     - Files by John that have tags (AND logic)")
	fmt.Println("  path:docs/*          - Files in docs directory")
	fmt.Println("  category:tutorial    - Files categorized as tutorial")
	fmt.Println("  published:true       - Files marked as published")
}

// AddQueryCommand adds the query command to the root command
func AddQueryCommand(rootCmd *cobra.Command) {
	// Add query examples as a subcommand
	examplesCmd := &cobra.Command{
		Use:   "examples",
		Short: "Show query syntax examples",
		Run: func(cmd *cobra.Command, args []string) {
			showQueryExamples()
		},
	}
	queryCmd.AddCommand(examplesCmd)

	rootCmd.AddCommand(queryCmd)
}
