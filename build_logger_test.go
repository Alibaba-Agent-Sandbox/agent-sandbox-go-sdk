package sandbox_test

import (
	"log/slog"
	"time"

	sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func ExampleDefaultBuildLogger() {
	at := time.Date(2026, time.December, 12, 9, 15, 7, 0, time.UTC)
	log := sandbox.DefaultBuildLogger(nil)
	log(slog.Record{Time: at, Level: slog.LevelDebug, Message: "skipped step"})
	log(slog.Record{Time: at, Level: slog.LevelInfo, Message: "ready to run"})

	log = sandbox.DefaultBuildLogger(sandbox.Ptr(slog.LevelWarn))
	log(slog.Record{Time: at, Level: slog.LevelInfo, Message: "below threshold"})
	log(slog.Record{Time: at, Level: slog.LevelError, Message: "unavailable image"})
	// Output:
	// time=2026-12-12T09:15:07.000Z level=INFO msg="ready to run"
	// time=2026-12-12T09:15:07.000Z level=ERROR msg="unavailable image"
}
