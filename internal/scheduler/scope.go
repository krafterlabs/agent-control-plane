package scheduler

import (
	"path/filepath"
	"slices"
	"strings"

	"acp/internal/task"
)

func realScope(b task.Brief) task.Brief {
	b.Scope.Paths = slices.Clone(b.Scope.Paths)
	for i, p := range b.Scope.Paths {
		base, tree := strings.CutSuffix(p, "/**")
		if p == "**" {
			base, tree = ".", true
		}
		if base == "" || strings.ContainsAny(base, "*?") {
			continue
		}
		if !filepath.IsAbs(base) {
			if !filepath.IsAbs(b.CWD) || !filepath.IsLocal(base) {
				continue
			}
			base = filepath.Join(b.CWD, base)
		}
		base = realPath(base)
		if tree {
			base += "/**"
		}
		b.Scope.Paths[i] = base
	}
	b.CWD = realPath(b.CWD)
	return b
}

func realPath(p string) string {
	if !filepath.IsAbs(p) {
		return p
	}
	rest := ""
	for dir := filepath.Clean(p); ; dir = filepath.Dir(dir) {
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(real, rest)
		}
		if dir == filepath.Dir(dir) {
			return p
		}
		rest = filepath.Join(filepath.Base(dir), rest)
	}
}
