package graph

import "time"

type Node struct {
	ID         string        `json:"id"`
	Name       string        `json:"name,omitempty"`
	Role       string        `json:"role"`
	State      string        `json:"state"`
	Provider   string        `json:"provider,omitempty"`
	Layer      int           `json:"layer"`
	Blocked    bool          `json:"blocked,omitempty"`
	Elapsed    time.Duration `json:"elapsed_ns,omitempty"`
	Deps       []string      `json:"deps,omitempty"`
	Dependents []string      `json:"dependents,omitempty"`
}

type Edge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Broken bool   `json:"broken,omitempty"`
}

type Graph struct {
	Nodes  []Node     `json:"nodes"`
	Edges  []Edge     `json:"edges"`
	Layers [][]string `json:"layers"`
}
