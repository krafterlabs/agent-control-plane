package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"acp/internal/types"
)

func TestGraphCommand(t *testing.T) {
	h := newHarness(t)
	if code, out, errs := h.run("graph"); code != ExitOK || errs != "" || !strings.Contains(out, "no tickets") {
		t.Fatalf("empty graph: %d %q %q", code, out, errs)
	}
	if code, _, _ := h.run("graph", "--mermaid", "--dot"); code != ExitUsage {
		t.Fatalf("expected mutually exclusive error: %d", code)
	}
	if code, _, _ := h.run("graph", "extra"); code != ExitUsage {
		t.Fatalf("expected extra arg error: %d", code)
	}
	h.run("role", "orchestrator")
	_, out1, _ := h.run("launch", "implementer", "--name", "First", "--text", "a", "--json")
	var r1 struct {
		Ticket string `json:"ticket"`
	}
	json.Unmarshal([]byte(out1), &r1)
	h.run("launch", "code-reviewer", "--name", "Second", "--after", r1.Ticket, "--text", "b", "--json")

	if code, out, _ := h.run("graph"); code != ExitOK || !strings.Contains(out, "first") || strings.Contains(out, r1.Ticket) {
		t.Fatalf("text graph: %d %q", code, out)
	}
	if code, out, _ := h.run("graph", "--layers"); code != ExitOK || !strings.Contains(out, "Layer 0:") || !strings.Contains(out, "Layer 1:") {
		t.Fatalf("layers graph: %d %q", code, out)
	}
	if code, out, _ := h.run("graph", "--mermaid"); code != ExitOK || !strings.Contains(out, "flowchart LR") || !strings.Contains(out, "-->") {
		t.Fatalf("mermaid graph: %d %q", code, out)
	}
	if code, out, _ := h.run("graph", "--dot"); code != ExitOK || !strings.Contains(out, "digraph acp") || !strings.Contains(out, "->") {
		t.Fatalf("dot graph: %d %q", code, out)
	}
	if code, out, _ := h.run("graph", "--json"); code != ExitOK {
		t.Fatalf("json graph: %d", code)
	} else {
		var g types.Graph
		if err := json.Unmarshal([]byte(out), &g); err != nil || len(g.Nodes) != 2 || len(g.Edges) != 1 {
			t.Fatalf("bad graph json: %v %+v", err, g)
		}
	}
}
