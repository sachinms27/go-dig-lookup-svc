package log

import (
	"context"
	"testing"
)

func TestNoCrash(t *testing.T) {
	logger := &nopLogger{}
	logger.Debug("Msg")
	logger.Info("Msg")
	logger.Warn("Msg")
	logger.Error("Msg")

	err := logger.Sync()
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	logger.With(String("a", "b")).Info("Msg")

	ctx := logger.NewContext(context.Background())
	if ctx == nil {
		t.Errorf("Got nil context stashing log in context")
	}
}
