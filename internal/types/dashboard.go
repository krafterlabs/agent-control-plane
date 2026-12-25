package types

import (
	"context"
	"io"
)

type Runner interface {
	Run(ctx context.Context, args ...string) (stdout []byte, stderr string, code int, err error)
	Stream(ctx context.Context, args ...string) (io.ReadCloser, error)
}

type DashConfig struct {
	Port int
	Code string
}

type DashAction struct {
	Action      string `json:"action"`
	Ticket      string `json:"ticket"`
	Text        string `json:"text"`
	Role        string `json:"role"`
	Name        string `json:"name"`
	CWD         string `json:"cwd"`
	Paths       string `json:"paths"`
	ReadOnly    bool   `json:"read_only"`
	Worktree    bool   `json:"worktree"`
	Key         string `json:"key"`
	Value       string `json:"value"`
	Goal        string `json:"goal"`
	Every       string `json:"every"`
	Access      string `json:"access"`
	Description string `json:"description"`
}

type DashboardState struct {
	PID     int    `json:"pid"`
	Port    int    `json:"port"`
	URL     string `json:"url"`
	Build   string `json:"build,omitempty"`
	Birth   string `json:"birth,omitempty"`
	Actions bool   `json:"actions,omitempty"`
}
