package diff

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	sigsyaml "sigs.k8s.io/yaml"
)

// Parse reads a file and returns its contents as a generic map.
// Supports JSON, YAML, and Terraform HCL-like JSON.
func Parse(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	ext := fileExt(path)
	switch ext {
	case ".json":
		return parseJSON(data)
	case ".yaml", ".yml", ".toml":
		return parseYAML(data)
	case ".hcl", ".tf":
		// HCL files: attempt YAML parse (Terraform JSON format)
		return parseYAML(data)
	default:
		// Try JSON first, then YAML
		m, err := parseJSON(data)
		if err != nil {
			return parseYAML(data)
		}
		return m, nil
	}
}

func parseJSON(data []byte) (map[string]interface{}, error) {
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("JSON parse: %w", err)
	}
	return m, nil
}

func parseYAML(data []byte) (map[string]interface{}, error) {
	var m map[string]interface{}
	if err := sigsyaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("YAML parse: %w", err)
	}
	return m, nil
}

func fileExt(path string) string {
	lower := strings.ToLower(path)
	for _, ext := range []string{".json", ".yaml", ".yml", ".toml", ".hcl", ".tf"} {
		if strings.HasSuffix(lower, ext) {
			return ext
		}
	}
	return ""
}
