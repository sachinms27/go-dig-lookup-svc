package config

type chainConfig []Configuration

// Setting gets the value of a setting
func (chain chainConfig) Setting(name string, defaultValue string) (string, bool) {
	for _, c := range chain {
		v, ok := c.Setting(name, defaultValue)
		if ok {
			return v, true
		}
	}

	return defaultValue, false
}

// Value gets the value of a setting
func (chain chainConfig) Value(name string, defaultValue interface{}) (interface{}, bool) {
	for _, c := range chain {
		v, ok := c.Value(name, defaultValue)
		if ok {
			return v, true
		}
	}

	return defaultValue, false
}

// Setting gets the value of a secret
func (chain chainConfig) Secret(name string) (string, bool) {
	for _, c := range chain {
		v, ok := c.Secret(name)
		if ok {
			return v, true
		}
	}

	return "", false
}
