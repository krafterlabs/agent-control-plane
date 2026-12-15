package tui

import "testing"

func TestThemeFromEnvTable(t *testing.T) {
	cases := []struct {
		name  string
		env   map[string]string
		ascii bool
		want  Theme
	}{
		{"defaults", map[string]string{}, false, Theme{Dark: true}},
		{"light", map[string]string{"ACP_THEME": "light"}, false, Theme{}},
		{"no color", map[string]string{"NO_COLOR": "1"}, false, Theme{Dark: true, NoColor: true}},
		{"ascii flag", map[string]string{}, true, Theme{Dark: true, ASCII: true}},
		{"linux console", map[string]string{"TERM": "linux"}, false, Theme{Dark: true, ASCII: true}},
	}
	for _, c := range cases {
		got := ThemeFromEnv(func(k string) string { return c.env[k] }, c.ascii)
		if got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
