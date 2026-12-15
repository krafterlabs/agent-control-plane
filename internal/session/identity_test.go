package session

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"acp/internal/store"
	"acp/internal/terminal"
	"acp/internal/terminal/fake"
)

func setup(t *testing.T) (*Manager, *fake.Host) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	h := fake.New()
	return &Manager{Store: st, Host: h}, h
}

func enroll(t *testing.T, m *Manager, id, role string, h terminal.Handle) {
	t.Helper()
	err := m.Store.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.PutSession(store.Session{ID: id, Role: role, Locator: h.Locator, Birth: h.Birth, Attempt: h.AttemptID})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReusedLocatorRefused(t *testing.T) {
	m, host := setup(t)
	ctx := context.Background()
	h, _ := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "att1"})
	enroll(t, m, "s1", "driver", h)
	if err := m.Send(ctx, "s1", "hi"); err != nil {
		t.Fatal(err)
	}
	host.Die(h.Locator)
	host.Replace(h.Locator)
	if err := m.Send(ctx, "s1", "oops"); !errors.Is(err, terminal.ErrIdentity) {
		t.Fatalf("reused pane not refused: %v", err)
	}
	if err := m.Kill(ctx, "s1"); !errors.Is(err, terminal.ErrIdentity) {
		t.Fatalf("kill on reused pane: %v", err)
	}
}

func TestEnrollRequiresVerification(t *testing.T) {
	m, host := setup(t)
	ctx := context.Background()
	h, _ := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "att1"})
	_ = h
	if err := m.Send(ctx, "nope", "x"); !errors.Is(err, ErrNotEnrolled) {
		t.Fatal(err)
	}
}

func TestGone(t *testing.T) {
	m, host := setup(t)
	ctx := context.Background()
	h, _ := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "a"})
	enroll(t, m, "s1", "driver", h)
	host.Die(h.Locator)
	if err := m.Send(ctx, "s1", "x"); !errors.Is(err, terminal.ErrGone) {
		t.Fatal(err)
	}
}
