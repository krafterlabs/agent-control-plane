package proc

import (
	"fmt"
	"slices"
)

func Parent(pid int) (int, error) { return parent(pid) }

func Birth(pid int) (string, error) {
	t, err := startToken(pid)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d:%s", pid, t), nil
}

func Cmdline(pid int) ([]string, error) { return cmdline(pid) }

func Pids() ([]int, error) { return pids() }

func GroupRunning(pgid int) bool {
	all, err := pids()
	return err != nil || slices.ContainsFunc(all, func(pid int) bool { return running(pid, pgid) })
}
