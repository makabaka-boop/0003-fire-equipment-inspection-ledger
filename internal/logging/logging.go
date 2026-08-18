package logging

import (
	"log/slog"
	"os"
)

// New 返回结构化 JSON 日志器。
func New() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}
