package cli

import (
	"acp/internal/constants"
	"errors"
	"testing"

	"acp/internal/config"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/task"
)

type noProc struct{}

func (noProc) Parent(int) (int, error)       { return 0, errors.New("none") }
func (noProc) Birth(int) (string, error)     { return "", constants.ERR_PROC_GONE }
func (noProc) Cmdline(int) ([]string, error) { return nil, errors.New("gone") }

func TestCountRunningSkipsTicketAndEndedSessions(t *testing.T) {
	ts := []task.Ticket{{ID: "t1", Attempt: "att"}}
	ss := []store.Session{{ID: "ext-gone", Birth: "1:1"}, {ID: task.SessionID("t1"), Birth: "2:2"}, {ID: "x", Attempt: "att", Birth: "3:3"}}
	running := []session.Running{{Birth: "1:1"}, {Birth: "9:9"}}
	if got := countRunning(noProc{}, nil, nil, ss, ts, running); got != 1 {
		t.Fatalf("running agents = %d, want only the unenrolled process", got)
	}
}

func TestAgentScannerIsOffUnderTheFakeBackend(t *testing.T) {
	for _, env := range []map[string]string{{"ACP_BACKEND": "fake"}, {"ACP_AGENT_SCAN": "off"}} {
		if agentScanner(func(k string) string { return env[k] }) != nil {
			t.Errorf("scanner enabled with %v", env)
		}
	}
}

func TestUsageReadingsAreOffByDefault(t *testing.T) {
	if got := usageReadings(config.UsageConfig{}); got != nil {
		t.Fatalf("usage read while off: %v", got)
	}
}
