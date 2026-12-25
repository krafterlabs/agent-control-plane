package marketplace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"acp/internal/constants"
)

func TestWithMarketplaceAutoUpdate(t *testing.T) {
	source := `"source":{"repo":"krafterlabs/skills","source":"github"}`
	cases := []struct {
		name, in string
		changed  bool
		want     bool
	}{
		{"no file", "", true, true},
		{"declared without the key", `{"model":"x","extraKnownMarketplaces":{"krafterlabs":{` + source + `}}}`, true, true},
		{"operator turned it off", `{"extraKnownMarketplaces":{"krafterlabs":{` + source + `,"autoUpdate":false}}}`, false, false},
	}
	for _, c := range cases {
		out, changed, err := withAutoUpdate([]byte(c.in))
		if err != nil || changed != c.changed {
			t.Fatalf("%s: changed %v err %v", c.name, changed, err)
		}
		if !changed {
			continue
		}
		var got struct {
			Model   string `json:"model"`
			Markets map[string]struct {
				Source     map[string]string `json:"source"`
				AutoUpdate bool              `json:"autoUpdate"`
			} `json:"extraKnownMarketplaces"`
		}
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatal(err)
		}
		m := got.Markets[constants.MARKETPLACE_NAME]
		if m.AutoUpdate != c.want || m.Source["repo"] != constants.MARKETPLACE_REPO {
			t.Fatalf("%s: %s", c.name, out)
		}
		if strings.Contains(c.in, `"model"`) && got.Model != "x" {
			t.Fatalf("%s: lost other settings: %s", c.name, out)
		}
	}
	if _, _, err := withAutoUpdate([]byte("{broken")); err == nil {
		t.Fatal("broken settings must not be overwritten")
	}
}

func TestMarketplaceAutoUpdateKeepsASymlinkedSettingsFile(t *testing.T) {
	dir, dotfiles := t.TempDir(), t.TempDir()
	real := filepath.Join(dotfiles, "settings.json")
	link := filepath.Join(dir, constants.CLAUDE_SETTINGS_FILE)
	if err := os.WriteFile(real, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if err := autoUpdate(func(k string) string { return map[string]string{constants.ENV_CLAUDE_CONFIG_DIR: dir}[k] }); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was replaced by a file: %v %v", fi, err)
	}
	if b, _ := os.ReadFile(real); !strings.Contains(string(b), constants.CLAUDE_SETTINGS_AUTO_UPDATE) {
		t.Fatalf("the linked file was not updated: %s", b)
	}
}
