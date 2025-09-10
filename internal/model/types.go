package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Target struct {
	Path    string   `json:"path" yaml:"path"`
	Exclude []string `json:"exclude,omitempty" yaml:"exclude,omitempty"`
}

func (t *Target) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' { // короткая форма: "./dir/*.txt"
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		t.Path = s
		return nil
	}
	type alias Target
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*t = Target(a)
	return nil
}

func (t *Target) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		var s string
		if err := n.Decode(&s); err != nil {
			return err
		}
		t.Path = s
		return nil
	case yaml.MappingNode:
		type alias Target
		var a alias
		if err := n.Decode(&a); err != nil {
			return err
		}
		*t = Target(a)
		return nil
	default:
		return fmt.Errorf("unsupported YAML node for target: %v", n.Kind)
	}
}

type DepSpec struct {
	Name string `json:"name" yaml:"name"`
	Ver  string `json:"ver,omitempty" yaml:"ver,omitempty"`
}

type FileMeta struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type ArchiveMeta struct {
	Name         string     `json:"name"`
	Version      string     `json:"version"`
	CreatedAt    time.Time  `json:"createdAt"`
	Files        []FileMeta `json:"files"`
	Dependencies []DepSpec  `json:"dependencies,omitempty"`
}

func SplitExcludes(ex []string) []string {
	if len(ex) == 1 && strings.Contains(ex[0], ",") {
		parts := strings.Split(ex[0], ",")
		res := make([]string, 0, len(parts))
		for _, p := range parts {
			res = append(res, strings.TrimSpace(p))
		}
		return res
	}
	return ex
}
