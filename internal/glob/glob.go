package glob

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	ds "github.com/bmatcuk/doublestar/v4"
	"github.com/gudicon/packetor/internal/model"
)

type CollectedFile struct {
	Rel  string
	Abs  string
	Info os.FileInfo
}

func CollectFiles(targets []model.Target, baseDir string) ([]CollectedFile, error) {
	base := baseDir
	if base == "" {
		base = "."
	}
	added := map[string]bool{}
	var out []CollectedFile
	for _, t := range targets {
		if t.Path == "" {
			continue
		}
		matches, err := ds.Glob(os.DirFS(base), t.Path, ds.WithFilesOnly())
		if err != nil {
			return nil, fmt.Errorf("glob %q: %w", t.Path, err)
		}
		ex := model.SplitExcludes(t.Exclude)
		for _, rel := range matches {
			if ShouldExclude(rel, ex) {
				continue
			}
			if added[rel] {
				continue
			}
			abs := filepath.Join(base, rel)
			fi, err := os.Lstat(abs)
			if err != nil {
				return nil, err
			}
			if fi.Mode().IsRegular() {
				out = append(out, CollectedFile{Rel: filepath.ToSlash(rel), Abs: abs, Info: fi})
				added[rel] = true
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Rel < out[j].Rel })
	return out, nil
}

func ShouldExclude(rel string, patterns []string) bool {
	if len(patterns) == 0 {
		return false
	}
	for _, p := range patterns {
		if p == "" {
			continue
		}
		ok, err := ds.PathMatch(p, rel)
		if err == nil && ok {
			return true
		}
	}
	return false
}
