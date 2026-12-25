package dashproc

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"syscall"
	"time"

	"acp/internal/constants"
	"acp/internal/types"
	"acp/internal/utils"
)

func Ensure(statePath, build string, port int, portSet bool, executable func() (string, error)) (types.DashboardState, bool, error) {
	var none types.DashboardState
	unlock, err := lock(statePath)
	if err != nil {
		return none, false, err
	}
	defer unlock()
	st, live, err := running(statePath, build)
	if err != nil {
		return none, false, err
	}
	if live && st.Build == build {
		return st, false, nil
	}
	if live {
		if err := stop(st); err != nil {
			return none, false, err
		}
	}
	bin, err := executable()
	if err != nil {
		return none, false, err
	}
	st, err = start(statePath, bin, argv(port, portSet), port)
	if err != nil {
		if HTTPProbe(port) {
			return none, false, fmt.Errorf(constants.DASHBOARD_ERR_PORT_HELD_FMT, port, port)
		}
		return none, false, err
	}
	return st, true, nil
}

func Stop(statePath string) (bool, error) {
	if _, ok, err := Load(statePath); err != nil || !ok {
		return false, err
	}
	unlock, err := lock(statePath)
	if err != nil {
		return false, err
	}
	defer unlock()
	st, ok, err := Load(statePath)
	if err != nil || !ok || !PidAlive(st.PID) {
		return false, err
	}
	birth, err := Birth(st.PID)
	if st.Birth == "" || err != nil {
		if HTTPProbe(st.Port) {
			return false, fmt.Errorf(constants.DASHBOARD_ERR_PORT_HELD_FMT, st.Port, st.Port)
		}
		return false, nil
	}
	if birth != st.Birth {
		return false, nil
	}
	if err := stop(st); err != nil {
		return false, err
	}
	DropIfMine(statePath, st.PID)
	return true, nil
}

func Restart(statePath, build, bin string, replaced bool) (string, error) {
	if _, ok, err := Load(statePath); err == nil && !ok {
		return "", nil
	}
	unlock, err := lock(statePath)
	if err != nil {
		return "", err
	}
	defer unlock()
	st, live, err := running(statePath, build)
	if err != nil || !live || (!replaced && st.Build == build) {
		return "", err
	}
	if err := stop(st); err != nil {
		return "", err
	}
	st, err = start(statePath, bin, argv(st.Port, true), st.Port)
	if err != nil {
		return "", err
	}
	return st.URL, nil
}

func running(statePath, build string) (types.DashboardState, bool, error) {
	st, ok, err := Load(statePath)
	if err != nil || !ok || !PidAlive(st.PID) {
		return st, false, err
	}
	birth, err := Birth(st.PID)
	if st.Birth == "" || err != nil {
		if HTTPProbe(st.Port) {
			return st, false, fmt.Errorf(constants.DASHBOARD_ERR_PORT_HELD_FMT, st.Port, st.Port)
		}
		return st, false, nil
	}
	if birth != st.Birth {
		return st, false, nil
	}
	if st.Build != build {
		return st, true, nil
	}
	answered, err := poll(constants.DASHBOARD_ENSURE_POLL_TIMEOUT, func() (bool, error) { return HTTPProbe(st.Port), nil })
	if err == nil && !answered {
		err = fmt.Errorf(constants.DASHBOARD_ERR_NOT_ANSWERING_FMT, st.PID, st.Port, st.PID)
	}
	return st, answered, err
}

func argv(port int, portSet bool) []string {
	if !portSet {
		return []string{"dashboard"}
	}
	return []string{"dashboard", "--port", strconv.Itoa(port)}
}

func stop(st types.DashboardState) error {
	pid := st.PID
	if birth, err := Birth(pid); err != nil || birth != st.Birth {
		return fmt.Errorf(constants.DASHBOARD_ERR_PORT_HELD_FMT, st.Port, st.Port)
	}
	if err := Kill(pid); err != nil && PidAlive(pid) {
		return err
	}
	stopped, err := poll(constants.DASHBOARD_STOP_TIMEOUT, func() (bool, error) { return !PidAlive(pid), nil })
	if err == nil && !stopped {
		err = fmt.Errorf(constants.DASHBOARD_ERR_DID_NOT_STOP_FMT, pid, pid)
	}
	return err
}

func start(statePath, bin string, args []string, port int) (types.DashboardState, error) {
	if err := os.Remove(statePath); err != nil && !os.IsNotExist(err) {
		return types.DashboardState{}, err
	}
	if err := DetachedStart(bin, args); err != nil {
		return types.DashboardState{}, err
	}
	var st types.DashboardState
	started, err := poll(constants.DASHBOARD_ENSURE_POLL_TIMEOUT, func() (ok bool, err error) {
		st, ok, err = Load(statePath)
		return ok, err
	})
	if err == nil && !started {
		err = fmt.Errorf(constants.DASHBOARD_ERR_DID_NOT_START_FMT, port)
	}
	return st, err
}

func lock(statePath string) (unlock func(), err error) {
	locked, err := poll(constants.DASHBOARD_LOCK_TIMEOUT, func() (bool, error) {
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

func poll(timeout time.Duration, done func() (bool, error)) (bool, error) {
	deadline := Now().Add(timeout)
	for left := timeout / constants.DASHBOARD_ENSURE_POLL_INTERVAL; ; left-- {
		ok, err := done()
		if ok || err != nil {
			return ok, err
		}
		if left <= 0 || !Now().Before(deadline) {
			return false, nil
		}
		Sleep(constants.DASHBOARD_ENSURE_POLL_INTERVAL)
	}
}
