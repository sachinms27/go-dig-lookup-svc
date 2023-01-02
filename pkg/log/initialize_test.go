package log

import (
	"testing"

	"github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestLogLevel(t *testing.T) {
	cfg := config.NewMemoryConfig()

	cases := []struct {
		setting  string
		expected zapcore.Level
	}{
		{"", zap.DebugLevel},
		{"invalid", zap.DebugLevel},
		{"iNfO", zap.InfoLevel},
		{"error", zap.ErrorLevel},
		{"warn", zap.WarnLevel},
		{"info", zap.InfoLevel},
		{"debug", zap.DebugLevel},
	}

	if logLevel(cfg) != zapcore.DebugLevel {
		t.Error("No log level specified should = debug")
	}

	for _, c := range cases {
		cfg.SetSetting(config.SettingLogLevel, c.setting)
		level := logLevel(cfg)
		if level != c.expected {
			t.Errorf("Log level set to %s, got %v, expected %v", c.setting, level, c.expected)
		}
	}
}
