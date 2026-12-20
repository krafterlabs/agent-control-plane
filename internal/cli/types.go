package cli

import (
	"context"
	"flag"
	"io"
	"sync"
	"time"

	"acp/internal/app"
	"acp/internal/session"
	"acp/internal/types"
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

type dashSource struct {
	a      *app.App
	usage  *usageCache
	getenv func(string) string
	scan   session.Scanner
	quota  *quotaTimer
}

type quotaTimer struct {
	mu      sync.Mutex
	at      time.Time
	running bool
}

type usageCache struct {
	mu   sync.Mutex
	at   time.Time
	read []types.UsageReading
}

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

type setupExecFunc func(ctx context.Context, argv []string) (code int, stdout, stderr string, err error)

type setupLookPathFunc func(string) (string, error)

type completeSource struct {
	tickets func() []string
	roles   func() []string
}
