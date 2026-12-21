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
	"acp/internal/proc"
	"acp/internal/types"
)

var (
	dashboardDetachedStart func(bin string, argv []string) error
	dashboardPidAlive      func(pid int) bool
	dashboardHTTPProbe     func(port int) bool
	dashboardKill          func(pid int) error
	dashboardNow           = time.Now
	dashboardSleep         = time.Sleep
	dashboardGetpid        = os.Getpid
	dashboardBirth         = proc.Birth
)

func init() {
	dashboardDetachedStart = dashDefaultDetachedStart
	dashboardPidAlive = dashDefaultPidAlive
	dashboardHTTPProbe = dashDefaultHTTPProbe
	dashboardKill = dashDefaultKill
}

func dashDefaultDetachedStart(bin string, argv []string) error {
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

func dashDefaultKill(pid int) error {
	return syscall.Kill(pid, syscall.SIGTERM)
}

func dashDefaultHTTPProbe(port int) bool {
	addr := fmt.Sprintf("http://%s:%d%s", constants.DASHBOARD_WANT_HOST_PREFIX, port, constants.DASHBOARD_ROUTE_INDEX)
	resp, err := (&http.Client{Timeout: constants.DASHBOARD_PROBE_TIMEOUT}).Get(addr)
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
	st, running, err := dashRunning(statePath)
	if err != nil {
		return ExitError, err
	}
	if running && st.Build == dashCurrentBuild() {
		return dashEnsurePrint(st.URL, st.Port, false, open, asJSON, io)
	}
	if running {
		if err := dashStop(st); err != nil {
			return ExitError, err
		}
	}
	bin, err := dashboardExecutable()
	if err != nil {
		return ExitError, err
	}
	st, err = dashStart(statePath, bin, dashArgv(port, portSet), port)
	if err != nil {
		if dashboardHTTPProbe(port) {
			return ExitError, fmt.Errorf(constants.DASHBOARD_ERR_PORT_HELD_FMT, port, port)
		}
		return ExitError, err
	}
	return dashEnsurePrint(st.URL, st.Port, true, open, asJSON, io)
}

func dashRestartAfterSetup(bin string, replaced, asJSON bool, io IO) {
	statePath, err := dashStateFilePath(io.Getenv)
	if err != nil {
		return
	}
	st, running, err := dashRunning(statePath)
	if err != nil || !running || (!replaced && st.Build == dashCurrentBuild()) {
		return
	}
	if err = dashStop(st); err == nil {
		st, err = dashStart(statePath, bin, dashArgv(st.Port, true), st.Port)
	}
	if err != nil {
		fmt.Fprintf(io.Err, constants.DASHBOARD_WARN_RESTART_FMT+"\n", err)
		return
	}
	if !asJSON {
		fmt.Fprintf(io.Out, constants.DASHBOARD_RESTARTED_FMT+"\n", st.URL)
	}
}

func dashRunning(statePath string) (types.DashboardState, bool, error) {
	st, ok, err := dashLoadState(statePath)
	if err != nil || !ok {
		return st, false, err
	}
	return st, dashboardPidAlive(st.PID) && dashboardHTTPProbe(st.Port), nil
}

func dashArgv(port int, portSet bool) []string {
	if !portSet {
		return []string{"dashboard"}
	}
	return []string{"dashboard", "--port", strconv.Itoa(port)}
}

func dashStop(st types.DashboardState) error {
	pid := st.PID
	if birth, err := dashboardBirth(pid); err != nil || birth != st.Birth {
		return fmt.Errorf(constants.DASHBOARD_ERR_PORT_HELD_FMT, st.Port, st.Port)
	}
	if err := dashboardKill(pid); err != nil && dashboardPidAlive(pid) {
		return err
	}
	deadline := dashboardNow().Add(constants.DASHBOARD_STOP_TIMEOUT)
	for dashboardPidAlive(pid) {
		if !dashboardNow().Before(deadline) {
			return fmt.Errorf(constants.DASHBOARD_ERR_DID_NOT_STOP_FMT, pid, pid)
		}
		dashboardSleep(constants.DASHBOARD_ENSURE_POLL_INTERVAL)
	}
	return nil
}

func dashStart(statePath, bin string, argv []string, port int) (types.DashboardState, error) {
	if err := os.Remove(statePath); err != nil && !os.IsNotExist(err) {
		return types.DashboardState{}, err
	}
	if err := dashboardDetachedStart(bin, argv); err != nil {
		return types.DashboardState{}, err
	}
	deadline := dashboardNow().Add(constants.DASHBOARD_ENSURE_POLL_TIMEOUT)
	for dashboardNow().Before(deadline) {
		dashboardSleep(constants.DASHBOARD_ENSURE_POLL_INTERVAL)
		st, ok, err := dashLoadState(statePath)
		if err != nil {
			return types.DashboardState{}, err
		}
		if ok {
			return st, nil
		}
	}
	return types.DashboardState{}, fmt.Errorf(constants.DASHBOARD_ERR_DID_NOT_START_FMT, port)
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
