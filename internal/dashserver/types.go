package dashserver

import (
	"context"
	"io"
	"os/exec"
	"sync"
	"time"

	"acp/internal/types"
)

type execRunner struct {
	bin string
}

type streamProc struct {
	io.ReadCloser
	cmd *exec.Cmd
}

type watchHub struct {
	run          types.Runner
	restartDelay time.Duration
	mu           sync.Mutex
	tabs         map[chan string]bool
	backlog      []string
	cancel       context.CancelFunc
	done         chan struct{}
}
