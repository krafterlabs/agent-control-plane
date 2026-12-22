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
		allowed          []string
		want             []string
	}{
		{"off", constants.KEEP_AWAKE_NO, "darwin", found("caffeinate"), nil, argv},
		{"not answered", constants.KEEP_AWAKE_ASK, "darwin", found("caffeinate"), nil, argv},
		{"macOS", constants.KEEP_AWAKE_YES, "darwin", found("caffeinate"), nil, append([]string{"/usr/bin/caffeinate", "-i", "--"}, argv...)},
		{"linux", constants.KEEP_AWAKE_YES, "linux", found("systemd-inhibit"), []string{"idle:sleep", "idle"}, append([]string{"/usr/bin/systemd-inhibit", "--no-ask-password", "--what=idle:sleep", "--who=acp", "--why=" + constants.POWER_INHIBIT_WHY, "--"}, argv...)},
		{"linux may only block idle", constants.KEEP_AWAKE_YES, "linux", found("systemd-inhibit"), []string{"idle"}, append([]string{"/usr/bin/systemd-inhibit", "--no-ask-password", "--what=idle", "--who=acp", "--why=" + constants.POWER_INHIBIT_WHY, "--"}, argv...)},
		{"linux may block nothing", constants.KEEP_AWAKE_YES, "linux", found("systemd-inhibit"), nil, argv},
		{"tool missing", constants.KEEP_AWAKE_YES, "linux", found(), nil, argv},
		{"other system", constants.KEEP_AWAKE_YES, "freebsd", found("caffeinate", "systemd-inhibit"), nil, argv},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			probe := func(_, what string) bool { return slices.Contains(c.allowed, what) }
			if got := KeepAwakeArgv(c.mode, c.goos, c.look, probe, argv); !slices.Equal(got, c.want) {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}

func TestCanInhibitProbesOncePerProcess(t *testing.T) {
	dir := t.TempDir()
	calls, tool := filepath.Join(dir, "calls"), filepath.Join(dir, "systemd-inhibit")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\necho x >>'"+calls+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if !CanInhibit(tool, "idle") {
			t.Fatal("probe refused")
		}
	}
	got, _ := os.ReadFile(calls)
	if string(got) != "x\n" {
		t.Fatalf("probe ran %d times, want 1", strings.Count(string(got), "x"))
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
		"unplugged laptop":              {map[string]string{"AC/type": "Mains", "AC/online": "0", "BAT0/type": "Battery"}, true, true},
		"plugged laptop":                {map[string]string{"AC/type": "Mains", "AC/online": "1", "BAT0/type": "Battery"}, false, true},
		"desktop":                       {map[string]string{"AC/type": "Mains", "AC/online": "1"}, false, true},
		"desktop with a mouse battery":  {map[string]string{"AC/type": "Mains", "AC/online": "0", "hid/type": "Battery", "hid/scope": "Device"}, false, true},
		"unplugged laptop with a mouse": {map[string]string{"BAT0/type": "Battery", "BAT0/scope": "System", "hid/type": "Battery", "hid/scope": "Device"}, true, true},
		"no supply info":                {map[string]string{}, false, false},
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
		warn, detail := Describe(c.mode, false, c.battery, c.known)
		if warn != c.warn || !strings.Contains(detail, c.has) {
			t.Errorf("%s: warn %v detail %q", c.name, warn, detail)
		}
	}
}

func TestRefusedOnlyWhenASleepBlockWasAskedForAndCannotBeHeld(t *testing.T) {
	yes := func(_, _ string) bool { return true }
	no := func(_, _ string) bool { return false }
	tool := found("systemd-inhibit")
	cases := map[string]struct {
		got, want bool
	}{
		"not asked for": {Refused(constants.KEEP_AWAKE_NO, "linux", tool, no), false},
		"allowed":       {Refused(constants.KEEP_AWAKE_YES, "linux", tool, yes), false},
		"refused":       {Refused(constants.KEEP_AWAKE_YES, "linux", tool, no), true},
		"tool missing":  {Refused(constants.KEEP_AWAKE_YES, "linux", found(), yes), true},
	}
	for name, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %v want %v", name, c.got, c.want)
		}
	}
	for _, battery := range []bool{false, true} {
		warn, detail := Describe(constants.KEEP_AWAKE_YES, true, battery, true)
		if warn != battery || !strings.Contains(detail, "cannot block sleep") {
			t.Errorf("battery %v: warn %v detail %q", battery, warn, detail)
		}
	}
}
