package cli

import (
	"fmt"
	"os/exec"
	"runtime"

	"acp/internal/constants"
	"acp/internal/power"
)

var powerOnBattery = power.OnBattery

func powerJSON(mode string) map[string]any {
	onBattery, known := powerOnBattery()
	warn, detail := power.Describe(mode, powerRefused(mode), onBattery, known)
	return map[string]any{"on_battery": onBattery, "known": known, constants.CONFIG_KEY_KEEP_AWAKE: mode, "warn": warn, "detail": detail}
}

func powerRefused(mode string) bool {
	return power.Refused(mode, runtime.GOOS, exec.LookPath, power.CanInhibit)
}

func powerHint(io IO, mode string) {
	onBattery, known := powerOnBattery()
	if warn, _ := power.Describe(mode, false, onBattery, known); warn {
		fmt.Fprintf(io.Err, constants.POWER_BATTERY_HINT+"\n", mode)
	}
}
