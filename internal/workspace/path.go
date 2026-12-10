package workspace

import (
	"path/filepath"
	"strings"
)

func splitPath(p string) []string {
	slashed := filepath.ToSlash(filepath.Clean(p))
	parts := strings.Split(slashed, "/")
	out := parts[:0]
	for _, part := range parts {
		if part == "" || part == "." {
			continue
		}
		out = append(out, part)
	}
	return out
}

func joinPath(dir, name string) string {
	if dir == "" {
		return name
	}
	return filepath.Join(dir, name)
}
