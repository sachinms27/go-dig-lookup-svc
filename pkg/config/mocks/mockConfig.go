package mocks

import "github.com/stretchr/testify/mock"

// MockConfig is a mock for config.Configuration
type MockConfig struct {
	mock.Mock
}

// Setting gets a setting from the configuration
func (mc *MockConfig) Setting(name string, defaultValue string) (string, bool) {
	ret := mc.Called(name, defaultValue)
	return ret.String(0), ret.Bool(1)
}

// Value gets a setting from the configuration
func (mc *MockConfig) Value(name string, defaultValue interface{}) (interface{}, bool) {
	ret := mc.Called(name, defaultValue)
	return ret.Get(0), ret.Bool(1)
}

// Secret gets a secret from the configuration
func (mc *MockConfig) Secret(name string) (string, bool) {
	ret := mc.Called(name)
	return ret.String(0), ret.Bool(1)
}
