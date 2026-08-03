package ssg

import (
	"bytes"
	"encoding/json"
	"fmt"

	toml "github.com/pelletier/go-toml/v2"
	yaml "go.yaml.in/yaml/v3"
)

// splitFrontMatter separates a content file's front matter from its body.
// It recognizes YAML (---), TOML (+++), and JSON ({ ... }) delimited front
// matter; a file with none of these is treated as body-only.
func splitFrontMatter(data []byte) (meta map[string]any, body []byte, err error) {
	switch {
	case bytes.HasPrefix(data, []byte("---")):
		rest, block, ok := extractDelimited(data, "---")
		if !ok {
			return nil, data, nil
		}
		meta, err = decodeFrontMatter("yaml", block)
		return meta, rest, err
	case bytes.HasPrefix(data, []byte("+++")):
		rest, block, ok := extractDelimited(data, "+++")
		if !ok {
			return nil, data, nil
		}
		meta, err = decodeFrontMatter("toml", block)
		return meta, rest, err
	case bytes.HasPrefix(bytes.TrimLeft(data, " \t\r\n"), []byte("{")):
		trimmed := bytes.TrimLeft(data, " \t\r\n")
		end, ok := matchingBrace(trimmed)
		if !ok {
			return nil, data, nil
		}
		meta, err = decodeFrontMatter("json", trimmed[:end+1])
		return meta, trimmed[end+1:], err
	}
	return nil, data, nil
}

// extractDelimited pulls the block between a line containing only delim
// and the next line containing only delim, returning the remaining body
// and the block content.
func extractDelimited(data []byte, delim string) (body, block []byte, ok bool) {
	lines := bytes.SplitAfter(data, []byte("\n"))
	if len(lines) == 0 {
		return data, nil, false
	}
	first := bytes.TrimRight(lines[0], "\r\n")
	if string(first) != delim {
		return data, nil, false
	}
	for i := 1; i < len(lines); i++ {
		line := bytes.TrimRight(lines[i], "\r\n")
		if string(line) == delim {
			block = bytes.Join(lines[1:i], nil)
			body = bytes.Join(lines[i+1:], nil)
			return body, block, true
		}
	}
	return data, nil, false
}

// matchingBrace finds the index of the closing brace matching the opening
// brace at data[0], respecting (very naively) string literals.
func matchingBrace(data []byte) (int, bool) {
	depth := 0
	inString := false
	var quote byte
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			if c == '\\' {
				i++
				continue
			}
			if c == quote {
				inString = false
			}
			continue
		}
		switch c {
		case '"', '\'':
			inString = true
			quote = c
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i, true
			}
		}
	}
	return 0, false
}

func decodeFrontMatter(format string, data []byte) (map[string]any, error) {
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
		return nil, fmt.Errorf("unknown front matter format %q", format)
	}
	if err != nil {
		return nil, fmt.Errorf("decode %s front matter: %w", format, err)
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
