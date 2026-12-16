package proc

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func record(pid int) (*unix.KinfoProc, error) {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || int(k.Proc.P_pid) != pid {
		return nil, ErrGone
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
		return "", errMalformed
	}
	return fmt.Sprintf("%d.%06d", t.Sec, t.Usec), nil
}

func cmdline(pid int) ([]string, error) {
	b, err := unix.SysctlRaw("kern.procargs2", pid)
	if err != nil {
		return nil, ErrGone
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

func cwd(int) string { return "" }
