package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func stubPower(t *testing.T, onBattery bool) {
	t.Helper()
	old := powerOnBattery
	powerOnBattery = func() (bool, bool) { return onBattery, true }
	t.Cleanup(func() { powerOnBattery = old })
}

func TestStateReportsThePowerSource(t *testing.T) {
	h := newHarness(t)
	stubPower(t, true)
	_, out, errs := h.run("state", "--json")
	var st struct {
		Power struct {
			OnBattery bool   `json:"on_battery"`
			KeepAwake string `json:"keep_awake"`
			Warn      bool   `json:"warn"`
		} `json:"power"`
	}
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		t.Fatalf("%v: %q %q", err, out, errs)
	}
	if !st.Power.OnBattery || st.Power.KeepAwake != "ask" || !st.Power.Warn {
		t.Fatalf("power %+v", st.Power)
	}
}

func TestDoctorNamesTheKeepAwakeSetting(t *testing.T) {
	h := newHarness(t)
	stubPower(t, true)
	code, out, _ := h.run("doctor")
	if code != ExitOK || !strings.Contains(out, "keep awake") || !strings.Contains(out, "on battery") {
		t.Fatalf("%d %q", code, out)
	}
}

func TestLaunchWarnsOnBatteryOnlyWhenNotKeptAwake(t *testing.T) {
	h := newHarness(t)
	stubPower(t, true)
	h.run("role", "orchestrator")
	_, _, errs := h.run("launch", "implementer", "--name", "Zero", "--text", "z", "--json")
	if strings.Contains(errs, "on battery") {
		t.Fatalf("--json output is for programs and must carry no hint: %q", errs)
	}
	_, _, errs = h.run("launch", "implementer", "--name", "One", "--text", "a")
	if !strings.Contains(errs, "on battery") {
		t.Fatalf("no battery hint: %q", errs)
	}
	h.run("config", "set", "keep_awake", "yes")
	_, _, errs = h.run("launch", "implementer", "--name", "Two", "--text", "b")
	if strings.Contains(errs, "on battery") {
		t.Fatalf("hint shown although keep_awake is yes: %q", errs)
	}
}
