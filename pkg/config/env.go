package config

import (
	"os"
	"strings"
)

type envConfig struct{}

// Setting gets the value of a setting
func (ec *envConfig) Setting(name string, defaultValue string) (string, bool) {
	// Convert x.y.z to X_Y_Z
	envName := strings.ReplaceAll(strings.ToUpper(name), ".", "_")

	val := os.Getenv(envName)
	if val == "" {
		return defaultValue, false
	}

	return val, true
}

// Value gets the value of a setting
func (ec *envConfig) Value(name string, defaultValue interface{}) (interface{}, bool) {
	// Convert x.y.z to X_Y_Z
	envName := strings.ReplaceAll(strings.ToUpper(name), ".", "_")

	val := os.Getenv(envName)
	if val == "" {
		return defaultValue, false
	}

	return val, true
}

// Secret gets the value of a secret
func (ec *envConfig) Secret(name string) (string, bool) {
	return ec.Setting(name, "")
}
