package ssg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	toml "github.com/pelletier/go-toml/v2"
	yaml "go.yaml.in/yaml/v3"
)

// Config is a theme's top-level configuration, loaded from
// sapling.{yaml,yml,toml,json} at the project root.
type Config struct {
	Name   string
	Params map[string]any
}

// GetAttr gives templates the same lowercase attribute convention
// ({{ theme.name }}) as a Tebex integration's store/basket/package
// objects.
func (c *Config) GetAttr(name string) (any, bool) {
	switch name {
	case "name":
		return c.Name, true
	case "params":
		return c.Params, true
	}
	return nil, false
}

var configCandidates = []struct {
	file   string
	format string
}{
	{"sapling.yaml", "yaml"},
	{"sapling.yml", "yaml"},
	{"sapling.toml", "toml"},
	{"sapling.json", "json"},
}

// findConfigFile reports which of sapling.{yaml,yml,toml,json} exists in
// sourceDir, if any. An empty string means the theme has no explicit
// config file, so LoadConfig's defaults apply.
func findConfigFile(sourceDir string) (string, error) {
	for _, c := range configCandidates {
		path := filepath.Join(sourceDir, c.file)
		if _, err := os.Stat(path); err == nil {
			return c.file, nil
		} else if !os.IsNotExist(err) {
			return "", err
		}
	}
	return "", nil
}

// LoadConfig reads the theme config from sourceDir. If no config file is
// present, a Config with sensible defaults is returned rather than an
// error, so `sapling build` works on a bare templates/ directory.
func LoadConfig(sourceDir string) (*Config, error) {
	for _, c := range configCandidates {
		path := filepath.Join(sourceDir, c.file)
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		m, err := decodeConfig(c.format, data)
		if err != nil {
			return nil, err
		}
		return configFromMap(m), nil
	}
	return &Config{Name: "My Theme", Params: map[string]any{}}, nil
}

func configFromMap(m map[string]any) *Config {
	cfg := &Config{Name: "My Theme", Params: map[string]any{}}
	if v, ok := m["name"].(string); ok && v != "" {
		cfg.Name = v
	}
	if v, ok := m["params"].(map[string]any); ok {
		cfg.Params = v
	}
	return cfg
}

// decodeConfig decodes a whole sapling.{yaml,toml,json} file into a
// generic map.
func decodeConfig(format string, data []byte) (map[string]any, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return map[string]any{}, nil
	}
	m := map[string]any{}
	var err error
	switch format {
	case "yaml":
		err = yaml.Unmarshal(data, &m)
	case "toml":
		err = toml.Unmarshal(data, &m)
	case "json":
		err = json.Unmarshal(data, &m)
	default:
		return nil, fmt.Errorf("unknown config format %q", format)
	}
	if err != nil {
		return nil, fmt.Errorf("decode %s config: %w", format, err)
	}
	return normalizeMap(m), nil
}

// normalizeMap recursively converts map[any]any (as yaml.v3 sometimes
// produces for nested maps) into map[string]any so template attribute
// access (which only handles string-keyed maps) works uniformly.
func normalizeMap(v any) map[string]any {
	out := map[string]any{}
	m, ok := v.(map[string]any)
	if !ok {
		return out
	}
	for k, val := range m {
		out[k] = normalizeValue(val)
	}
	return out
}

func normalizeValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return normalizeMap(t)
	case map[any]any:
		m := map[string]any{}
		for k, val := range t {
			m[fmt.Sprint(k)] = normalizeValue(val)
		}
		return m
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = normalizeValue(item)
		}
		return out
	default:
		return v
	}
}
