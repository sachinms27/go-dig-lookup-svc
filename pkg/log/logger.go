package log

import (
	"context"

	"go.uber.org/zap/zapcore"
)

type contextKey int

const (
	loggerKey contextKey = iota + 1
)

// Field is a structured log field
type Field = zapcore.Field

// Logger is the common interface abstracting the underlying logging implementation
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	Fatal(msg string, fields ...Field)
	Sync() error
	With(fields ...Field) Logger
	NewContext(ctx context.Context) context.Context
}

// FromContext extracts the context of the transaction.
func FromContext(ctx context.Context) Logger {
	val := ctx.Value(loggerKey)

	if val == nil {
		return &nopLogger{}
	}

	return val.(Logger)
}

// NewContext creates a new context for the logger
func NewContext(ctx context.Context, logger Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}
