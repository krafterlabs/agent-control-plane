package session

import (
	"acp/internal/store"
	"acp/internal/terminal"
)

type Proc interface {
	Parent(pid int) (int, error)
	Birth(pid int) (string, error)
	Cmdline(pid int) ([]string, error)
}

type ProcFS struct{}

type Manager struct {
	Store *store.Store
	Host  terminal.Host
}

type Scanner interface {
	Proc
	Pids() ([]int, error)
}

type Running struct {
	PID        int
	Birth, App string
}
