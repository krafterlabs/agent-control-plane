package app

import (
	"path/filepath"
	"testing"
)

func TestResolvePathsTable(t *testing.T) {
	t.Setenv("HOME", "/home/u")
	cases := []struct {
		name string
		env  map[string]string
		want Paths
	}{
		{"acp home wins", map[string]string{"ACP_HOME": "/x", "XDG_CONFIG_HOME": "/c"}, Paths{State: "/x/state", Config: "/x/config/config.yml"}},
		{"xdg", map[string]string{"XDG_CONFIG_HOME": "/c", "XDG_STATE_HOME": "/s"}, Paths{State: "/s/acp", Config: "/c/acp/config.yml"}},
		{"defaults", map[string]string{}, Paths{State: "/home/u/.local/state/acp", Config: "/home/u/.config/acp/config.yml"}},
		{"relative xdg is ignored", map[string]string{"XDG_CONFIG_HOME": "rel/c", "XDG_STATE_HOME": "./s"}, Paths{State: "/home/u/.local/state/acp", Config: "/home/u/.config/acp/config.yml"}},
	}
	for _, c := range cases {
		got, err := ResolvePaths(func(k string) string { return c.env[k] })
		if err != nil || got != c.want {
			t.Errorf("%s: %+v %v, want %+v", c.name, got, err, c.want)
		}
	}
}

func TestRelativeACPHomeBecomesAbsolute(t *testing.T) {
	got, err := ResolvePaths(func(k string) string {
		if k == "ACP_HOME" {
			return "rel"
		}
		return ""
	})
	if err != nil || !filepath.IsAbs(got.State) || !filepath.IsAbs(got.Config) {
		t.Fatalf("relative ACP_HOME gave %+v %v; hooks run from other directories and would open another ledger", got, err)
	}
}

func TestPathsDerivedLocations(t *testing.T) {
	p := Paths{State: "/s", Config: "/c/acp/config.yml"}
	if p.DBPath() != filepath.Join("/s", "acp.db") {
		t.Fatal(p.DBPath())
	}
	if p.RolesDir() != filepath.Join("/c/acp", "roles") {
		t.Fatal(p.RolesDir())
	}
}
