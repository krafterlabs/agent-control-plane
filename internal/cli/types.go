package cli

import (
	"flag"
	"io"
	"time"

	"acp/internal/session"
	"acp/internal/task"
)

type IO struct {
	Out, Err io.Writer
	In       io.Reader
	Getenv   func(string) string
	Pid      int
	Proc     session.Proc
	probe    func(*flag.FlagSet)
}

type usageError struct{ msg string }

type check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

type scoreFlags []string

type helpEntry struct {
	Name    string
	Group   string
	Args    string
	Desc    string
	Usage   string
	Example string
}

type stopResult struct {
	Stopped []stopRow  `json:"stopped"`
	Skipped []stopSkip `json:"skipped"`
}

type stopRow struct {
	Ticket string `json:"ticket"`
	Name   string `json:"name"`
}

type stopSkip struct {
	Ticket string `json:"ticket"`
	Reason string `json:"reason"`
}

type snapshot struct {
	byID         map[string]watchItem
	quotaTickets []watchQuotaTicket
	quotaFlagged map[string]bool
}

type watchItem struct {
	ID       string
	Name     string
	State    string
	Activity string
	Since    time.Time
	Stalled  bool
	From     string
	Moved    time.Time
}

type watchEvent struct {
	Time   time.Time
	Ticket string
	Name   string
	Kind   string
	From   string
	To     string
}

type watchQuotaTicket struct {
	ID       string
	Name     string
	State    string
	Profile  string
	Provider string
}

type completeSource struct {
	tickets func() []string
	roles   func() []string
}

type roleDetail struct {
	Name        string              `json:"name"`
	Access      string              `json:"access"`
	Source      string              `json:"source"`
	Removed     bool                `json:"removed"`
	Description string              `json:"description"`
	Routes      map[string][]string `json:"routes,omitempty"`
	Models      map[string]string   `json:"models,omitempty"`
	Now         map[string]string   `json:"now,omitempty"`
	Body        string              `json:"body"`
}

type setupOptions struct {
	plan, apply, rollback, dry, global, noMarketplace, asJSON bool
	generation, home, binary                                  string
}

type launchOptions struct {
	file, text, paths, after, name, cwd, receipt, allow, provider, review, goal string
	preview, readOnly, asJSON, wait, operator, worktree                         bool
	timeout, every                                                              time.Duration
	scores                                                                      scoreFlags
	brief                                                                       task.Brief
	opted                                                                       map[string]bool
}
