package app

import (
	"acp/internal/config"
	"acp/internal/scheduler"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/terminal"
)

type Paths struct {
	State  string
	Config string
}

type App struct {
	Paths Paths
	Rules *config.Ruleset
	Store *store.Store
	Host  terminal.Host
	Sched *scheduler.Scheduler
	Sess  *session.Manager

	cleanup func()
}

type Options struct {
	NoCreate bool
}

type Env func(string) string

type move struct {
	tmp, root, ledger, stamp string
	srcs                     []string
}
