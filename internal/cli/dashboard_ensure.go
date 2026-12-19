package cli

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"acp/internal/constants"
	"acp/internal/dashserver"
)

var (
	dashboardDetachedStart func(argv []string) error
	dashboardPidAlive      func(pid int) bool
	dashboardHTTPProbe     func(port int) bool
	dashboardNow           = time.Now
	dashboardSleep         = time.Sleep
	dashboardGetpid        = os.Getpid
	dashboardEnsurePolls   = int(constants.DASHBOARD_ENSURE_POLL_TIMEOUT / constants.DASHBOARD_ENSURE_POLL_INTERVAL)
)

func init() {
	dashboardDetachedStart = dashDefaultDetachedStart
	dashboardPidAlive = dashDefaultPidAlive
	dashboardHTTPProbe = dashDefaultHTTPProbe
}

func dashDefaultDetachedStart(argv []string) error {
	bin, err := dashboardExecutable()
	if err != nil {
		return err
	}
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
	cmd.Env = dashserver.ChildEnv()
	return cmd.Start()
}

func dashDefaultPidAlive(pid int) bool {
	return syscall.Kill(pid, syscall.Signal(0)) == nil
}

func dashDefaultHTTPProbe(port int) bool {
	addr := fmt.Sprintf("http://%s:%d%s", constants.DASHBOARD_WANT_HOST_PREFIX, port, constants.DASHBOARD_ROUTE_INDEX)
	resp, err := http.Get(addr)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func dashEnsure(port int, portSet, open, asJSON bool, io IO) (int, error) {
	statePath, err := dashStateFilePath(io.Getenv)
	if err != nil {
		return ExitError, err
	}
	st, ok, err := dashLoadState(statePath)
	if err != nil {
		return ExitError, err
	}
	if ok && dashboardPidAlive(st.PID) && dashboardHTTPProbe(st.Port) {
		return dashEnsurePrint(st.URL, st.Port, false, open, asJSON, io)
	}
	argv := []string{"dashboard"}
	if portSet {
		argv = append(argv, "--port", strconv.Itoa(port))
	}
	if err := dashboardDetachedStart(argv); err != nil {
		return ExitError, err
	}
	deadline := dashboardNow().Add(constants.DASHBOARD_ENSURE_POLL_TIMEOUT)
	for dashboardNow().Before(deadline) {
		dashboardSleep(constants.DASHBOARD_ENSURE_POLL_INTERVAL)
		st, ok, err = dashLoadState(statePath)
		if err != nil {
			return ExitError, err
		}
		if ok {
			return dashEnsurePrint(st.URL, st.Port, true, open, asJSON, io)
		}
	}
	return ExitError, fmt.Errorf(constants.DASHBOARD_ERR_DID_NOT_START_FMT, port)
}

func dashEnsurePrint(url string, port int, started, open, asJSON bool, io IO) (int, error) {
	if asJSON {
		printJSON(io, map[string]any{"url": url, "port": port, "started": started})
	} else {
		fmt.Fprintln(io.Out, url)
	}
	if open {
		dashboardOpen(url, io)
	}
	return ExitOK, nil
}
