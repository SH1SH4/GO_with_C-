package logger

type Interface interface {
	Debug(message string, args ...any)
	Info(message string, args ...any)
	Warn(message string, args ...any)
	Error(message string, args ...any)
	// Fatal(message any, args ...any)
}

// type Logger struct {
// 	logger *slog.Logger
// }
