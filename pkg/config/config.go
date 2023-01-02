package config

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

const (
	// SettingLogMode controls whether 'production' or 'dev' logging is used.
	SettingLogMode = "sys.logging.mode"

	// SettingLogOutput controls whether logs should be written to console or to file.
	SettingLogOutput = "sys.logging.output"

	// SettingLogLevel controls log output level 'error', 'warn', 'info' or 'debug'.
	SettingLogLevel = "sys.logging.level"

	// SettingKeyVaultSource can be used to enable retrieving the secrets from azure key vault
	SettingKeyVaultSource = "sys.keyvault.source"

	// SettingKeyVaultRefreshIntervalSecs can be used to set the frequency with which secrets from azure key vault will be re-fetched and refreshed
	SettingKeyVaultRefreshIntervalSecs = "sys.keyvault.refresh.interval.secs"

	// SettingKeyVaultURL is used to specify azure key vault url where the secrets are loaded from
	SettingKeyVaultURL = "sys.keyvault.url"

	// SettingSecretMountPath is used to specify key vault secret mount path
	SettingSecretMountPath = "sys.secret.path"

	// SettingSecretMountPathRefreshIntervalSecs can be used to set the frequency with which secrets from mount will be read and refreshed
	SettingSecretMountPathRefreshIntervalSecs = "sys.secret.refresh.interval.secs"
)

// KeyVaultSource is the type used to determine which keyvault to load secrets from
// (e.g. 'azure','aws','hashicorp').  Currently only 'azure' is in use.
type KeyVaultSource string

const (
	// Azure is the 'azure' keyvault source
	Azure KeyVaultSource = "azure"
)

// Configuration abstracts the interface to varying configuration sources
type Configuration interface {
	// Setting gets a configuration setting, or a default value (if not present)
	Setting(name string, defaultValue string) (string, bool)

	// Value gets a configuration setting, or a default value (if not present)
	//
	// If the value is a simple string, use the Setting function in preference
	// to this function.  The Setting and Value are two different sets of APIs
	// that are not interoperable except when the cache type is a string.  Use
	// the Value API only if you need to deal with native JSON types such as
	// arrays, maps or the configuration has hierarchy.
	Value(name string, defaultValue interface{}) (interface{}, bool)

	// Secret gets a configuration secret
	Secret(name string) (string, bool)
}

var stopVaultFetch chan bool
var once sync.Once
var instance Configuration

// Detect automatically detects the configuration source
func Detect() Configuration {
	once.Do(func() {
		sources := make([]Configuration, 0, 10)

		sources = append(sources, &envConfig{})

		file, err := FromFile("settings.json")
		if err != nil {
			dbgPrintf("Config: settings.json not loaded: %v\n", err)
		} else {
			sources = append(sources, file)
		}

		keyvaultConfig, err := FromKeyVault((chainConfig)(sources))
		if err != nil {
			dbgPrintf("Config: key vault may not be configured for gateway service or config not loaded: %v\n", err)
		} else {
			sources = append(sources, keyvaultConfig)
		}
		folderMountConfig, err := FromFolderMount((chainConfig)(sources))
		if err != nil {
			dbgPrintf("Config: Folder mount may not be configured for gateway service or config is not loaded: %v\n", err)
		} else {
			sources = append(sources, folderMountConfig)
		}

		instance = (chainConfig)(sources)
	})

	return instance
}

// Free stops any background config / secret fetching threads
func Free() {
	if stopVaultFetch != nil {
		close(stopVaultFetch)
	}
}

// GetSettingAsInt gets a config setting as an `int`
func GetSettingAsInt(cfg Configuration, name string, defaultValue int) int {
	if val, ok := cfg.Setting(name, ""); ok {
		ret, err := strconv.Atoi(val)

		if err == nil {
			return ret
		}
	}

	return defaultValue
}

// GetSettingAsBool gets a config setting as a `bool`
func GetSettingAsBool(cfg Configuration, name string, defaultValue bool) bool {
	if val, ok := cfg.Setting(name, ""); ok {
		if b, err := strconv.ParseBool(val); err == nil {
			return b
		}
	}

	return defaultValue
}

// GetValueAsInt gets a config value as an `int`
func GetValueAsInt(conf Configuration, setting string, defaultValue int) int {
	v, ok := conf.Value(setting, defaultValue)
	if !ok {
		return defaultValue
	}

	if vi, ok := v.(float64); ok {
		// Golang JSON parser parses a number to float64
		return int(vi)
	} else if vi, ok := v.(int); ok {
		return vi
	}
	return defaultValue
}

// GetValueAsBool gets a config value as a `bool`
func GetValueAsBool(conf Configuration, setting string, defaultValue bool) bool {
	v, ok := conf.Value(setting, defaultValue)
	if !ok {
		return defaultValue
	}

	if _, ok = v.(bool); !ok {
		return defaultValue
	}
	return v.(bool)
}

func configDebug() bool {
	return os.Getenv("CONFIG_DEBUG") != ""
}

func dbgPrintf(msg string, args ...interface{}) {
	if configDebug() {
		fmt.Printf(msg, args...)
	}
}
