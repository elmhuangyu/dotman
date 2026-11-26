package logger

import (
	"io"
	"os"

	"github.com/mattn/go-isatty"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var (
	// Logger is the global logger instance
	Logger zerolog.Logger
)

// Init initializes the global logger with default configuration
func init() {
	// Default to info level
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	Logger = New(os.Stderr, !colorEnabled(os.Stderr))
}

// colorEnabled reports whether colored output should be used for f:
// only when f is a terminal and NO_COLOR is not set.
func colorEnabled(f *os.File) bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}

// New creates a console logger writing to out.
func New(out io.Writer, noColor bool) zerolog.Logger {
	return log.Output(zerolog.ConsoleWriter{
		Out:             out,
		NoColor:         noColor,
		FormatTimestamp: func(i interface{}) string { return "" },
	})
}

// SetDebugMode enables debug level logging
func SetDebugMode() {
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	Logger.Debug().Msg("Debug mode enabled")
}

// GetLogger returns the global logger instance
func GetLogger() zerolog.Logger {
	return Logger
}
