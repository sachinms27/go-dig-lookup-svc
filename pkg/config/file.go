package config

import (
	"encoding/json"
	"io"
	"io/ioutil"
	"os"
)

type fileConfig struct {
	Settings map[string]interface{} `json:"settings"`
	Secrets  map[string]string      `json:"secrets"`
}

type openFn func() (io.ReadCloser, error)

// FromFile loads configuration from a file.  Config files are meant for development purposes only -
// secrets are NOT stored securely.
func FromFile(name string) (Configuration, error) {
	return doFromFile(func() (io.ReadCloser, error) { return os.Open(name) })
}

func doFromFile(opener openFn) (Configuration, error) {
	f, err := opener()
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return FromReader(f)
}

// FromReader loads configuration from a reader.  Config files are meant for development purposes only -
// secrets are NOT stored securely.
func FromReader(r io.Reader) (Configuration, error) {
	fc := fileConfig{}

	data, err := ioutil.ReadAll(r)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(data, &fc)
	if err != nil {
		return nil, err
	}

	dbgPrintf("Config: Loaded settings...\n")
	dbgPrintf("  Settings:\n")
	for k, v := range fc.Settings {
		dbgPrintf("   %s: %s\n", k, v)
	}
	dbgPrintf("  Secrets:\n")
	for k := range fc.Secrets {
		dbgPrintf("   %s: ****\n", k)
	}

	return &fc, nil
}

// Setting gets the value of a setting
func (fc *fileConfig) Setting(name string, defaultValue string) (string, bool) {
	val, ok := fc.Settings[name]
	if !ok {
		return defaultValue, false
	}

	sval, ok := val.(string)
	if !ok {
		return defaultValue, false
	}

	return sval, true
}

// Value gets the value of a setting
func (fc *fileConfig) Value(name string, defaultValue interface{}) (interface{}, bool) {
	val, ok := fc.Settings[name]
	if !ok {
		return defaultValue, false
	}

	return val, true
}

// Secret gets the value of a secret
func (fc *fileConfig) Secret(name string) (string, bool) {
	val, ok := fc.Secrets[name]
	if !ok {
		return "", false
	}

	return val, true
}
