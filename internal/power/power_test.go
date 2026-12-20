package power

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"acp/internal/constants"
)

func found(names ...string) func(string) (string, error) {
	return func(n string) (string, error) {
		if slices.Contains(names, n) {
			return "/usr/bin/" + n, nil
		}
		return "", errors.New("not found")
	}
}

func TestKeepAwakeArgv(t *testing.T) {
	argv := []string{"claude", "--", "read the brief"}
	cases := []struct {
		name, mode, goos string
		look             func(string) (string, error)
		want             []string
	}{
		{"off", constants.KEEP_AWAKE_NO, "darwin", found("caffeinate"), argv},
		{"not answered", constants.KEEP_AWAKE_ASK, "darwin", found("caffeinate"), argv},
		{"macOS", constants.KEEP_AWAKE_YES, "darwin", found("caffeinate"), append([]string{"/usr/bin/caffeinate", "-i", "--"}, argv...)},
		{"linux", constants.KEEP_AWAKE_YES, "linux", found("systemd-inhibit"), append([]string{"/usr/bin/systemd-inhibit", "--what=idle:sleep", "--who=acp", "--why=" + constants.POWER_INHIBIT_WHY, "--"}, argv...)},
		{"tool missing", constants.KEEP_AWAKE_YES, "linux", found(), argv},
		{"other system", constants.KEEP_AWAKE_YES, "freebsd", found("caffeinate", "systemd-inhibit"), argv},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := KeepAwakeArgv(c.mode, c.goos, c.look, argv); !slices.Equal(got, c.want) {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}

func TestOnBatteryFromPmset(t *testing.T) {
	cases := map[string]struct {
		out    string
		on, ok bool
	}{
		"battery": {"Now drawing from 'Battery Power'\n -InternalBattery-0 80%; discharging", true, true},
		"ac":      {"Now drawing from 'AC Power'\n -InternalBattery-0 100%; charged", false, true},
		"desktop": {"Now drawing from 'AC Power'\n", false, true},
		"garbage": {"", false, false},
	}
	for name, c := range cases {
		on, ok := parsePmset(c.out)
		if on != c.on || ok != c.ok {
			t.Errorf("%s: got %v %v want %v %v", name, on, ok, c.on, c.ok)
		}
	}
}

func TestOnBatteryFromSysfs(t *testing.T) {
	supply := func(t *testing.T, files map[string]string) string {
		dir := t.TempDir()
		for p, v := range files {
			full := filepath.Join(dir, p)
			os.MkdirAll(filepath.Dir(full), 0o755)
			os.WriteFile(full, []byte(v+"\n"), 0o644)
		}
		return dir
	}
	cases := map[string]struct {
		files  map[string]string
		on, ok bool
	}{
		"unplugged laptop": {map[string]string{"AC/type": "Mains", "AC/online": "0", "BAT0/type": "Battery"}, true, true},
		"plugged laptop":   {map[string]string{"AC/type": "Mains", "AC/online": "1", "BAT0/type": "Battery"}, false, true},
		"desktop":          {map[string]string{"AC/type": "Mains", "AC/online": "1"}, false, true},
		"no supply info":   {map[string]string{}, false, false},
	}
	for name, c := range cases {
		on, ok := readSysfs(supply(t, c.files))
		if on != c.on || ok != c.ok {
			t.Errorf("%s: got %v %v want %v %v", name, on, ok, c.on, c.ok)
		}
	}
}

func TestDescribe(t *testing.T) {
	cases := []struct {
		name, mode     string
		battery, known bool
		warn           bool
		has            string
	}{
		{"battery not answered", constants.KEEP_AWAKE_ASK, true, true, true, "keep_awake yes"},
		{"battery refused", constants.KEEP_AWAKE_NO, true, true, true, "on battery"},
		{"battery but kept awake", constants.KEEP_AWAKE_YES, true, true, false, "kept awake"},
		{"plugged in", constants.KEEP_AWAKE_NO, false, true, false, "AC power"},
		{"unknown source", constants.KEEP_AWAKE_ASK, false, false, false, "unknown"},
	}
	for _, c := range cases {
		warn, detail := Describe(c.mode, c.battery, c.known)
		if warn != c.warn || !strings.Contains(detail, c.has) {
			t.Errorf("%s: warn %v detail %q", c.name, warn, detail)
		}
	}
}
