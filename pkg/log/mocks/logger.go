package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"go-microservice-tutorial/logger-service/pkg/log"
)

// MockLogger provides a mock logger implementation
type MockLogger struct {
	mock.Mock
	DebugCount int
	InfoCount  int
	WarnCount  int
	ErrorCount int
	FatalCount int
}

// Debug writes a message at debug level
func (l *MockLogger) Debug(msg string, fields ...log.Field) {
	l.DebugCount++
	l.Called(msg, fields)
}

// Info writes a message at info level
func (l *MockLogger) Info(msg string, fields ...log.Field) {
	l.InfoCount++
	l.Called(msg, fields)
}

// Warn writes a message at warn level
func (l *MockLogger) Warn(msg string, fields ...log.Field) {
	l.WarnCount++
	l.Called(msg, fields)
}

// Debug writes a message at debug level
func (l *MockLogger) Error(msg string, fields ...log.Field) {
	l.ErrorCount++
	l.Called(msg, fields)
}

// Fatal writes a message at debug level
func (l *MockLogger) Fatal(msg string, fields ...log.Field) {
	l.FatalCount++
	l.Called(msg, fields)
}

// Sync flushes the log to output
func (l *MockLogger) Sync() error {
	return l.Called().Error(0)
}

// With creates a new logger with pre-set fields
func (l *MockLogger) With(fields ...log.Field) log.Logger {
	return l.Called(fields).Get(0).(log.Logger)
}

// NewContext creates a new context
func (l *MockLogger) NewContext(ctx context.Context) context.Context {
	return l.Called(ctx).Get(0).(context.Context)
}
