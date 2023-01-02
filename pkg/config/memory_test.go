package config

import "testing"

func TestMemory(t *testing.T) {
	c := NewMemoryConfig()
	c.SetSetting("s1", "val")
	c.SetSecret("s2", "secret")
	c.SetValue("s3", 3)

	if sv, ok := c.Setting("s1", "default"); !ok || sv != "val" {
		t.Errorf("Failed to get expected setting")
	}

	if sv, ok := c.Setting("s3", "default"); ok || sv != "default" {
		t.Errorf("Fallback to setting failed")
	}

	if sv, ok := c.Value("s3", 10); !ok || sv.(int) != 3 {
		t.Errorf("Failed to get expected value")
	}

	if _, ok := c.Secret("s1"); ok {
		t.Errorf("Setting returned as secret")
	}

	if _, ok := c.Setting("s2", "default"); ok {
		t.Errorf("Secret returned as setting")
	}

	if sv, ok := c.Secret("s2"); !ok || sv != "secret" {
		t.Errorf("Failed to get expected secret")
	}
}
