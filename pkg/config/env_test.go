package config

import (
	"os"
	"testing"
)

func TestSetting(t *testing.T) {
	cfg := envConfig{}

	os.Setenv("A_REAL_CONFIG_SETTING", "foo")
	defer os.Unsetenv("A_REAL_CONFIG_SETTING")

	val, ok := cfg.Setting("not.a.real.config.setting", "foo")
	if ok || val != "foo" {
		t.Errorf("Default config value not loaded")
	}

	if val, ok = cfg.Setting("a.real.config.setting", "default"); !ok || val != "foo" {
		t.Errorf("actual value not loaded")
	}
}

func TestValue(t *testing.T) {
	cfg := envConfig{}

	os.Setenv("A_REAL_CONFIG_SETTING", "foo")
	defer os.Unsetenv("A_REAL_CONFIG_SETTING")

	val, ok := cfg.Value("not.a.real.config.setting", "foo")
	if ok || val.(string) != "foo" {
		t.Errorf("Default config value not loaded")
	}

	if val, ok = cfg.Value("a.real.config.setting", "default"); !ok || val.(string) != "foo" {
		t.Errorf("actual value not loaded")
	}
}

func TestSecret(t *testing.T) {
	cfg := envConfig{}

	os.Setenv("A_REAL_SECRET", "foo")
	defer os.Unsetenv("A_REAL_SECRET")

	val, ok := cfg.Secret("not.a.real.secret")
	if ok || val != "" {
		t.Errorf("Default secret value not loaded")
	}

	if val, ok = cfg.Secret("a.real.secret"); !ok || val != "foo" {
		t.Errorf("actual value not loaded")
	}
}
