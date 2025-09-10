package manifest

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/gudicon/packetor/internal/model"
	"gopkg.in/yaml.v3"
)

type UpdateManifest struct {
	Packages []model.DepSpec `json:"packages" yaml:"packages"`
}

func ReadUpdateManifest(path string) (*UpdateManifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m UpdateManifest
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
	return &m, nil
}

func isJSON(p string) bool { return hasAnySuffixInsensitive(p, ".json") }
func isYAML(p string) bool { return hasAnySuffixInsensitive(p, ".yaml", ".yml") }

func hasAnySuffixInsensitive(s string, suf ...string) bool {
	ls := strings.ToLower(s)
	for _, x := range suf {
		if strings.HasSuffix(ls, x) {
			return true
		}
	}
	return false
}
