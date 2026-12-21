package task

import (
	"fmt"
	"path"
	"strings"
)

func (s Scope) ReadOnly() bool { return s.Paths != nil && len(s.Paths) == 0 }

func (s Scope) Unbounded() bool { return s.Paths == nil }

func Overlaps(a, b Brief) bool {
	if a.Scope.ReadOnly() || b.Scope.ReadOnly() {
		return false
	}
	if a.Scope.Unbounded() || b.Scope.Unbounded() {
		return true
	}
	for _, x := range a.Scope.Paths {
		px, err := anchorPattern(a.CWD, x)
		if err != nil {
			return true
		}
		for _, y := range b.Scope.Paths {
			py, err := anchorPattern(b.CWD, y)
			if err != nil {
				return true
			}
			if px.overlaps(py) {
				return true
			}
		}
	}
	return false
}

func anchorPattern(cwd, p string) (pattern, error) {
	q, err := normalizePattern(p)
	if err != nil {
		return pattern{}, err
	}
	q.rooted = path.IsAbs(p)
	if !q.rooted && path.IsAbs(cwd) {
		dir := strings.FieldsFunc(path.Clean(cwd), func(r rune) bool { return r == '/' })
		q.comps, q.rooted = append(dir, q.comps...), true
	}
	return q, nil
}

func normalizePattern(p string) (pattern, error) {
	if strings.TrimSpace(p) == "" {
		return pattern{}, fmt.Errorf("task: empty path in scope")
	}
	prefix := false
	if p == "**" {
		return pattern{prefix: true}, nil
	}
	if strings.HasSuffix(p, "/**") {
		prefix = true
		p = strings.TrimSuffix(p, "/**")
	}
	if strings.Contains(p, "*") || strings.Contains(p, "?") {
		return pattern{}, fmt.Errorf("task: unsupported glob in %q (only a final /** is allowed)", p)
	}
	c := path.Clean("/" + p)
	if strings.HasPrefix(path.Clean(p), "..") {
		return pattern{}, fmt.Errorf("task: path %q escapes the working tree", p)
	}
	c = strings.TrimPrefix(c, "/")
	var comps []string
	if c != "" {
		comps = strings.Split(c, "/")
	}
	return pattern{comps: comps, prefix: prefix}, nil
}

func ancestorOrEqual(a, b []string) bool {
	if len(a) > len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (p pattern) overlaps(q pattern) bool {
	switch {
	case p.rooted != q.rooted:
		return true
	case p.prefix && q.prefix:
		return ancestorOrEqual(p.comps, q.comps) || ancestorOrEqual(q.comps, p.comps)
	case p.prefix:
		return ancestorOrEqual(p.comps, q.comps)
	case q.prefix:
		return ancestorOrEqual(q.comps, p.comps)
	}

	return ancestorOrEqual(p.comps, q.comps) || ancestorOrEqual(q.comps, p.comps)
}
