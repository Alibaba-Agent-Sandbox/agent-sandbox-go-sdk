package sandbox

import (
	"context"
	"log/slog"
	"os"
)

// DefaultBuildLogger returns a callback that prints template build log records
// to standard output. A nil minimum selects slog.LevelInfo.
func DefaultBuildLogger(minLevel *slog.Level) func(slog.Record) {
	level := overrideValue(minLevel, slog.LevelInfo)
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	return func(entry slog.Record) {
		ctx := context.Background()
		if handler.Enabled(ctx, entry.Level) {
			_ = handler.Handle(ctx, entry)
		}
	}
}
