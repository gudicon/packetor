package manifest

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/gudicon/packetor/internal/model"
	"gopkg.in/yaml.v3"
)

type CreateManifest struct {
	Name     string          `json:"name" yaml:"name"`
	Ver      string          `json:"ver" yaml:"ver"`
	Targets  []model.Target  `json:"targets" yaml:"targets"`
	Packages []model.DepSpec `json:"packages,omitempty" yaml:"packages,omitempty"`
	Packets  []model.DepSpec `json:"packets,omitempty" yaml:"packets,omitempty"`
}

func ReadCreateManifest(path string) (*CreateManifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m CreateManifest
	switch {
	case isJSON(path):
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, err
		}
	case isYAML(path):
		if err := yaml.Unmarshal(b, &m); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported manifest format: %s", path)
	}
	if m.Name == "" || m.Ver == "" {
		return nil, fmt.Errorf("manifest must include name and ver")
	}
	return &m, nil
}
