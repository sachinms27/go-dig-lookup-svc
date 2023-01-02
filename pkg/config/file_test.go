package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"testing"
)

func TestFile(t *testing.T) {
	c, err := doFromFile(
		func() (io.ReadCloser, error) {
			return ioutil.NopCloser(bytes.NewReader([]byte(
				`{"settings":{"s1":"val","s4":5},"secrets":{"s2":"secret"}}`,
			))), nil
		},
	)

	if err != nil {
		t.Errorf("Error reading config: %v", err)
	}

	if sv, ok := c.Setting("s1", "default"); !ok || sv != "val" {
		t.Errorf("Failed to get expected setting")
	}

	if sv, ok := c.Setting("s3", "default"); ok || sv != "default" {
		t.Errorf("Fallback to setting failed")
	}

	if sv, ok := c.Value("s1", "default"); !ok || sv.(string) != "val" {
		t.Errorf("Failed to get expected value")
	}

	if sv, ok := c.Value("s3", "default"); ok || sv.(string) != "default" {
		t.Errorf("Fallback to value failed")
	}

	if sv, ok := c.Value("s4", 10); !ok || sv.(float64) != 5 {
		t.Errorf("Fallback to value failed")
	}

	if sv, ok := c.Value("s5", "default"); ok || sv.(string) != "default" {
		t.Errorf("Fallback to value failed")
	}

	if _, ok := c.Secret("s1"); ok {
		t.Errorf("Setting returned as secret")
	}

	if _, ok := c.Setting("s2", "default"); ok {
		t.Errorf("Secret returned as setting")
	}

	if _, ok := c.Value("s2", "default"); ok {
		t.Errorf("Secret returned as value")
	}

	if sv, ok := c.Secret("s2"); !ok || sv != "secret" {
		t.Errorf("Failed to get expected secret")
	}
}

func TestFileValue(t *testing.T) {
	testConfig := `
	{
		"settings": {
			"s1": [
				{
					"key1": "value1",
					"key2": "value2"
				},
				{
					"key3": "value3",
					"key4": "value4"
				}
			],
			"s2": {
				"name": "John Doe",
				"work": "From Home"
			},
			"s3": {
				"a": true,
				"b": 100
			},
			"s4": 500
		}
	}`
	c, err := doFromFile(
		func() (io.ReadCloser, error) {
			return ioutil.NopCloser(bytes.NewReader([]byte(
				testConfig,
			))), nil
		},
	)

	if err != nil {
		t.Error("Error reading config")
	}

	if sv, ok := c.Value("s0", nil); ok || sv != nil {
		t.Error("Failed to get expected value")
	}

	if sv, ok := c.Value("s1", nil); !ok || sv == nil {
		t.Error("Failed to get expected value")
	} else {
		var value []map[string]string

		if b, err := json.Marshal(sv); err != nil {
			t.Error("Failed to marshal value")
		} else if err = json.Unmarshal(b, &value); err != nil {
			t.Error("Failed to unmarshal value")
		} else {
			if k, ok := value[0]["key1"]; !ok || k != "value1" {
				t.Error("Failed to get the right value")
			}
		}
	}

	if sv, ok := c.Value("s2", nil); !ok || sv == nil {
		t.Error("Failed to get expected value")
	} else {
		type testType struct {
			Name string `json:"name"`
			Work string `json:"work"`
		}
		var value testType

		if b, err := json.Marshal(sv); err != nil {
			t.Errorf("Failed to marshal value: %v\n", err)
		} else if err = json.Unmarshal(b, &value); err != nil {
			t.Errorf("Failed to unmarshal value: %v\n", err)
		} else if value.Name != "John Doe" {
			t.Errorf("Got wrong value: %+v\n", value)
		}
	}

	if sv, ok := c.Value("s3", nil); !ok || sv == nil {
		t.Error("Failed to get expected value")
	} else {
		type testType struct {
			A bool `json:"a"`
			B int  `json:"b"`
		}
		var value testType

		if b, err := json.Marshal(sv); err != nil {
			t.Errorf("Failed to marshal value: %v\n", err)
		} else if err = json.Unmarshal(b, &value); err != nil {
			t.Errorf("Failed to unmarshal value: %v\n", err)
		} else if !value.A {
			t.Errorf("Got wrong value: %+v\n", value)
		} else if value.B != 100 {
			t.Errorf("Got wrong value: %+v\n", value)
		}
	}

	if sv := GetValueAsInt(c, "s4", 1); sv != 500 {
		t.Error("Failed to get expected value")
	}
}

func TestInvalidFile(t *testing.T) {
	_, err := doFromFile(
		func() (io.ReadCloser, error) {
			return ioutil.NopCloser(bytes.NewReader([]byte(
				`{"settings":{"s1":"va`,
			))), nil
		},
	)

	if err == nil {
		t.Fatalf("Expected error reading invalid file")
	}
}

func TestFileOpenFail(t *testing.T) {
	_, err := doFromFile(
		func() (io.ReadCloser, error) {
			return nil, fmt.Errorf("open fail")
		},
	)

	if err == nil {
		t.Fatalf("Expected error for missing file")
	}
}
