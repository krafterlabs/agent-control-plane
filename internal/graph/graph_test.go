package graph

import (
	"strings"
	"testing"
	"time"

	"acp/internal/task"
	"acp/internal/types"
)

func TestBuildAndRenderers(t *testing.T) {
	ref := time.Unix(1_700_000_100, 0)
	ts := []task.Ticket{
		{ID: "T1", State: task.Closed, Generation: 1, Brief: task.Brief{Role: "explorer", Name: "Scan"}, ReservedAt: ref.Add(-30 * time.Second).UnixMilli()},
		{ID: "T2", State: task.Running, Generation: 1, Brief: task.Brief{Role: "implementer", Name: "Build"}, Deps: []task.Dep{{On: "T1", Generation: 1}}, ReservedAt: ref.Add(-10 * time.Second).UnixMilli()},
		{ID: "T3", State: task.Queued, Generation: 1, Brief: task.Brief{Role: "reviewer", Name: "Review"}, Deps: []task.Dep{{On: "T2", Generation: 1}}},
	}
	g := Build(ts, ref)
	if len(g.Nodes) != 3 || len(g.Edges) != 2 || len(g.Layers) != 3 {
		t.Fatalf("unexpected graph shape: %+v", g)
	}
	if g.Nodes[0].ID != "T1" || g.Nodes[1].ID != "T2" || g.Nodes[2].ID != "T3" {
		t.Fatalf("unexpected node order: %+v", g.Nodes)
	}
	if g.Nodes[1].Blocked || !g.Nodes[2].Blocked {
		t.Fatalf("blocked flags wrong: T2=%v T3=%v", g.Nodes[1].Blocked, g.Nodes[2].Blocked)
	}
	if txt := RenderText(g); !strings.Contains(txt, "L2  ") || strings.Contains(txt, "T3") || !strings.Contains(txt, "<- ") {
		t.Fatalf("text:\n%s", txt)
	}
	if lay := RenderLayers(g); !strings.Contains(lay, "Layer 0:") || !strings.Contains(lay, "Layer 2:") {
		t.Fatalf("layers:\n%s", lay)
	}
	if mmd := RenderMermaid(g); !strings.Contains(mmd, "flowchart LR") || !strings.Contains(mmd, "T1 --> T2") {
		t.Fatalf("mermaid:\n%s", mmd)
	}
	if dot := RenderDOT(g); !strings.Contains(dot, "digraph acp") || !strings.Contains(dot, `"T2" -> "T3"`) {
		t.Fatalf("dot:\n%s", dot)
	}
	if empty := RenderText(Build(nil, ref)); !strings.Contains(empty, "no tickets") {
		t.Fatalf("empty: %q", empty)
	}
}

func TestBuildStripsControlCharactersFromLabels(t *testing.T) {
	g := Build([]task.Ticket{{ID: "T1", Brief: task.Brief{Name: "a\x1b[31mred", Role: "r\x07"}, State: task.Running, Provider: "p\x1b"}}, time.Time{})
	n := g.Nodes[0]
	if strings.ContainsAny(n.Name+n.Role+n.Provider, "\x1b\x07") {
		t.Fatalf("control characters survived: %+v", n)
	}
}

func TestRenderDOTEscapesOnce(t *testing.T) {
	dot := RenderDOT(types.Graph{Nodes: []types.GraphNode{{ID: "T1", Name: `say "hi" \o/`, State: "running"}}})
	want := `"T1" [label="T1: say \"hi\" \\o/\nrunning"];`
	if !strings.Contains(dot, want) {
		t.Fatalf("dot label wrong:\n%s\nwant %s", dot, want)
	}
}
