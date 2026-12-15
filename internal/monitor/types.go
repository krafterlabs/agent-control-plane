package monitor

import "time"

type SubState string

type Sub struct {
	ID    string    `json:"id"`
	State SubState  `json:"state"`
	Since time.Time `json:"since"`
}

type Parent struct {
	Provider   string `json:"provider"`
	Parent     string `json:"parent"`
	ACPSession string `json:"acp_session,omitempty"`
	Subs       []Sub  `json:"subagents"`
	Running    int    `json:"running"`
	Done       int    `json:"done"`
	Stale      int    `json:"stale"`
	Source     string `json:"source"`
}

type AdvisorStatus struct {
	State    string `json:"state"`
	Observed int    `json:"observed_calls"`
	Budget   int    `json:"budget_per_task"`
	Source   string `json:"source"`
}
