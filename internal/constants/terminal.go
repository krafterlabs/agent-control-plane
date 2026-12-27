package constants

import (
	"errors"
	"time"
)

const (
	TMUX_HANGUP_WAIT = 2 * time.Second
	TMUX_KILL_WAIT   = time.Second
	TMUX_EXIT_POLL   = 10 * time.Millisecond
)

var ERR_PANE_ALIVE = errors.New("tmux: pane processes survived SIGKILL")
