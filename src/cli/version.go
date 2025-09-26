package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Long: `Display detailed version and build information for md-index.

This includes the version, git commit hash, build time, and 
runtime information.`,
	Run: func(cmd *cobra.Command, args []string) {
		showVersion(cmd)
	},
}

// AddVersionCommand adds the version command to the root command
func AddVersionCommand(rootCmd *cobra.Command) {
	rootCmd.AddCommand(versionCmd)

	// Add flags
	versionCmd.Flags().BoolP("short", "s", false, "show only version number")
}

// showVersion displays version information
func showVersion(cmd *cobra.Command) {
	short, _ := cmd.Flags().GetBool("short")

	if short {
		fmt.Println(buildVersion)
		return
	}

	fmt.Printf("md-index %s\n", buildVersion)
	fmt.Printf("  Commit:      %s\n", buildCommit)
	fmt.Printf("  Built:       %s\n", buildTime)
	fmt.Printf("  Go version:  %s\n", runtime.Version())
	fmt.Printf("  OS/Arch:     %s/%s\n", runtime.GOOS, runtime.GOARCH)
}
