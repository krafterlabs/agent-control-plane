package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvePathsTable(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want Paths
	}{
		{"acp home is the root", map[string]string{"ACP_HOME": "/x", "HOME": "/home/u", "XDG_CONFIG_HOME": "/c"}, Paths{State: "/x", Config: "/x/config.yml"}},
		{"defaults", map[string]string{"HOME": "/home/u"}, Paths{State: "/home/u/.acp", Config: "/home/u/.acp/config.yml"}},
		{"xdg is ignored", map[string]string{"HOME": "/home/u", "XDG_CONFIG_HOME": "/c", "XDG_STATE_HOME": "/s"}, Paths{State: "/home/u/.acp", Config: "/home/u/.acp/config.yml"}},
	}
	for _, c := range cases {
		got, err := ResolvePaths(func(k string) string { return c.env[k] })
		if err != nil || got != c.want {
			t.Errorf("%s: %+v %v, want %+v", c.name, got, err, c.want)
		}
	}
}

func TestResolvePathsNeedsHome(t *testing.T) {
	if _, err := ResolvePaths(func(string) string { return "" }); err == nil {
		t.Fatal("no HOME and no ACP_HOME resolved a root")
	}
}

func TestResolvePathsUsesOldDirsUntilMigrated(t *testing.T) {
	home := t.TempDir()
	env := map[string]string{"HOME": home}
	get := func(k string) string { return env[k] }
	if err := os.MkdirAll(filepath.Join(home, ".local", "state", "acp"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := ResolvePaths(get)
	want := Paths{State: filepath.Join(home, ".local", "state", "acp"), Config: filepath.Join(home, ".config", "acp", "config.yml")}
	if err != nil || got != want {
		t.Fatalf("unmigrated: %+v %v, want %+v", got, err, want)
	}
	env["XDG_CONFIG_HOME"] = filepath.Join(home, "xc")
	if got, _ := ResolvePaths(get); got.Config != filepath.Join(home, "xc", "acp", "config.yml") {
		t.Fatalf("old config under absolute XDG_CONFIG_HOME not used: %+v", got)
	}
	if err := os.Mkdir(filepath.Join(home, ".acp"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got, _ := ResolvePaths(get); got.State != filepath.Join(home, ".acp") {
		t.Fatalf("~/.acp exists but old dirs used: %+v", got)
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
	p := Paths{State: "/r", Config: "/r/config.yml"}
	if p.DBPath() != filepath.Join("/r", "acp.db") {
		t.Fatal(p.DBPath())
	}
	if p.RolesDir() != filepath.Join("/r", "roles") {
		t.Fatal(p.RolesDir())
	}
}
