package session

import (
	"context"
	"testing"

	"acp/internal/terminal"
)

type scanProc struct {
	fakeProc
	pids []int
}

func (s scanProc) Pids() ([]int, error) { return s.pids, nil }

func TestForeignCountsOnlyUnmanagedProviderProcesses(t *testing.T) {
	m, host := setup(t)
	ctx := context.Background()
	h, _ := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "att1"})
	p := scanProc{
		fakeProc: fakeProc{
			parent: map[int]int{10: 1, 20: 1, 30: 20, 40: 1, 50: 1, 60: 1},
			birth:  map[int]string{10: "10:1", 20: h.Birth, 30: "30:1", 40: "40:1", 50: "50:1", 60: "60:1"},
			cmd: map[int][]string{
				10: {"/usr/local/bin/claude", "--model", "x"},
				20: {"claude"},
				30: {"claude", "--subagent"},
				40: {"node", "/opt/gemini/bin/gemini"},
				50: {"vim", "claude.txt"},
				60: {"/usr/bin/aider"},
			},
		},
		pids: []int{10, 20, 30, 40, 50, 60},
	}
	got, err := m.Foreign(ctx, p, map[string][]string{"claude": {"claude"}, "gemini": {"gemini"}, "aider": {"aider"}})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"claude": 1, "gemini": 1, "aider": 1}
	if len(got) != len(want) || got["claude"] != 1 || got["gemini"] != 1 || got["aider"] != 1 {
		t.Fatalf("foreign %v, want %v", got, want)
	}
}
