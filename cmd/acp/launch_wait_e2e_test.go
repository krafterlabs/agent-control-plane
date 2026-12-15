package main

import (
	"strings"
	"testing"
)

func TestLaunchWaitReturnsTheWorkersReportThroughTmux(t *testing.T) {
	r := newRig(t)
	res := r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" launch --wait --timeout 30s implementer --text 'do work' --paths 'a/**'`)
	out := res[1]
	if !strings.HasPrefix(out, "0") || !strings.Contains(out, "reported") || !strings.Contains(out, "report: driver joined via generic path") {
		t.Fatalf("launch --wait: %s", out)
	}
}
