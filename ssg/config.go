package ssg

import (
	"os"
	"path/filepath"
)

// Config is a site's top-level configuration, loaded from
// sapling.{yaml,yml,toml,json} at the project root.
type Config struct {
	Title   string
	BaseURL string
	Params  map[string]any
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

// LoadConfig reads the site config from sourceDir. If no config file is
// present, a Config with sensible defaults is returned rather than an
// error, so `sapling build` works on a bare content+layouts directory.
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
		m, err := decodeFrontMatter(c.format, data)
		if err != nil {
			return nil, err
		}
		return configFromMap(m), nil
	}
	return &Config{Title: "My Site", Params: map[string]any{}}, nil
}

func configFromMap(m map[string]any) *Config {
	cfg := &Config{Title: "My Site", Params: map[string]any{}}
	if v, ok := m["title"].(string); ok && v != "" {
		cfg.Title = v
	}
	if v, ok := m["baseURL"].(string); ok {
		cfg.BaseURL = v
	}
	if v, ok := m["params"].(map[string]any); ok {
		cfg.Params = v
	}
	return cfg
}
