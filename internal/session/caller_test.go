package session

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
)

type fakeProc struct {
	parent map[int]int
	birth  map[int]string
	cmd    map[int][]string
}

func (f fakeProc) Cmdline(pid int) ([]string, error) { return f.cmd[pid], nil }

func (f fakeProc) Parent(pid int) (int, error) {
	if p, ok := f.parent[pid]; ok {
		return p, nil
	}
	return 0, errors.New("none")
}
func (f fakeProc) Birth(pid int) (string, error) {
	if b, ok := f.birth[pid]; ok {
		return b, nil
	}
	return "", errors.New("gone")
}

func TestExternalEnrollAndCaller(t *testing.T) {
	m, _ := setup(t)
	ctx := context.Background()

	p := fakeProc{parent: map[int]int{300: 200, 200: 100, 100: 1}, birth: map[int]string{200: "200:5000", 100: "100:4000"}}
	if _, err := m.Caller(ctx, p, 300); !errors.Is(err, ErrUnknownCaller) {
		t.Fatalf("unenrolled caller resolved: %v", err)
	}
	s, err := m.EnrollCaller(ctx, p, 300, "orchestrator")
	if err != nil {
		t.Fatal(err)
	}
	got, err := m.Caller(ctx, p, 300)
	if err != nil || got.ID != s.ID {
		t.Fatalf("resolve: %+v %v", got, err)
	}

	recycled := fakeProc{parent: p.parent, birth: map[int]string{200: "200:9999", 100: "100:4001"}}
	if _, err := m.Caller(ctx, recycled, 300); !errors.Is(err, ErrUnknownCaller) {
		t.Fatalf("recycled pid resolved: %v", err)
	}
}

func TestManagedEnrollUsesAttempt(t *testing.T) {
	m, host := setup(t)
	ctx := context.Background()
	h, _ := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "att9"})
	p := fakeProc{parent: map[int]int{300: 200, 200: 1}, birth: map[int]string{200: h.Birth}}
	s, err := m.EnrollCaller(ctx, p, 300, "driver")
	if err != nil || s.ID != "run-att9" || s.Attempt != "att9" {
		t.Fatalf("%+v %v", s, err)
	}
	_ = fmt.Sprint()
}

func TestEnrollSkipsOneShotShells(t *testing.T) {
	m, _ := setup(t)
	ctx := context.Background()

	mk := func(shell int) fakeProc {
		return fakeProc{parent: map[int]int{300: shell, 200: 100, 100: 1, 250: 100},
			birth: map[int]string{200: fmt.Sprintf("200:%d", shell), 250: fmt.Sprintf("250:%d", shell), 100: "100:4000"},
			cmd:   map[int][]string{200: {"bash", "-c", "acp role orchestrator"}, 250: {"/bin/bash", "-lc", "acp launch"}, 100: {"node", "agent.py"}}}
	}
	s, err := m.EnrollCaller(ctx, mk(200), 300, "orchestrator")
	if err != nil || s.Birth != "100:4000" {
		t.Fatalf("bound to %+v %v", s, err)
	}

	got, err := m.Caller(ctx, mk(250), 300)
	if err != nil || got.ID != s.ID {
		t.Fatalf("second call: %+v %v", got, err)
	}
}

func TestTransientShell(t *testing.T) {
	yes := [][]string{{"bash", "-c", "x"}, {"/bin/sh", "-c", "x"}, {"-bash", "-lc", "x"}}
	no := [][]string{{"bash"}, {"bash", "script.sh"}, {"node", "-c", "x"}, {"zsh", "--login"}}
	for _, a := range yes {
		if !transientShell(a) {
			t.Errorf("%v", a)
		}
	}
	for _, a := range no {
		if transientShell(a) {
			t.Errorf("%v", a)
		}
	}
}

func TestManagedWorkerCannotPromoteItself(t *testing.T) {
	m, host := setup(t)
	ctx := context.Background()
	h, _ := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "att7"})
	p := fakeProc{parent: map[int]int{300: 200, 200: 1}, birth: map[int]string{200: h.Birth}}
	if _, err := m.EnrollCaller(ctx, p, 300, "orchestrator"); !errors.Is(err, ErrNotPermitted) {
		t.Fatalf("managed worker became orchestrator: %v", err)
	}
	if _, err := m.EnrollCaller(ctx, p, 300, "driver"); err != nil {
		t.Fatal(err)
	}
}

func TestDeadManagedPaneCannotEnrollOrchestrator(t *testing.T) {
	m, host := setup(t)
	ctx := context.Background()
	h, _ := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "att8"})
	host.Die(h.Locator)
	p := fakeProc{parent: map[int]int{300: 200, 200: 1}, birth: map[int]string{200: h.Birth}}
	if _, err := m.EnrollCaller(ctx, p, 300, "orchestrator"); !errors.Is(err, ErrNotPermitted) {
		t.Fatalf("worker of a dead pane became orchestrator: %v", err)
	}
}

func TestWorkerEnrollingBeforeItsLaunchIsRecordedGetsTheTicketSession(t *testing.T) {
	m, host := setup(t)
	ctx := context.Background()
	err := m.Store.Tx(ctx, func(tx *store.Tx) error {
		tk := task.Ticket{ID: "T7", Receipt: "r7", Brief: task.Brief{Role: "implementer", Text: "x"}}
		if _, _, err := tx.Submit(tk); err != nil {
			return err
		}
		return tx.Reserve("T7", "att7", "custom", "gen", time.Now())
	})
	if err != nil {
		t.Fatal(err)
	}
	h, _ := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "att7"})
	p := fakeProc{parent: map[int]int{300: 200, 200: 1}, birth: map[int]string{200: h.Birth}}
	s, err := m.EnrollCaller(ctx, p, 300, "driver")
	if err != nil || s.ID != "run-T7" {
		t.Fatalf("worker enrolled as %+v (%v); report would be refused for T7", s, err)
	}
	enroll(t, m, "run-T7", "implementer", h)
	if got, err := m.Caller(ctx, p, 300); err != nil || got.ID != "run-T7" {
		t.Fatalf("caller resolved to %+v %v", got, err)
	}
}

func TestOrchestratorIsNotDemotedByASharedAgentProcess(t *testing.T) {
	for _, role := range []string{"worker", "driver"} {
		t.Run(role, func(t *testing.T) {
			m, _ := setup(t)
			ctx := context.Background()
			p := fakeProc{
				parent: map[int]int{300: 200, 310: 210, 200: 100, 210: 100, 100: 1},
				birth:  map[int]string{200: "200:5000", 210: "210:5001", 100: "100:4000"},
				cmd:    map[int][]string{200: {"bash", "-c", "x"}, 210: {"bash", "-c", "y"}, 100: {"claude"}},
			}
			parent, err := m.EnrollCaller(ctx, p, 300, "orchestrator")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := m.EnrollCaller(ctx, p, 310, role); !errors.Is(err, ErrNotPermitted) {
				t.Fatalf("subagent enrolled over its parent: %v", err)
			}
			got, err := m.Caller(ctx, p, 300)
			if err != nil || got.ID != parent.ID || got.Role != "orchestrator" {
				t.Fatalf("parent session: %+v %v", got, err)
			}
			if _, err := m.EnrollCaller(ctx, p, 300, "orchestrator"); err != nil {
				t.Fatalf("orchestrator cannot enroll again: %v", err)
			}
		})
	}
}

func TestExternalWorkerCanBecomeOrchestrator(t *testing.T) {
	m, _ := setup(t)
	ctx := context.Background()
	p := fakeProc{parent: map[int]int{300: 200, 200: 1}, birth: map[int]string{200: "200:5000"}}
	for _, role := range []string{"worker", "worker", "orchestrator"} {
		if s, err := m.EnrollCaller(ctx, p, 300, role); err != nil || s.Role != role {
			t.Fatalf("%s: %+v %v", role, s, err)
		}
	}
}
