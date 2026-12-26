package types

import "time"

type Activity struct {
	State     string    `json:"state"`
	Source    string    `json:"source,omitempty"`
	Heuristic bool      `json:"heuristic"`
	Since     time.Time `json:"since,omitzero"`
	Tool      string    `json:"tool,omitempty"`
}

type Agent struct {
	Birth    string    `json:"-"`
	Provider string    `json:"provider"`
	Folder   string    `json:"folder,omitempty"`
	State    string    `json:"state"`
	Tool     string    `json:"tool,omitempty"`
	Since    time.Time `json:"since,omitzero"`
}
