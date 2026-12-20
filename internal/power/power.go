package power

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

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
			prefix = []string{p, "--what=idle:sleep", "--who=acp", "--why=" + constants.POWER_INHIBIT_WHY, "--"}
		}
	}
	if prefix == nil {
		return argv
	}
	return append(prefix, argv...)
}

func Describe(mode string, onBattery, known bool) (bool, string) {
	switch {
	case !known:
		return false, fmt.Sprintf("power source unknown; keep_awake %s", mode)
	case onBattery && mode == constants.KEEP_AWAKE_YES:
		return false, "on battery; workers are kept awake while they run"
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
		kind := readTrim(filepath.Join(dir, e.Name(), "type"))
		switch kind {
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
