package logger

import (
	"log/slog"
	"os"

	"github.com/MiKaMoRe/hightalent-test/internal/config"
)

var Log *slog.Logger

func MustInit(env string) {
	var handler slog.Handler

	switch env {
	case config.EnvDev:
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	case config.EnvTest:
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	case config.EnvProd:
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	default:
		panic("Logger: invalid environment")
	}

	Log = slog.New(handler)

	slog.SetDefault(Log)

	Log.Info("Logger initialized", "ENV =", env)
}

func Debug(msg string, args ...any) {
	Log.Debug(msg, args...)
}

func Info(msg string, args ...any) {
	Log.Info(msg, args...)
}

func Warn(msg string, args ...any) {
	Log.Warn(msg, args...)
}

func Error(msg string, args ...any) {
	Log.Error(msg, args...)
}
