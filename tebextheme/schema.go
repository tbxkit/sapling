package tebextheme

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// SchemaOption is one configurable option from a theme's schema.json,
// matching Tebex's own documented shape
// (https://docs.tebex.io/developers/templates/schema) field-for-field:
// what the template editor renders as a settings control (a colour
// picker, a select, a slider, ...), and what config() looks up by ID.
type SchemaOption struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Default     any      `json:"default"`
	Values      []string `json:"values,omitempty"`
	Min         *float64 `json:"min,omitempty"`
	Max         *float64 `json:"max,omitempty"`
}

// SchemaSection is one header-grouped group of options within
// schema.json's "config" array.
type SchemaSection struct {
	Header  string         `json:"header"`
	Options []SchemaOption `json:"options"`
}

// Schema is a real Tebex theme's schema.json: author/support metadata
// plus the config options that back both the config() Twig function and
// Tebex's own template-editor settings UI. See LoadSchema.
type Schema struct {
	Author       string          `json:"author"`
	SupportEmail string          `json:"support_email"`
	Config       []SchemaSection `json:"config"`
}

// LoadSchema reads sourceDir/schema.json, a real Tebex theme export's
// config-option schema. A theme with no schema.json — including Sapling's
// own starter-theme layout, which uses sapling.yaml instead — is not an
// error: LoadSchema returns (nil, nil), and Defaults() on a nil *Schema
// returns an empty map, so config() still degrades to nil-per-key exactly
// as ConfigFunc's own doc already promises.
func LoadSchema(sourceDir string) (*Schema, error) {
	data, err := os.ReadFile(filepath.Join(sourceDir, "schema.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read schema.json: %w", err)
	}

	var s Schema
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("decode schema.json: %w", err)
	}
	return &s, nil
}

// Defaults flattens Schema's header-grouped config sections into a single
// id -> default value map — the shape a rendered template's config() call
// actually reads (config('nav-style')), not the header-grouped structure
// schema.json itself uses to drive the Tebex template editor's UI. Safe
// to call on a nil *Schema (see LoadSchema).
func (s *Schema) Defaults() map[string]any {
	out := map[string]any{}
	if s == nil {
		return out
	}
	for _, section := range s.Config {
		for _, opt := range section.Options {
			out[opt.ID] = opt.Default
		}
	}
	return out
}
