package config

// MemoryConfig holds configuration information in-memory
type MemoryConfig struct {
	settings map[string]interface{}
	secrets  map[string]string
}

// NewMemoryConfig creates a new MemoryConfig
func NewMemoryConfig() *MemoryConfig {
	return &MemoryConfig{
		settings: map[string]interface{}{},
		secrets:  map[string]string{},
	}
}

// SetSetting sets a setting
func (ec *MemoryConfig) SetSetting(name string, value string) {
	ec.settings[name] = value
}

// Setting gets the value of a setting
func (ec *MemoryConfig) Setting(name string, defaultValue string) (string, bool) {
	val, ok := ec.settings[name]
	if !ok {
		return defaultValue, false
	}

	sval, ok := val.(string)
	if !ok {
		return defaultValue, false
	}

	return sval, true
}

// SetSetting sets a setting
func (ec *MemoryConfig) SetValue(name string, value interface{}) {
	ec.settings[name] = value
}

// Value gets the value of a setting
func (ec *MemoryConfig) Value(name string, defaultValue interface{}) (interface{}, bool) {
	val, ok := ec.settings[name]
	if !ok {
		return defaultValue, false
	}

	return val, true
}

// SetSecret sets the value of a secret
func (ec *MemoryConfig) SetSecret(name string, value string) {
	ec.secrets[name] = value
}

// Secret gets the value of a secret
func (ec *MemoryConfig) Secret(name string) (string, bool) {
	val, ok := ec.secrets[name]
	return val, ok
}
