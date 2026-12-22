package cli

import (
	"errors"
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
	"acp/internal/utils"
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
	unlock, err := dashLock(statePath)
	if err != nil {
		return ExitError, err
	}
	defer unlock()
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

func dashStopRecorded(io IO) (int, error) {
	statePath, err := dashStateFilePath(io.Getenv)
	if err != nil {
		return ExitError, err
	}
	if _, ok, err := dashLoadState(statePath); err != nil || !ok {
		return ExitOK, err
	}
	unlock, err := dashLock(statePath)
	if err != nil {
		return ExitError, err
	}
	defer unlock()
	st, ok, err := dashLoadState(statePath)
	if err != nil || !ok || !dashboardPidAlive(st.PID) {
		return ExitOK, err
	}
	birth, err := dashboardBirth(st.PID)
	if st.Birth == "" || err != nil {
		if dashboardHTTPProbe(st.Port) {
			return ExitError, fmt.Errorf(constants.DASHBOARD_ERR_PORT_HELD_FMT, st.Port, st.Port)
		}
		return ExitOK, nil
	}
	if birth != st.Birth {
		return ExitOK, nil
	}
	if err := dashStop(st); err != nil {
		return ExitError, err
	}
	dashDropStateIfMine(statePath, st.PID)
	fmt.Fprintln(io.Out, constants.DASHBOARD_STOPPED)
	return ExitOK, nil
}

func dashRestartAfterSetup(bin string, replaced, asJSON bool, io IO) {
	statePath, err := dashStateFilePath(io.Getenv)
	if err != nil {
		return
	}
	if _, ok, err := dashLoadState(statePath); err == nil && !ok {
		return
	}
	unlock, err := dashLock(statePath)
	if err != nil {
		fmt.Fprintf(io.Err, constants.DASHBOARD_WARN_RESTART_FMT+"\n", err)
		return
	}
	defer unlock()
	st, running, err := dashRunning(statePath)
	if err == nil {
		if !running || (!replaced && st.Build == dashCurrentBuild()) {
			return
		}
		if err = dashStop(st); err == nil {
			st, err = dashStart(statePath, bin, dashArgv(st.Port, true), st.Port)
		}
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
	if err != nil || !ok || !dashboardPidAlive(st.PID) {
		return st, false, err
	}
	birth, err := dashboardBirth(st.PID)
	if st.Birth == "" || err != nil {
		if dashboardHTTPProbe(st.Port) {
			return st, false, fmt.Errorf(constants.DASHBOARD_ERR_PORT_HELD_FMT, st.Port, st.Port)
		}
		return st, false, nil
	}
	if birth != st.Birth {
		return st, false, nil
	}
	if st.Build != dashCurrentBuild() {
		return st, true, nil
	}
	answered, err := dashPoll(constants.DASHBOARD_ENSURE_POLL_TIMEOUT, func() (bool, error) { return dashboardHTTPProbe(st.Port), nil })
	if err == nil && !answered {
		err = fmt.Errorf(constants.DASHBOARD_ERR_NOT_ANSWERING_FMT, st.PID, st.Port, st.PID)
	}
	return st, answered, err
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
	stopped, err := dashPoll(constants.DASHBOARD_STOP_TIMEOUT, func() (bool, error) { return !dashboardPidAlive(pid), nil })
	if err == nil && !stopped {
		err = fmt.Errorf(constants.DASHBOARD_ERR_DID_NOT_STOP_FMT, pid, pid)
	}
	return err
}

func dashStart(statePath, bin string, argv []string, port int) (types.DashboardState, error) {
	if err := os.Remove(statePath); err != nil && !os.IsNotExist(err) {
		return types.DashboardState{}, err
	}
	if err := dashboardDetachedStart(bin, argv); err != nil {
		return types.DashboardState{}, err
	}
	var st types.DashboardState
	started, err := dashPoll(constants.DASHBOARD_ENSURE_POLL_TIMEOUT, func() (ok bool, err error) {
		st, ok, err = dashLoadState(statePath)
		return ok, err
	})
	if err == nil && !started {
		err = fmt.Errorf(constants.DASHBOARD_ERR_DID_NOT_START_FMT, port)
	}
	return st, err
}

func dashLock(statePath string) (unlock func(), err error) {
	locked, err := dashPoll(constants.DASHBOARD_LOCK_TIMEOUT, func() (bool, error) {
		var lockErr error
		if unlock, lockErr = utils.LockFile(statePath + constants.LOCK_FILE_SUFFIX); errors.Is(lockErr, syscall.EWOULDBLOCK) {
			return false, nil
		}
		return lockErr == nil, lockErr
	})
	if err == nil && !locked {
		err = errors.New(constants.DASHBOARD_ERR_LOCKED)
	}
	return unlock, err
}

func dashPoll(timeout time.Duration, done func() (bool, error)) (bool, error) {
	deadline := dashboardNow().Add(timeout)
	for left := timeout / constants.DASHBOARD_ENSURE_POLL_INTERVAL; ; left-- {
		ok, err := done()
		if ok || err != nil {
			return ok, err
		}
		if left <= 0 || !dashboardNow().Before(deadline) {
			return false, nil
		}
		dashboardSleep(constants.DASHBOARD_ENSURE_POLL_INTERVAL)
	}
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
