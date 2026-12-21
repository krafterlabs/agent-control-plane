package session

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"acp/internal/terminal"
)

type inventoryHost struct {
	terminal.Host
	obs []terminal.Observation
	err error
}

func (h inventoryHost) Inventory(context.Context) ([]terminal.Observation, error) {
	return h.obs, h.err
}

func TestRefuseManaged(t *testing.T) {
	pane := []terminal.Observation{{Birth: "20:1"}}
	proc := fakeProc{
		parent: map[int]int{30: 20, 20: 1, 11: 10, 10: 1, 41: 40, 40: 1, 51: 50, 50: 1},
		birth:  map[int]string{20: "20:1", 30: "30:1", 10: "10:1", 50: "50:1"},
		cmd:    map[int][]string{10: {"bash"}, 50: {"/usr/bin/tmux", "-L", "acp"}},
	}
	cases := []struct {
		name    string
		host    inventoryHost
		pid     int
		refused bool
	}{
		{"child of a pane", inventoryHost{obs: pane}, 30, true},
		{"the pane itself", inventoryHost{obs: pane}, 20, true},
		{"outside every pane", inventoryHost{obs: pane}, 11, false},
		{"unreadable ancestor", inventoryHost{obs: pane}, 41, true},
		{"no panes", inventoryHost{}, 41, false},
		{"tmux not installed", inventoryHost{err: exec.ErrNotFound}, 30, false},
		{"inventory fails outside tmux", inventoryHost{err: errors.New("boom")}, 11, false},
		{"inventory fails under tmux", inventoryHost{err: errors.New("boom")}, 51, true},
	}
	for _, c := range cases {
		m := &Manager{Host: c.host}
		err := m.RefuseManaged(context.Background(), proc, c.pid)
		if errors.Is(err, ErrNotPermitted) != c.refused || (!c.refused && err != nil) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}
