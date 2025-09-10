package version

import "strings"

func NormalizeSemver(v string) string {
	s := strings.TrimSpace(v)
	s = strings.TrimPrefix(s, "v")
	parts := strings.Split(s, ".")
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	return strings.Join(parts[:3], ".")
}

func NormalizeConstraint(c string) string {
	c = strings.TrimSpace(c)
	c = strings.ReplaceAll(c, ">=", ">= ")
	c = strings.ReplaceAll(c, "<=", "<= ")
	c = strings.ReplaceAll(c, ">", "> ")
	c = strings.ReplaceAll(c, "<", "< ")
	c = strings.ReplaceAll(c, "=", "= ")
	fields := strings.Fields(c)
	for i, f := range fields {
		if isVersionToken(f) {
			fields[i] = NormalizeSemver(f)
		}
	}
	return strings.Join(fields, " ")
}

func isVersionToken(s string) bool {
	if s == "" {
		return false
	}
	if s[0] < '0' || s[0] > '9' {
		return false
	}
	return true
}
