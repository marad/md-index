package main

import (
	"md-index/src/cli"
)

// Build-time variables injected by Makefile
var (
	version   = "dev"
	commit    = "unknown"
	buildTime = "unknown"
)

func main() {
	// Set build information for CLI commands
	cli.SetBuildInfo(version, commit, buildTime)
	cli.Execute()
}
