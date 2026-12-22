package fake

import (
	"acp/internal/terminal"
	"sync"
)

type Host struct {
	mu       sync.Mutex
	n        int
	panes    map[string]*pane
	Launches int

	LaunchErr func(spec terminal.LaunchSpec) error

	ReuseLocator string

	UncertainAfterLaunch bool

	KillErr error
}

type pane struct {
	h      terminal.Handle
	alive  bool
	output string
}
