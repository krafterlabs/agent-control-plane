package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadTable(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.yml")
	if err := os.WriteFile(bad, []byte("not: [valid"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		path    string
		wantErr string
	}{
		{"missing file means defaults", filepath.Join(dir, "absent.yml"), ""},
		{"unreadable path", dir, "is a directory"},
		{"malformed yaml", bad, ""},
	}
	for _, c := range cases {
		r, err := Load(c.path)
		switch c.name {
		case "missing file means defaults":
			if err != nil || r == nil {
				t.Errorf("%s: %v", c.name, err)
			}
		case "unreadable path":
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("%s: %v", c.name, err)
			}
		default:
			if err == nil {
				t.Errorf("%s: no error", c.name)
			}
		}
	}
}
