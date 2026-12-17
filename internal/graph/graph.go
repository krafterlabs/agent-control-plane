package graph

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"acp/internal/task"
	"acp/internal/types"
	"acp/internal/utils"
)

func Build(tickets []task.Ticket, ref time.Time) types.Graph {
	byID := make(map[string]task.Ticket, len(tickets))
	for _, t := range tickets {
		byID[t.ID] = t
	}
	memo := make(map[string]int, len(tickets))
	visiting := make(map[string]bool, len(tickets))
	var layerOf func(string) int
	layerOf = func(id string) int {
		if l, ok := memo[id]; ok {
			return l
		}
		if visiting[id] {
			return 0
		}
		visiting[id] = true
		t, ok := byID[id]
		if !ok {
			delete(visiting, id)
			return 0
		}
		best := 0
		for _, d := range t.Deps {
			if _, exists := byID[d.On]; exists {
				if cand := layerOf(d.On) + 1; cand > best {
					best = cand
				}
			}
		}
		delete(visiting, id)
		memo[id] = best
		return best
	}

	rev := map[string][]string{}
	var edges []types.GraphEdge
	for _, t := range tickets {
		for _, d := range t.Deps {
			on, ok := byID[d.On]
			broken := !ok || on.Generation != d.Generation || on.State == task.Failed || on.State == task.Dropped || on.State == task.Stale
			edges = append(edges, types.GraphEdge{From: d.On, To: t.ID, Broken: broken})
			rev[d.On] = append(rev[d.On], t.ID)
		}
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		return edges[i].To < edges[j].To
	})

	nodes := make([]types.GraphNode, 0, len(tickets))
	maxLayer := 0
	for _, t := range tickets {
		layer := layerOf(t.ID)
		if layer > maxLayer {
			maxLayer = layer
		}
		var deps []string
		blocked := t.State == task.Blocked || t.State == task.Uncertain
		for _, d := range t.Deps {
			deps = append(deps, d.On)
			if on, ok := byID[d.On]; !ok || on.State != task.Closed || on.Generation != d.Generation {
				blocked = true
			}
		}
		sort.Strings(deps)
		dependents := append([]string(nil), rev[t.ID]...)
		sort.Strings(dependents)
		var elapsed time.Duration
		if t.ReservedAt > 0 && !ref.IsZero() {
			elapsed = max(ref.Sub(time.UnixMilli(t.ReservedAt)), 0)
		}
		nodes = append(nodes, types.GraphNode{
			ID: t.ID, Name: utils.Safe(t.Brief.Name), Role: utils.Safe(t.Brief.Role), State: string(t.State),
			Provider: utils.Safe(t.Provider), Layer: layer, Blocked: blocked, Elapsed: elapsed,
			Deps: deps, Dependents: dependents,
		})
	}
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Layer != nodes[j].Layer {
			return nodes[i].Layer < nodes[j].Layer
		}
		return nodes[i].ID < nodes[j].ID
	})
	var layers [][]string
	if len(nodes) > 0 {
		layers = make([][]string, maxLayer+1)
		for _, n := range nodes {
			layers[n.Layer] = append(layers[n.Layer], n.ID)
		}
	}
	return types.Graph{Nodes: nodes, Edges: edges, Layers: layers}
}

func RenderText(g types.Graph) string {
	if len(g.Nodes) == 0 {
		return "no tickets\n"
	}
	byID := nodesByID(g)
	var b strings.Builder
	for _, n := range g.Nodes {
		line := fmt.Sprintf("L%d  %-24s %-10s %s", n.Layer, nodeLabel(n), n.State, n.Role)
		if len(n.Deps) > 0 {
			line += "  <- " + depLabels(n.Deps, byID)
		}
		if n.Blocked && len(n.Deps) > 0 {
			line += " (blocked)"
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

func RenderLayers(g types.Graph) string {
	if len(g.Nodes) == 0 {
		return "no tickets\n"
	}
	byID := nodesByID(g)
	var b strings.Builder
	for i, ids := range g.Layers {
		fmt.Fprintf(&b, "Layer %d:\n", i)
		for _, id := range ids {
			n := byID[id]
			line := fmt.Sprintf("  %-24s %-10s %s", nodeLabel(n), n.State, n.Role)
			if len(n.Deps) > 0 {
				line += "  <- " + depLabels(n.Deps, byID)
			}
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}

func RenderMermaid(g types.Graph) string {
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	for _, n := range g.Nodes {
		label := n.ID
		if n.Name != "" {
			label += ": " + n.Name
		}
		label += " (" + n.State + ")"
		label = strings.NewReplacer(`"`, `'`, "\n", " ").Replace(label)
		fmt.Fprintf(&b, "  %s[\"%s\"]\n", mermaidID(n.ID), label)
	}
	for _, e := range g.Edges {
		arrow := "-->"
		if e.Broken {
			arrow = "-.->"
		}
		fmt.Fprintf(&b, "  %s %s %s\n", mermaidID(e.From), arrow, mermaidID(e.To))
	}
	return b.String()
}

func RenderDOT(g types.Graph) string {
	var b strings.Builder
	b.WriteString("digraph acp {\n  rankdir=LR;\n")
	for _, n := range g.Nodes {
		head := n.ID
		if n.Name != "" {
			head += ": " + n.Name
		}
		fmt.Fprintf(&b, "  %s [label=\"%s\\n%s\"];\n", dotQuote(n.ID), dotEscape(head), dotEscape(n.State))
	}
	for _, e := range g.Edges {
		if e.Broken {
			fmt.Fprintf(&b, "  %s -> %s [style=dashed];\n", dotQuote(e.From), dotQuote(e.To))
			continue
		}
		fmt.Fprintf(&b, "  %s -> %s;\n", dotQuote(e.From), dotQuote(e.To))
	}
	b.WriteString("}\n")
	return b.String()
}

func mermaidID(id string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' {
			return r
		}
		return '_'
	}, id)
}

func dotEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", " ").Replace(s)
}

func dotQuote(s string) string { return `"` + dotEscape(s) + `"` }

func nodesByID(g types.Graph) map[string]types.GraphNode {
	byID := make(map[string]types.GraphNode, len(g.Nodes))
	for _, n := range g.Nodes {
		byID[n.ID] = n
	}
	return byID
}

func nodeLabel(n types.GraphNode) string {
	switch {
	case n.Name != "":
		return n.Name
	case n.Role != "":
		return n.Role
	}
	return n.ID
}

func depLabels(ids []string, byID map[string]types.GraphNode) string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if n, ok := byID[id]; ok {
			out = append(out, nodeLabel(n))
		} else {
			out = append(out, id)
		}
	}
	return strings.Join(out, ", ")
}
