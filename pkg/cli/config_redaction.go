package cli

import (
	"encoding/json"
	"strings"

	"gopkg.in/yaml.v3"
)

const redactedConfigValue = "[REDACTED]"

var sensitiveConfigKeyMarkers = []string{
	"password",
	"passwd",
	"secret",
	"apikey",
	"token",
	"authorization",
	"cookie",
	"privatekey",
	"credential",
	"accesskey",
	"headers",
}

func isSensitiveConfigKey(key string) bool {
	normalized := strings.ToLower(key)
	normalized = strings.NewReplacer("_", "", "-", "", ".", "", " ", "").Replace(normalized)
	for _, marker := range sensitiveConfigKeyMarkers {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

func redactConfigForDisplay(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		redacted := make(map[string]interface{}, len(typed))
		for key, item := range typed {
			if isSensitiveConfigKey(key) {
				redacted[key] = redactedConfigValue
			} else {
				redacted[key] = redactConfigForDisplay(item)
			}
		}
		return redacted
	case map[interface{}]interface{}:
		redacted := make(map[interface{}]interface{}, len(typed))
		for key, item := range typed {
			if stringKey, ok := key.(string); ok && isSensitiveConfigKey(stringKey) {
				redacted[key] = redactedConfigValue
			} else {
				redacted[key] = redactConfigForDisplay(item)
			}
		}
		return redacted
	case []interface{}:
		redacted := make([]interface{}, len(typed))
		for i, item := range typed {
			redacted[i] = redactConfigForDisplay(item)
		}
		return redacted
	default:
		return value
	}
}

func redactYAMLForDisplay(data []byte) ([]byte, error) {
	var value interface{}
	if err := yaml.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	return yaml.Marshal(redactConfigForDisplay(value))
}

func redactJSONForDisplay(data []byte) ([]byte, error) {
	var value interface{}
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	return json.MarshalIndent(redactConfigForDisplay(value), "", "  ")
}
