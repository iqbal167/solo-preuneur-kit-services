package logger

import (
	"log/slog"
	"os"
)

type Format string

const (
	FormatJSON Format = "json"
	FormatText Format = "text"
)

type Config struct {
	Level  slog.Level
	Format Format
}

func DefaultConfig() *Config {
	return &Config{
		Level:  slog.LevelInfo,
		Format: FormatJSON,
	}
}

func New(config *Config) *slog.Logger {
	if config == nil {
		config = DefaultConfig()
	}

	opts := &slog.HandlerOptions{
		Level: config.Level,
	}

	var handler slog.Handler
	switch config.Format {
	case FormatText:
		handler = slog.NewTextHandler(os.Stdout, opts)
	default:
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}

// Convenience functions
func NewJSON(level slog.Level) *slog.Logger {
	return New(&Config{Level: level, Format: FormatJSON})
}

func NewText(level slog.Level) *slog.Logger {
	return New(&Config{Level: level, Format: FormatText})
}
