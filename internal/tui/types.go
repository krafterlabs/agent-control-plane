package tui

import (
	"context"
	"time"

	"charm.land/bubbles/v2/textinput"

	"acp/internal/types"
)

type Mode int

type Rect struct{ W, H int }

type Frame struct {
	Mode         Mode
	List, Detail Rect
	BodyH        int
}

type (
	SnapshotMsg struct {
		Snap Snapshot
		Err  error
	}

	DetailMsg struct {
		ID  string
		D   Detail
		Err error
	}

	ActionMsg struct{ Err error }
	tickMsg   time.Time
)

type Model struct {
	src   Source
	act   Actions
	theme Theme
	now   func() time.Time
	clock time.Time

	w, h      int
	hscroll   int
	graph     []string
	graphW    int
	graphMax  int
	gm        *graphModel
	gsel      string
	gbw       int
	gw        int
	gfollow   bool
	gscroll   int
	sel       string
	bucket    string
	tab       int
	scroll    int
	detail    bool
	picker    *Session
	help      bool
	view      string
	notice    string
	filter    textinput.Model
	filtering bool

	snap       Snapshot
	have       bool
	rows       []row
	rowsFor    string
	rowsOK     bool
	refreshErr error
	loaded     map[string]Detail
	loadErr    map[string]string
	modal      *modal

	Interval time.Duration
}

type Ticket struct {
	ID, State, Role, Name string
	Provider, Profile     string
	Model, Effort         string
	Owner, Reason, Scope  string
	Attempt               string
	Generation            int
	StartedAt, UpdatedAt  time.Time
	Deps                  []string
	Layer                 int
	Activity              types.Activity
}

type Session struct {
	ID, Role, Ticket, State string
	App, Dir                string
	PID                     int
	Birth                   string
}

type SubSummary struct {
	Parent               string
	Running, Done, Stale int
	Source               string
	Subs                 []Sub
}

type Sub struct {
	ID, State string
	Since     time.Time
}

type AppStatus struct {
	Name                 string
	Found                bool
	Roles, Skills, Hooks string
}

type Snapshot struct {
	At        time.Time
	Host      string
	Version   string
	Degraded  string
	Tickets   []Ticket
	Sessions  []Session
	Native    []SubSummary
	Advisor   string
	Quota     []QuotaEntry
	Routes    []RouteEntry
	Installed []InstalledEntry
	Usage     []UsageEntry
	Versions  []VersionEntry
	Apps      []AppStatus
}

type RouteEntry struct {
	Role, Band, Profiles, Chosen, Why string
}

type InstalledEntry struct {
	Host, Path, Version, Status string
}

type UsageEntry struct {
	Provider, Source string
	Tokens           int64
	Percent          int
	Known, Off       bool
}

type VersionEntry struct {
	Name, Version string
	Installed     bool
}

type Detail struct {
	Output    string
	OutputErr string
	Task      string
	Report    string
	Log       []string
}

type QuotaEntry struct {
	Provider string
	Percent  int
	Ceiling  int
	Known    bool
	Off      bool
	Windows  []QuotaWindow

	RecordedAt time.Time
}

type QuotaWindow struct {
	Label   string
	Percent int
	Resets  time.Time
}

//go:generate go tool mockgen -source=types.go -destination=mock_source_test.go -package=tui

type Source interface {
	Snapshot(ctx context.Context) (Snapshot, error)
	Detail(ctx context.Context, ticketID string) (Detail, error)
}

type CloseRequest struct {
	ID, Attempt, Disposition, Reason string
}

type RoleRequest struct {
	PID         int
	Birth, Role string
}

type Actions interface {
	Close(ctx context.Context, r CloseRequest) error
	SetRole(ctx context.Context, r RoleRequest) error
}

type Theme struct {
	Dark, NoColor, ASCII bool
}

type modal struct {
	req     CloseRequest
	verb    string
	name    string
	reason  textinput.Model
	problem string
}

type pair struct{ dark, light string }

type glyphs struct{ h, v, tl, tr, bl, br, sel, ell, tee, elbow string }

type row struct {
	Ticket
	sess           Session
	key, note      string
	prefix         string
	session, match bool
}

type branch struct {
	row  row
	kids []branch
	live bool
}

type forest struct {
	bucket         string
	merged, parent map[string]string
	kids           map[string][]Ticket
	subs           map[string]SubSummary
	now            time.Time
}

type columns struct{ id, name, role, app, model, age int }

type graphNode struct {
	row            row
	kids           []*graphNode
	again          bool
	who, outcome   string
	rel, top, left int
	col            int
}

type graphRoot struct {
	key, title string
	nodes      []*graphNode
	flat       []*graphNode
}

type graphModel struct{ roots []graphRoot }

type connectors struct{ tl, tr, bl, br, single, first, middle, last, rail string }
