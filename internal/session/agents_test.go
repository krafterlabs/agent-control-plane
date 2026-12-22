package session

import (
	"reflect"
	"testing"

	"acp/internal/terminal"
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
				40: {"node", "/opt/bin/gemini"}, 50: {"vim", "claude.txt"}, 90: {"acp", "watch"},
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
