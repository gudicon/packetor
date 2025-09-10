package repo

import (
	"fmt"
	"sort"

	"github.com/Masterminds/semver/v3"
	"github.com/gudicon/packetor/internal/version"
	"github.com/pkg/sftp"
)

func ListPackageVersions(s *sftp.Client, pkgDir string) ([]string, error) {
	entries, err := s.ReadDir(pkgDir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

func PickVersion(all []string, constraint string) (string, error) {
	if len(all) == 0 {
		return "", fmt.Errorf("no versions on server")
	}
	type pair struct {
		raw string
		v   *semver.Version
	}
	var vv []pair
	for _, r := range all {
		v, err := semver.NewVersion(version.NormalizeSemver(r))
		if err == nil {
			vv = append(vv, pair{raw: r, v: v})
		}
	}
	if len(vv) == 0 {
		return "", fmt.Errorf("no semver-compatible versions")
	}
	if constraint == "" {
		sort.Slice(vv, func(i, j int) bool { return vv[i].v.LessThan(vv[j].v) })
		return vv[len(vv)-1].raw, nil
	}
	c, err := semver.NewConstraint(constraint)
	if err != nil {
		fixed := version.NormalizeConstraint(constraint)
		c, err = semver.NewConstraint(fixed)
		if err != nil {
			return "", fmt.Errorf("bad constraint %q: %w", constraint, err)
		}
	}
	var matched []pair
	for _, p := range vv {
		if c.Check(p.v) {
			matched = append(matched, p)
		}
	}
	if len(matched) == 0 {
		return "", fmt.Errorf("no versions match %q", constraint)
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].v.LessThan(matched[j].v) })
	return matched[len(matched)-1].raw, nil
}
