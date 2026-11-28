package ddns

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Preset is a provider that speaks dyndns2, and its update URL.
type Preset struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Server string `json:"server"`
	Note   string `json:"note,omitempty"`
}

//go:embed presets.json
var presetsJSON []byte

// Presets are the dyndns2 presets: the node's own file when it has one
// (path), else the list that ships. They are data, not code, so a
// provider is added without a release.
func Presets(path string) ([]Preset, error) {
	data := presetsJSON
	if path != "" {
		b, err := os.ReadFile(path)
		switch {
		case err == nil:
			data = b
		case !errors.Is(err, fs.ErrNotExist):
			return nil, err
		}
	}
	var doc struct {
		Presets []Preset `json:"presets"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("dynamic DNS presets: %w", err)
	}
	return doc.Presets, nil
}
