package config

import (
	"errors"
	"net/url"
)

// FromKeyVault loads a config source that accesses secrets from a vault.
//
// The actual vault and it's location is determined by `loadedConfigs`
func FromKeyVault(loadedConfigs Configuration) (Configuration, error) {
	settingKeyVaultSource, _ := loadedConfigs.Setting(SettingKeyVaultSource, string(Azure))
	vaultURL, _ := loadedConfigs.Setting(SettingKeyVaultURL, "")
	// default refresh interval is 5 mins
	refreshInterval := GetSettingAsInt(loadedConfigs, SettingKeyVaultRefreshIntervalSecs, 300)

	if !isValidURL(vaultURL) {
		return nil, errors.New("invalid key vault url provided")
	}

	switch KeyVaultSource(settingKeyVaultSource) {
	case Azure:
		return getAzureKeyVaultConfig(vaultURL, refreshInterval)
	default:
		return nil, errors.New("no matching key vault source configured")
	}
}

func isValidURL(str string) bool {
	u, err := url.Parse(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}
