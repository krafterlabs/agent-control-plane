package dashproc

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"time"

	"acp/internal/constants"
	"acp/internal/proc"
	"acp/internal/utils"
)

var (
	DetachedStart = startDetached
	PidAlive      = alive
	HTTPProbe     = probe
	Kill          = terminate
	Now           = time.Now
	Sleep         = time.Sleep
	Birth         = proc.Birth
)

func startDetached(bin string, argv []string) error {
	cmd := exec.Command(bin, argv...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer devNull.Close()
	cmd.Stdin = devNull
	cmd.Stdout = devNull
	cmd.Stderr = devNull
	cmd.Env = utils.ChildEnv()
	return cmd.Start()
}

func alive(pid int) bool {
	return syscall.Kill(pid, syscall.Signal(0)) == nil
}

func terminate(pid int) error {
	return syscall.Kill(pid, syscall.SIGTERM)
}

func probe(port int) bool {
	addr := fmt.Sprintf("http://%s:%d%s", constants.DASHBOARD_WANT_HOST_PREFIX, port, constants.DASHBOARD_ROUTE_INDEX)
	resp, err := (&http.Client{Timeout: constants.DASHBOARD_PROBE_TIMEOUT}).Get(addr)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
