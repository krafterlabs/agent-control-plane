package terminaltest

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"acp/internal/terminal"
)

func Contract(t *testing.T, host terminal.Host, argv []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	h, err := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "contract-1", CWD: t.TempDir(), Argv: argv})
	if err != nil {
		t.Fatalf("launch: %v", err)
	}
	if !observed(ctx, host, h, true) {
		t.Fatalf("a launched terminal is not in the inventory with its birth: %+v", h)
	}
	if err := host.Send(ctx, h, "-contract-text-41"); err != nil {
		t.Fatalf("send: %v", err)
	}
	if out := readUntil(ctx, host, h, "-contract-text-41"); !strings.Contains(out, "-contract-text-41") {
		t.Fatalf("sent text never appeared: %q", out)
	}
	forged := h
	forged.Birth = "forged-birth"
	if err := host.Send(ctx, forged, "x"); !errors.Is(err, terminal.ErrIdentity) {
		t.Fatalf("send to a reused locator: %v, want ErrIdentity", err)
	}
	if err := host.Kill(ctx, h); err != nil {
		t.Fatalf("kill: %v", err)
	}
	if observed(ctx, host, h, true) {
		t.Fatal("a killed terminal is still alive in the inventory")
	}
	if err := host.Send(ctx, h, "x"); !errors.Is(err, terminal.ErrGone) {
		t.Fatalf("send to a killed terminal: %v, want ErrGone", err)
	}
}

func observed(ctx context.Context, host terminal.Host, h terminal.Handle, alive bool) bool {
	obs, err := host.Inventory(ctx)
	if err != nil {
		return false
	}
	for _, o := range obs {
		if o.Locator == h.Locator && o.Birth == h.Birth && o.AttemptID == h.AttemptID && o.Alive == alive {
			return true
		}
	}
	return false
}

func readUntil(ctx context.Context, host terminal.Host, h terminal.Handle, want string) string {
	var out string
	for i := 0; i < 40; i++ {
		out, _ = host.Read(ctx, h, 20)
		if strings.Contains(out, want) {
			return out
		}
		time.Sleep(50 * time.Millisecond)
	}
	return out
}
