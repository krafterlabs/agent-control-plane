package fake

import (
	"context"
	"errors"
	"testing"

	"acp/internal/terminal"
)

var ctx = context.Background()

func launch(t *testing.T, f *Host, attempt string) terminal.Handle {
	t.Helper()
	h, err := f.Launch(ctx, terminal.LaunchSpec{AttemptID: attempt})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestSendReadAndKillRoundTrip(t *testing.T) {
	f := New()
	h := launch(t, f, "a1")
	if err := f.Send(ctx, h, "hello"); err != nil {
		t.Fatal(err)
	}
	if out, _ := f.Read(ctx, h, 10); out != "hello" {
		t.Fatalf("read %q", out)
	}
	if err := f.Kill(ctx, h); err != nil {
		t.Fatal(err)
	}
	if err := f.Send(ctx, h, "x"); !errors.Is(err, terminal.ErrGone) {
		t.Fatalf("a killed terminal must report gone, got %v", err)
	}
}

func TestReusedAddressIsRefusedNotObeyed(t *testing.T) {
	f := New()
	old := launch(t, f, "a1")
	f.Replace(old.Locator)
	for name, err := range map[string]error{
		"send": f.Send(ctx, old, "x"),
		"kill": f.Kill(ctx, old),
	} {
		if !errors.Is(err, terminal.ErrIdentity) {
			t.Errorf("%s on a reused address: %v, want ErrIdentity", name, err)
		}
	}
	if _, err := f.Read(ctx, old, 1); !errors.Is(err, terminal.ErrIdentity) {
		t.Errorf("read on a reused address: %v", err)
	}
}

func TestInventoryReportsDeathAndCountsLaunches(t *testing.T) {
	f := New()
	h := launch(t, f, "a1")
	launch(t, f, "a2")
	f.Die(h.Locator)
	alive := 0
	obs, _ := f.Inventory(ctx)
	for _, o := range obs {
		if o.Alive {
			alive++
		}
	}
	if len(obs) != 2 || alive != 1 || f.Launches != 2 {
		t.Fatalf("obs=%d alive=%d launches=%d", len(obs), alive, f.Launches)
	}
}

func TestInjectedLaunchFailuresDoNotCreateTerminals(t *testing.T) {
	f := New()
	f.LaunchErr = func(terminal.LaunchSpec) error { return errors.New("boom") }
	if _, err := f.Launch(ctx, terminal.LaunchSpec{}); err == nil {
		t.Fatal("expected the injected error")
	}
	if obs, _ := f.Inventory(ctx); len(obs) != 0 || f.Launches != 0 {
		t.Fatal("a failed launch left a terminal behind")
	}
	f.LaunchErr = nil
	f.UncertainAfterLaunch = true
	if _, err := f.Launch(ctx, terminal.LaunchSpec{AttemptID: "u"}); !errors.Is(err, terminal.ErrUncertain) {
		t.Fatalf("got %v", err)
	}
	if obs, _ := f.Inventory(ctx); len(obs) != 1 {
		t.Fatal("an uncertain launch must still have created the terminal")
	}
}

func TestReuseLocatorIsOneShot(t *testing.T) {
	f := New()
	f.ReuseLocator = "%9"
	if h := launch(t, f, "a"); h.Locator != "%9" {
		t.Fatalf("locator %q", h.Locator)
	}
	if h := launch(t, f, "b"); h.Locator == "%9" {
		t.Fatal("ReuseLocator applied twice")
	}
}
