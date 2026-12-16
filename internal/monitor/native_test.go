package monitor

import (
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
)

var t0 = time.Unix(1_700_000_000, 0)

func ev(sub, event, kind string, at time.Duration) store.NativeEvent {
	return store.NativeEvent{Provider: "claude", Parent: "p1", Subagent: sub, Event: event, Kind: kind, TS: t0.Add(at)}
}

func TestConvergence(t *testing.T) {
	events := []store.NativeEvent{
		ev("a", "e1", "start", 0), ev("a", "e2", "stop", time.Second),
		ev("b", "e3", "stop", 0), ev("b", "e4", "start", time.Second),
		ev("c", "e5", "start", 0),
		ev("d", "e6", "start", -time.Hour),
	}
	p := Summarize(events, t0.Add(time.Minute), 10*time.Minute)
	if len(p) != 1 || p[0].Running != 1 || p[0].Done != 2 || p[0].Stale != 1 {
		t.Fatalf("%+v", p)
	}
}

func TestAdvisorKindAndFieldKeepTheirValues(t *testing.T) {
	if constants.NATIVE_KIND_ADVISOR != "advisor" || constants.STATE_FIELD_ADVISOR != "advisor" {
		t.Fatalf("stored kind %q and state field %q must stay advisor", constants.NATIVE_KIND_ADVISOR, constants.STATE_FIELD_ADVISOR)
	}
	if a := Advisor(true, 3, []store.NativeEvent{{Kind: constants.NATIVE_KIND_ADVISOR}}); a.Observed != 1 {
		t.Fatalf("stored kind not counted: %+v", a)
	}
}

func TestEmptyAndAdvisor(t *testing.T) {
	if got := Summarize(nil, t0, time.Minute); len(got) != 0 {
		t.Fatal(got)
	}
	if a := Advisor(false, 0, nil); a.State != "off" {
		t.Error(a)
	}
	if a := Advisor(true, 3, nil); a.State != "configured-unobserved" || a.Budget != 3 {
		t.Error(a)
	}
	if a := Advisor(true, 3, []store.NativeEvent{{Kind: "advisor"}}); a.State != "observed" || a.Observed != 1 {
		t.Error(a)
	}
}
