package power

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"acp/internal/constants"
)

func KeepAwakeArgv(mode, goos string, lookPath func(string) (string, error), argv []string) []string {
	if mode != constants.KEEP_AWAKE_YES {
		return argv
	}
	var prefix []string
	switch goos {
	case "darwin":
		if p, err := lookPath(constants.POWER_CAFFEINATE); err == nil {
			prefix = []string{p, "-i", "--"}
		}
	case "linux":
		if p, err := lookPath(constants.POWER_SYSTEMD_INHIBIT); err == nil {
			prefix = []string{
				constants.POWER_SHELL, "-c", constants.POWER_INHIBIT_SCRIPT, constants.POWER_SHELL_NAME,
				strconv.Itoa(int(constants.POWER_PROBE_TIMEOUT.Seconds())),
				strings.Join(constants.POWER_INHIBIT_WHATS, " "), p, constants.POWER_INHIBIT_WHY,
			}
		}
	}
	if prefix == nil {
		return argv
	}
	return append(prefix, argv...)
}

func CanInhibit(path, what string) bool {
	probe, _ := probes.LoadOrStore([2]string{path, what}, sync.OnceValue(func() bool { return runProbe(path, what) }))
	return probe.(func() bool)()
}

func Refused(mode, goos string, lookPath func(string) (string, error), allowed func(path, what string) bool) bool {
	if mode != constants.KEEP_AWAKE_YES {
		return false
	}
	if goos != "linux" {
		return len(KeepAwakeArgv(mode, goos, lookPath, []string{""})) == 1
	}
	p, err := lookPath(constants.POWER_SYSTEMD_INHIBIT)
	return err != nil || !slices.ContainsFunc(constants.POWER_INHIBIT_WHATS, func(what string) bool { return allowed(p, what) })
}

func Describe(mode string, refused, onBattery, known bool) (bool, string) {
	switch {
	case refused:
		return onBattery, constants.POWER_REFUSED
	case !known:
		return false, fmt.Sprintf("power source unknown; keep_awake %s", mode)
	case onBattery && mode == constants.KEEP_AWAKE_YES:
		return false, "on battery; workers are kept awake while they run, if their session may block sleep"
	case onBattery:
		return true, fmt.Sprintf("on battery with keep_awake %s: sleep pauses workers and a dead battery ends them (acp config set keep_awake yes)", mode)
	}
	return false, fmt.Sprintf("on AC power; keep_awake %s", mode)
}

func OnBattery() (onBattery, known bool) {
	switch runtime.GOOS {
	case "darwin":
		out, err := exec.Command(constants.POWER_PMSET, "-g", "batt").Output()
		if err != nil {
			return false, false
		}
		return parsePmset(string(out))
	case "linux":
		return readSysfs(constants.POWER_SUPPLY_DIR)
	}
	return false, false
}

var probes sync.Map

func runProbe(path, what string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), constants.POWER_PROBE_TIMEOUT)
	defer cancel()
	return exec.CommandContext(ctx, path, append(inhibitArgv(path, what)[1:], "true")...).Run() == nil
}

func inhibitArgv(path, what string) []string {
	return []string{path, "--no-ask-password", "--what=" + what, "--who=acp", "--why=" + constants.POWER_INHIBIT_WHY}
}

func parsePmset(out string) (bool, bool) {
	first, _, _ := strings.Cut(out, "\n")
	if !strings.HasPrefix(first, "Now drawing from") {
		return false, false
	}
	return strings.Contains(first, constants.POWER_PMSET_BATTERY), true
}

func readSysfs(dir string) (bool, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		return false, false
	}
	battery, mainsOnline := false, false
	for _, e := range entries {
		if readTrim(filepath.Join(dir, e.Name(), "scope")) == "Device" {
			continue
		}
		switch readTrim(filepath.Join(dir, e.Name(), "type")) {
		case "Battery":
			battery = true
		case "Mains", "USB":
			if readTrim(filepath.Join(dir, e.Name(), "online")) == "1" {
				mainsOnline = true
			}
		}
	}
	return battery && !mainsOnline, true
}

func readTrim(p string) string {
	b, _ := os.ReadFile(p)
	return strings.TrimSpace(string(b))
}
