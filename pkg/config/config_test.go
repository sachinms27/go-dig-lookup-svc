package config

import (
	"bytes"
	"io"
	"io/ioutil"
	"os"
	"strings"
	"testing"
)

func TestDetect(t *testing.T) {
	cfg := Detect()
	if cfg == nil {
		t.Error("Detect returned nil")
	}
}

func TestDebug(t *testing.T) {
	os.Setenv("CONFIG_DEBUG", "1")
	os.Setenv("SYS_SECRET_PATH", ".")
	defer os.Unsetenv("SYS_SECRET_PATH")
	defer os.Unsetenv("CONFIG_DEBUG")

	// Ensure no panic doing config debug with Detect
	cfg := Detect()
	if cfg == nil {
		t.Error("Detect returned nil")
	}

	// Ensure no panic doing config debug with secrets
	stdOut := captureStdOut(func() {
		_, err := doFromFile(
			func() (io.ReadCloser, error) {
				return ioutil.NopCloser(bytes.NewReader([]byte(
					`{"settings":{"s1":"val"},"secrets":{"s2":"secret"}}`,
				))), nil
			},
		)

		if err != nil {
			t.Errorf("doFromFile failed: %v", err)
		}
	})

	if len(stdOut) == 0 {
		t.Errorf("No output captured")
	}

	// Ensure secrets were masked
	if strings.Contains(stdOut, "secret") {
		t.Errorf("Secret not masked: %s", stdOut)
	}
}
func TestFolderMount(t *testing.T) {
	os.Setenv("SYS_SECRET_PATH", "junk")
	defer os.Unsetenv("SYS_SECRET_PATH")

	// Ensure no panic doing config folder mount with Detect
	cfg := Detect()
	if cfg == nil {
		t.Error("Detect returned nil")
	}
}

func TestGetSettingAsInt(t *testing.T) {
	cfg := NewMemoryConfig()
	cfg.SetSetting("intsetting", "11")
	cfg.SetSetting("intsetting2", "invalid")

	if GetSettingAsInt(cfg, "intsetting", 12) != 11 {
		t.Errorf("Expected 11 from config")
	}

	if GetSettingAsInt(cfg, "nosetting", 12) != 12 {
		t.Errorf("Expected 12 for missing setting")
	}

	if GetSettingAsInt(cfg, "intsetting2", 12) != 12 {
		t.Errorf("Expected 12 for invalid setting")
	}
}

func TestGetSettingAsBool(t *testing.T) {
	cfg := NewMemoryConfig()
	cfg.SetSetting("boolsetting", "1")
	cfg.SetSetting("boolsetting2", "True")

	if !GetSettingAsBool(cfg, "boolsetting", false) {
		t.Errorf("Expected true from config")
	}

	if !GetSettingAsBool(cfg, "nosetting", true) {
		t.Errorf("Expected true for missing setting")
	}

	if !GetSettingAsBool(cfg, "boolsetting2", false) {
		t.Errorf("Expected true for setting")
	}
}

func TestGetValueAsInt(t *testing.T) {
	cfg := NewMemoryConfig()
	cfg.SetValue("intsetting", 11)
	cfg.SetValue("intsetting2", "invalid")

	if GetValueAsInt(cfg, "intsetting", 12) != 11 {
		t.Errorf("Expected 11 from config")
	}

	if GetValueAsInt(cfg, "nosetting", 12) != 12 {
		t.Errorf("Expected 12 for missing setting")
	}

	if GetValueAsInt(cfg, "intsetting2", 12) != 12 {
		t.Errorf("Expected 12 for invalid setting")
	}
}

func TestGetValueAsBool(t *testing.T) {
	cfg := NewMemoryConfig()
	cfg.SetValue("boolsetting", true)
	cfg.SetValue("boolsetting2", "True")

	if !GetValueAsBool(cfg, "boolsetting", false) {
		t.Errorf("Expected true from config")
	}

	if !GetValueAsBool(cfg, "nosetting", true) {
		t.Errorf("Expected true for missing setting")
	}

	if GetValueAsBool(cfg, "boolsetting2", false) {
		t.Errorf("Expected false for setting")
	}
}

func captureStdOut(fn func()) string {
	old := os.Stdout
	defer func() { os.Stdout = old }()

	r, w, _ := os.Pipe()
	os.Stdout = w

	fn()

	outC := make(chan string)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		outC <- buf.String()
	}()

	w.Close()
	out := <-outC
	return out
}
