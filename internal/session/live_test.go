package session

import (
	"acp/internal/constants"
	"errors"
	"fmt"
	"testing"

	"acp/internal/store"
	"acp/internal/terminal"
)

type birthProc struct {
	fakeProc
	births map[int]string
	errs   map[int]error
}

func (b birthProc) Birth(pid int) (string, error) {
	if err, ok := b.errs[pid]; ok {
		return "", err
	}
	if birth, ok := b.births[pid]; ok {
		return birth, nil
	}
	return "", fmt.Errorf("pid %d: %w", pid, constants.ERR_PROC_GONE)
}

func TestLiveness(t *testing.T) {
	p := birthProc{births: map[int]string{42: "42:100"}, errs: map[int]error{44: errors.New("malformed process record")}}
	obs := []terminal.Observation{
		{Handle: terminal.Handle{Locator: "%1", Birth: "7:1", AttemptID: "att-1"}, Alive: true},
		{Handle: terminal.Handle{Locator: "%2", Birth: "8:1", AttemptID: "att-2"}},
	}
	down := errors.New("tmux unreachable")
	for _, c := range []struct {
		name string
		err  error
		s    store.Session
		want string
	}{
		{"external process still running", nil, store.Session{Locator: "pid:42", Birth: "42:100"}, "live"},
		{"external pid recycled", nil, store.Session{Locator: "pid:42", Birth: "42:99"}, "ended"},
		{"external process gone", nil, store.Session{Locator: "pid:43", Birth: "43:100"}, "ended"},
		{"external lookup failed for another reason", nil, store.Session{Locator: "pid:44", Birth: "44:100"}, "unknown"},
		{"external does not need the terminal host", down, store.Session{Locator: "pid:42", Birth: "42:100"}, "live"},
		{"malformed pid locator", nil, store.Session{Locator: "pid:x", Birth: "42:100"}, "ended"},
		{"managed pane alive", nil, store.Session{Locator: "%1", Birth: "7:1", Attempt: "att-1"}, "live"},
		{"managed pane belongs to another attempt", nil, store.Session{Locator: "%1", Birth: "7:1", Attempt: "att-old"}, "ended"},
		{"managed session without an attempt", nil, store.Session{Locator: "%1", Birth: "7:1"}, "ended"},
		{"managed pane dead", nil, store.Session{Locator: "%2", Birth: "8:1", Attempt: "att-2"}, "ended"},
		{"managed locator reused by another process", nil, store.Session{Locator: "%1", Birth: "9:1", Attempt: "att-1"}, "ended"},
		{"managed pane gone", nil, store.Session{Locator: "%3", Birth: "10:1", Attempt: "att-3"}, "ended"},
		{"managed with unreadable inventory", down, store.Session{Locator: "%1", Birth: "7:1", Attempt: "att-1"}, "unknown"},
	} {
		if got := Liveness(p, obs, c.err, c.s); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}
