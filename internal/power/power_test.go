package power

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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
	wrapped := append([]string{"/bin/sh", "-c", constants.POWER_INHIBIT_SCRIPT, "acp-keep-awake", "5", "idle:sleep idle", "/usr/bin/systemd-inhibit", constants.POWER_INHIBIT_WHY}, argv...)
	cases := []struct {
		name, mode, goos string
		look             func(string) (string, error)
		want             []string
	}{
		{"off", constants.KEEP_AWAKE_NO, "darwin", found("caffeinate"), argv},
		{"not answered", constants.KEEP_AWAKE_ASK, "darwin", found("caffeinate"), argv},
		{"macOS", constants.KEEP_AWAKE_YES, "darwin", found("caffeinate"), append([]string{"/usr/bin/caffeinate", "-i", "--"}, argv...)},
		{"linux decides in the pane", constants.KEEP_AWAKE_YES, "linux", found("systemd-inhibit"), wrapped},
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

func TestPaneBlocksSleepOnlyAsFarAsItsOwnSessionMay(t *testing.T) {
	cases := map[string]struct {
		allows, want string
		noTimeout    bool
	}{
		"both":            {allows: "idle:sleep|idle", want: "--what=idle:sleep"},
		"idle only":       {allows: "idle", want: "--what=idle"},
		"nothing":         {allows: "none"},
		"timeout missing": {allows: "idle:sleep|idle", noTimeout: true},
	}
	worker := []string{"/bin/sh", "-c", `printf '[%s]' "$@"; exit 7`, "worker", "two words", `q"'`, "$(echo no)"}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			held, tool := filepath.Join(dir, "held"), filepath.Join(dir, "systemd-inhibit")
			stub := `#!/bin/sh
what=${2#--what=}
case "|` + c.allows + `|" in *"|$what|"*) ;; *) echo 'Access denied' >&2; exit 1 ;; esac
while [ "$#" -gt 0 ] && [ "$1" != -- ] && [ "$1" != true ]; do shift; done
[ "$1" = true ] && exit 0
shift
echo "--what=$what" >'` + held + `'
exec "$@"
`
			if err := os.WriteFile(tool, []byte(stub), 0o755); err != nil {
				t.Fatal(err)
			}
			if !c.noTimeout {
				if err := os.WriteFile(filepath.Join(dir, "timeout"), []byte("#!/bin/sh\nshift\nexec \"$@\"\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", dir)
			look := func(string) (string, error) { return tool, nil }
			argv := KeepAwakeArgv(constants.KEEP_AWAKE_YES, "linux", look, worker)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			out, err := exec.CommandContext(ctx, argv[0], argv[1:]...).CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 7 || string(out) != `[two words][q"'][$(echo no)]` {
				t.Fatalf("out %q err %v", out, err)
			}
			got, _ := os.ReadFile(held)
			if strings.TrimSpace(string(got)) != c.want {
				t.Fatalf("held %q want %q", got, c.want)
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
