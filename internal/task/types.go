package task

type Priority int

type Scores struct {
	Scope, Uncertainty, Impact, Coordination int
	Reasons                                  map[string]string
}

type Brief struct {
	Role        string
	Kind        string
	Name        string
	Priority    Priority
	CWD         string
	Text        string
	Scope       Scope
	Scores      Scores
	After       []string
	Rework      string
	AllowClaude bool
	Provider    string
	Goal        string
}

type Graph map[string][]string

type DepStatus int

type Scope struct {
	Paths []string
}

type State string

type Disposition string

type Ticket struct {
	ID         string
	Brief      Brief
	State      State
	Reason     string
	Attempt    string
	Generation int
	Arrival    int64
	Owner      string
	Provider   string
	Profile    string
	Receipt    string
	ReservedAt int64
	ClosedAt   int64
	Held       bool
	Deps       []Dep
}

type Dep struct {
	On         string
	Generation int
}

type pattern struct {
	comps  []string
	prefix bool
	rooted bool
}
