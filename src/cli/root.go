package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"md-index/src/utils"
)

var (
	cfgFile     string
	verbose     bool
	databaseDir string

	// Build information (set by main.go)
	buildVersion = "dev"
	buildCommit  = "unknown"
	buildTime    = "unknown"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "md-index",
	Short: "A CLI tool for indexing and searching markdown files",
	Long: `md-index is a command-line tool that indexes markdown files with YAML frontmatter
and provides fast search capabilities based on metadata content.

Features:
- Index markdown files recursively
- Extract and store YAML frontmatter metadata
- Query files using flexible syntax (key:value, key, path:pattern)
- Multiple output formats (table, JSON, CSV, paths)
- Database statistics and health information

Examples:
  md-index index ./docs              # Index all markdown files in docs/
  md-index query author:"John Doe"   # Find files by author
  md-index query tags                # Find files that have tags
  md-index query path:*.md           # Find all markdown files
  md-index info                      # Show database statistics`,
	Version: buildVersion,
}

// SetBuildInfo sets the build information from main.go
func SetBuildInfo(version, commit, time string) {
	buildVersion = version
	buildCommit = commit
	buildTime = time
	rootCmd.Version = version
}

// GetBuildInfo returns the current build information
func GetBuildInfo() (version, commit, time string) {
	return buildVersion, buildCommit, buildTime
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.md-index.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().StringVar(&databaseDir, "db-dir", "", "database directory (default is $HOME)")

	// Bind persistent flags to viper
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	viper.BindPFlag("database.dir", rootCmd.PersistentFlags().Lookup("db-dir"))

	// Add all subcommands
	AddIndexCommand(rootCmd)
	AddQueryCommand(rootCmd)
	AddInfoCommand(rootCmd)
	AddVersionCommand(rootCmd)
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".md-index" (without extension).
		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName(".md-index")
	}

	// Environment variables
	viper.SetEnvPrefix("MD_INDEX")
	viper.AutomaticEnv()

	// Set defaults
	setDefaults()

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil && verbose {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}

	// Setup logging after configuration is loaded
	utils.SetupLogger()
}

// setDefaults sets default configuration values
func setDefaults() {
	// Database configuration
	home, _ := os.UserHomeDir()
	if home == "" {
		home = "."
	}

	viper.SetDefault("database.path", filepath.Join(home, ".md-index.db"))
	viper.SetDefault("database.timeout", "30s")

	// Indexing configuration
	viper.SetDefault("index.recursive", true)
	viper.SetDefault("index.pattern", "*.md")
	viper.SetDefault("index.workers", 4)
	viper.SetDefault("index.force", false)
	viper.SetDefault("index.max_file_size", "10MB")
	viper.SetDefault("index.skip_hidden", true)
	viper.SetDefault("index.follow_symlinks", false)

	// Query configuration
	viper.SetDefault("query.limit", 100)
	viper.SetDefault("query.offset", 0)
	viper.SetDefault("query.format", "table")
	viper.SetDefault("query.paths_only", false)
	viper.SetDefault("query.metadata", false)

	// Output configuration
	viper.SetDefault("output.color", "auto")
	viper.SetDefault("output.pager", "auto")

	// Logging configuration
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "text")
}
