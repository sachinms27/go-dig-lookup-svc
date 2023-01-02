package log

import "context"

type nopLogger struct{}

// NopLogger is a default logger that discards all logs
var NopLogger = &nopLogger{}

func (l *nopLogger) Debug(msg string, fields ...Field) {
	// NOP
}

func (l *nopLogger) Info(msg string, fields ...Field) {
	// NOP
}

func (l *nopLogger) Warn(msg string, fields ...Field) {
	// NOP
}

func (l *nopLogger) Error(msg string, fields ...Field) {
	// NOP
}

func (l *nopLogger) Fatal(msg string, fields ...Field) {
	// NOP
}

func (l *nopLogger) Sync() error {
	return nil
}

func (l *nopLogger) With(...Field) Logger {
	return l
}

func (l *nopLogger) NewContext(ctx context.Context) context.Context {
	return ctx
}
