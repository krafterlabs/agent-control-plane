package scheduler

import (
	"testing"

	"acp/internal/config"
)

func TestSkipSummaryLeavesOutProvidersThatAreNotInstalled(t *testing.T) {
	got := skipSummary(config.Explanation{Candidates: []config.Candidate{
		{Profile: "balanced", Skip: "waiting for a free slot"},
		{Profile: "codex", Skip: "cannot launch: codex is not installed"},
	}})
	if got != "waiting for a free slot" {
		t.Errorf("got %q", got)
	}
}
