package config

import (
	"testing"

	"go-microservice-tutorial/logger-service/pkg/config/mocks"
)

func TestEmptyChain(t *testing.T) {
	cfg := chainConfig{}
	if val, ok := cfg.Setting("not.a.setting", "default"); ok || val != "default" {
		t.Error("Empty chain didn't return default setting value")
	}

	if val, ok := cfg.Secret("not.a.secret"); ok || val != "" {
		t.Error("Empty chain didn't return default secret value")
	}
}

func TestChainSettings(t *testing.T) {
	mc1 := &mocks.MockConfig{}
	mc1.On("Setting", "a.setting", "default").Return("", false)

	mc2 := &mocks.MockConfig{}
	mc2.On("Setting", "a.setting", "default").Return("value", true)

	cfg := chainConfig{mc1, mc2}
	if val, ok := cfg.Setting("a.setting", "default"); !ok || val == "default" {
		t.Error("Chain didn't find setting")
	}
}

func TestChainValues(t *testing.T) {
	mc1 := &mocks.MockConfig{}
	mc1.On("Value", "a.value", "default").Return("", false)

	mc2 := &mocks.MockConfig{}
	mc2.On("Value", "a.value", "default").Return("value", true)

	cfg := chainConfig{mc1, mc2}
	if val, ok := cfg.Value("a.value", "default"); !ok || val.(string) == "default" {
		t.Error("Chain didn't find value")
	}
}

func TestChainSecrets(t *testing.T) {
	mc1 := &mocks.MockConfig{}
	mc1.On("Secret", "a.secret").Return("", false)

	mc2 := &mocks.MockConfig{}
	mc2.On("Secret", "a.secret").Return("value", true)

	cfg := chainConfig{mc1, mc2}
	if val, ok := cfg.Secret("a.secret"); !ok || val == "" {
		t.Error("Chain didn't find secret")
	}
}
