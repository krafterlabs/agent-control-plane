package proc

import (
	"acp/internal/constants"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parent(pid int) (int, error) {
	f, err := statFields(pid)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(f[1])
}

func startToken(pid int) (string, error) {
	f, err := statFields(pid)
	if err != nil {
		return "", err
	}
	if len(f) < 20 {
		return "", constants.ERR_PROC_MALFORMED
	}
	return f[19], nil
}

func running(pid, pgid int) bool {
	f, err := statFields(pid)
	return err == nil && len(f) > 2 && f[2] == strconv.Itoa(pgid) && f[0] != "Z" && f[0] != "X"
}

func cmdline(pid int) ([]string, error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return nil, constants.ERR_PROC_GONE
	}
	return strings.Split(strings.TrimRight(string(b), "\x00"), "\x00"), nil
}

func statFields(pid int) ([]string, error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return nil, constants.ERR_PROC_GONE
	}
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return nil, constants.ERR_PROC_MALFORMED
	}
	f := strings.Fields(s[i+1:])
	if len(f) < 2 {
		return nil, constants.ERR_PROC_MALFORMED
	}
	return f, nil
}

func pids() ([]int, error) {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	var out []int
	for _, e := range ents {
		if n, err := strconv.Atoi(e.Name()); err == nil {
			out = append(out, n)
		}
	}
	return out, nil
}
