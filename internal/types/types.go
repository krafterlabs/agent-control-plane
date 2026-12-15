package types

import "time"

type EnvFunc func(string) string

type Activity struct {
	State     string    `json:"state"`
	Source    string    `json:"source,omitempty"`
	Heuristic bool      `json:"heuristic"`
	Since     time.Time `json:"since,omitzero"`
}
