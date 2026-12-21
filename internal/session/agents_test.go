package session

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"acp/internal/store"
	"acp/internal/terminal"
	"acp/internal/utils"
)

type scanProc struct {
	fakeProc
	pids []int
}

func (s scanProc) Pids() ([]int, error) { return s.pids, nil }

var agentNames = map[string][]string{"claude": {"claude"}, "gemini": {"gemini"}}

func agentProcs(workerBirth string) scanProc {
	return scanProc{
		fakeProc: fakeProc{
			parent: map[int]int{10: 1, 11: 10, 20: 1, 30: 20, 40: 1, 50: 1, 90: 1},
			birth:  map[int]string{10: "10:1", 11: "11:1", 20: workerBirth, 30: "30:1", 40: "40:1", 50: "50:1", 90: "90:1"},
			cmd: map[int][]string{
				10: {"claude"}, 11: {"claude", "helper"}, 20: {"claude"}, 30: {"claude"},
				40: {"node", "/opt/bin/gemini"}, 50: {"vim", "claude.txt"}, 90: {"acp", "tui"},
			},
		},
		pids: []int{10, 11, 20, 30, 40, 50, 90},
	}
}

func TestAgentsListsTopLevelUnmanagedAgentProcesses(t *testing.T) {
	m := &Manager{}
	obs := []terminal.Observation{{Birth: "20:1"}}
	got, err := m.Agents(agentProcs("20:1"), agentNames, obs)
	if err != nil {
		t.Fatal(err)
	}
	want := []Running{{PID: 10, Birth: "10:1", App: "claude"}, {PID: 40, Birth: "40:1", App: "gemini"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestAssignSetsChangesAndRemovesARole(t *testing.T) {
	m, host := setup(t)
	ctx := context.Background()
	h, _ := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "att1"})
	p := agentProcs(h.Birth)
	read := func() []store.Session {
		var out []store.Session
		if err := m.Store.View(ctx, func(tx *store.Tx) (err error) { out, err = tx.Sessions(); return err }); err != nil {
			t.Fatal(err)
		}
		return out
	}
	for _, role := range []string{"orchestrator", "worker", "driver"} {
		if err := m.Assign(ctx, p, 90, agentNames, 10, "10:1", role); err != nil {
			t.Fatal(err)
		}
		want := []store.Session{{ID: "ext-10-1", Role: utils.SessionRole(role), Locator: "pid:10", Birth: "10:1"}}
		if got := read(); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
	if err := m.Assign(ctx, p, 90, agentNames, 10, "10:1", ""); err != nil {
		t.Fatal(err)
	}
	if got := read(); len(got) != 0 {
		t.Fatalf("role not removed: %+v", got)
	}
}

func TestAssignRefuses(t *testing.T) {
	m, host := setup(t)
	ctx := context.Background()
	h, _ := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "att1"})
	p := agentProcs(h.Birth)
	for _, c := range []struct {
		name        string
		self, pid   int
		birth, role string
	}{
		{"a managed worker", 90, 20, h.Birth, "orchestrator"},
		{"a child of a managed worker", 90, 30, "30:1", "orchestrator"},
		{"a dashboard running inside a managed worker", 30, 10, "10:1", "orchestrator"},
		{"a reused pid", 90, 10, "10:999", "driver"},
		{"a process that is not an agent", 90, 50, "50:1", "driver"},
		{"an unknown role", 90, 10, "10:1", "root"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if err := m.Assign(ctx, p, c.self, agentNames, c.pid, c.birth, c.role); !errors.Is(err, ErrNotPermitted) {
				t.Fatalf("err %v, want ErrNotPermitted", err)
			}
		})
	}
}

func TestAssignWritesNothingWhenTheLookupFails(t *testing.T) {
	m, _ := setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := m.Assign(ctx, agentProcs("20:1"), 90, agentNames, 10, "10:1", "driver")
	if err == nil {
		t.Fatal("a failed lookup was treated as success")
	}
	if got := assignLookupError(errors.New("database is locked")); got == nil {
		t.Fatal("a database error must stop the assignment")
	}
	if got := assignLookupError(store.ErrNotFound); got != nil {
		t.Fatalf("a missing session is the normal case: %v", got)
	}
}
