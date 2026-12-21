package task

import "testing"

func TestOverlapsAnchorsAtTheWorkingDirectory(t *testing.T) {
	at := func(cwd string, p ...string) Brief { return Brief{CWD: cwd, Scope: sc(p...)} }
	cases := []struct {
		name string
		a, b Brief
		want bool
	}{
		{"absolute vs relative", at("/repo", "/repo/src/**"), at("/repo", "src/**"), true},
		{"nested cwd", at("/repo/sub", "x"), at("/repo", "sub/x"), true},
		{"other repository", at("/one", "src/**"), at("/two", "src/**"), false},
		{"other worktree", at("/repo", "src/**"), at("/repo-wt", "src/**"), false},
		{"nested worktree", at("/repo", "src/**"), at("/repo/.wt/a", "src/**"), false},
		{"whole tree per repository", at("/one", "**"), at("/two", "**"), false},
		{"whole tree vs nested cwd", at("/repo", "**"), at("/repo/sub", "a"), true},
		{"root glob", at("/one", "/**"), at("/two", "a"), true},
		{"absolute outside the cwd", at("/one", "/two/a"), at("/two", "a"), true},
		{"unclean cwd", at("/repo/sub/../", "a"), at("/repo", "a"), true},
		{"both cwd unknown", at("", "a"), at("", "b"), false},
		{"both cwd unknown same path", at("", "a"), at("", "a"), true},
		{"one cwd unknown", at("", "a"), at("/repo", "b"), true},
		{"relative cwd counts as unknown", at("sub", "a"), at("/repo", "b"), true},
		{"unknown cwd with absolute path", at("", "/repo/a"), at("/repo", "b"), false},
		{"unbounded stays global", Brief{CWD: "/one"}, at("/two", "a"), true},
		{"read-only stays free", at("/repo"), at("/repo", "a"), false},
	}
	for _, c := range cases {
		if got := Overlaps(c.a, c.b); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
		if got := Overlaps(c.b, c.a); got != c.want {
			t.Errorf("%s (reversed): got %v want %v", c.name, got, c.want)
		}
	}
}
