package terminal

import "context"

type LaunchSpec struct {
	AttemptID string
	Title     string
	CWD       string
	Argv      []string
	Env       []string
}

type Handle struct {
	Locator   string
	Birth     string
	AttemptID string
}

type Observation struct {
	Handle
	Alive bool
}

//go:generate go tool mockgen -destination=terminalmock/host.go -package=terminalmock acp/internal/terminal Host

type Host interface {
	Name() string
	Launch(ctx context.Context, spec LaunchSpec) (Handle, error)

	Inventory(ctx context.Context) ([]Observation, error)

	Read(ctx context.Context, h Handle, lines int) (string, error)

	Send(ctx context.Context, h Handle, text string) error

	Kill(ctx context.Context, h Handle) error
}
