package dashserver

import (
	"io"
	"os/exec"
)

type execRunner struct {
	bin string
}

type streamProc struct {
	io.ReadCloser
	cmd *exec.Cmd
}
