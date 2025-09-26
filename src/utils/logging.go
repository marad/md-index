package utils

import (
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// SetupLogger configures the global logger based on configuration
func SetupLogger() *slog.Logger {
	level := parseLogLevel(viper.GetString("log.level"))
	format := viper.GetString("log.format")

	var handler slog.Handler

	opts := &slog.HandlerOptions{
		Level: level,
	}

	switch strings.ToLower(format) {
	case "json":
		handler = slog.NewJSONHandler(os.Stderr, opts)
	case "text", "":
		handler = slog.NewTextHandler(os.Stderr, opts)
	default:
		// Default to text format
		handler = slog.NewTextHandler(os.Stderr, opts)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)
	return logger
}

// parseLogLevel converts string log level to slog.Level
func parseLogLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "info", "":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// GetLogger returns a configured logger instance
func GetLogger() *slog.Logger {
	return slog.Default()
}
