package cli

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strconv"
	"testing"

	"acp/internal/app"
	"acp/internal/proc"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
	"acp/internal/tui"
)

type noProc struct{}

func (noProc) Parent(int) (int, error)       { return 0, errors.New("none") }
func (noProc) Birth(int) (string, error)     { return "", proc.ErrGone }
func (noProc) Cmdline(int) ([]string, error) { return nil, errors.New("gone") }

func TestDashboardSessions(t *testing.T) {
	tickets := []task.Ticket{{ID: "T1", Attempt: "att-1"}, {ID: "T2"}}
	obs := []terminal.Observation{{Handle: terminal.Handle{Locator: "%1", Birth: "7:1", AttemptID: "att-1"}, Alive: true}}
	in := []store.Session{
		{ID: "ext-1", Role: "orchestrator", Locator: "pid:1", Birth: "1:1"},
		{ID: "run-att-1", Role: "driver", Locator: "%1", Birth: "7:1", Attempt: "att-1"},
		{ID: "run-T2", Role: "implementer", Locator: "%2", Birth: "8:1", Attempt: "att-before-rework"},
		{ID: "run-T9", Role: "implementer", Locator: "%9", Birth: "9:1", Attempt: "att-9"},
	}
	want := []tui.Session{
		{ID: "ext-1", Role: "orchestrator", State: "ended"},
		{ID: "run-att-1", Role: "worker", Ticket: "T1", State: "live"},
		{ID: "run-T2", Role: "implementer", Ticket: "T2", State: "ended"},
		{ID: "run-T9", Role: "implementer", State: "ended"},
	}
	if got := dashSessions(noProc{}, obs, nil, in, tickets); !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	got := dashSessions(noProc{}, nil, errors.New("tmux down"), in[:2], tickets)
	if got[0].State != "ended" || got[1].State != "unknown" {
		t.Fatalf("with an unreadable inventory: %+v", got)
	}
}

func TestDashboardSnapshotCarriesSessions(t *testing.T) {
	h := newHarness(t)
	seedWorker(t, h, "T1", "a1", "200:5000")
	birth, err := proc.Birth(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	a, err := app.Open(context.Background(), func(k string) string { return h.env[k] }, app.Options{NoCreate: true})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	err = a.Store.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.PutSession(store.Session{ID: "ext-me", Role: "orchestrator", Locator: "pid:" + strconv.Itoa(os.Getpid()), Birth: birth})
	})
	if err != nil {
		t.Fatal(err)
	}
	snap, err := dashSource{a: a, usage: &usageCache{}, getenv: func(k string) string { return h.env[k] }}.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]tui.Session{}
	for _, s := range snap.Sessions {
		got[s.ID] = s
	}
	if s := got["ext-me"]; s.Role != "orchestrator" || s.State != "live" || s.Ticket != "" {
		t.Errorf("external orchestrator: %+v", s)
	}
	if s := got["run-T1"]; s.Ticket != "T1" {
		t.Errorf("worker session is not linked to its ticket: %+v (all: %+v)", s, snap.Sessions)
	}
}
