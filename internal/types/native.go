package types

import "time"

type NativeSubState string

type NativeSub struct {
	ID    string         `json:"id"`
	State NativeSubState `json:"state"`
	Since time.Time      `json:"since"`
}

type NativeParent struct {
	Provider   string      `json:"provider"`
	Parent     string      `json:"parent"`
	ACPSession string      `json:"acp_session,omitempty"`
	Subs       []NativeSub `json:"subagents"`
	Running    int         `json:"running"`
	Done       int         `json:"done"`
	Stale      int         `json:"stale"`
	Source     string      `json:"source"`
}

type NativeAdvisor struct {
	State    string `json:"state"`
	Observed int    `json:"observed_calls"`
	Budget   int    `json:"budget_per_task"`
	Source   string `json:"source"`
}
