package scheduler

import (
	"time"

	"acp/internal/config"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
)

type Scheduler struct {
	Store *store.Store
	Host  terminal.Host
	Rules *config.Ruleset
	Now   func() time.Time
	NewID func() string

	BriefDir string

	Argv func(task.Ticket) []string

	LaunchTimeout time.Duration

	Grace time.Duration

	Launchable func(profile string) string
}

type SubmitRequest struct {
	Brief   task.Brief
	Owner   string
	Receipt string
	Reviews string
}

type claim struct {
	msg  store.MessageRow
	sess store.Session
	at   time.Time
}
