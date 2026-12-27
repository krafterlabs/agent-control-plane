package proc

import (
	"acp/internal/constants"
	"fmt"

	"golang.org/x/sys/unix"
)

func record(pid int) (*unix.KinfoProc, error) {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || int(k.Proc.P_pid) != pid {
		return nil, constants.ERR_PROC_GONE
	}
	return k, nil
}

func parent(pid int) (int, error) {
	k, err := record(pid)
	if err != nil {
		return 0, err
	}
	return int(k.Eproc.Ppid), nil
}

func startToken(pid int) (string, error) {
	k, err := record(pid)
	if err != nil {
		return "", err
	}
	t := k.Proc.P_starttime
	if t.Sec == 0 && t.Usec == 0 {
		return "", constants.ERR_PROC_MALFORMED
	}
	return fmt.Sprintf("%d.%06d", t.Sec, t.Usec), nil
}

func running(pid, pgid int) bool {
	k, err := record(pid)
	return err == nil && int(k.Eproc.Pgid) == pgid && k.Proc.P_stat != constants.PROC_DARWIN_ZOMBIE
}

func cmdline(pid int) ([]string, error) {
	b, err := unix.SysctlRaw("kern.procargs2", pid)
	if err != nil {
		return nil, constants.ERR_PROC_GONE
	}
	return parseProcArgs(b)
}

func pids() ([]int, error) {
	ks, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, err
	}
	out := make([]int, 0, len(ks))
	for _, k := range ks {
		out = append(out, int(k.Proc.P_pid))
	}
	return out, nil
}
