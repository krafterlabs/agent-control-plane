package store

import (
	"context"
	"database/sql"
	"time"

	"acp/internal/task"
)

type NativeEvent struct {
	Provider, Parent, Subagent, Event, Kind string
	TS                                      time.Time
	ACPSession                              string
}

type QuotaRow struct {
	Provider, Pool        string
	Percent               int
	RecordedAt, ExpiresAt time.Time
}

type Session struct {
	ID, Role, Locator, Birth, Attempt string
}

type Store struct {
	db *sql.DB
}

type Tx struct {
	q   *sql.Tx
	ctx context.Context
}

type Schedule struct {
	Name, Owner, Last string
	Error             string
	Every             time.Duration
	Next              time.Time
	Brief             task.Brief
}

type Event struct {
	Seq          int64
	Ticket, Kind string
	Detail       string
}

type ActivityRow struct {
	Ticket, Attempt, State, Event, Tool string
	TS                                  time.Time
}

type StateMove struct {
	From, To string
	TS       time.Time
}

type AgentRow struct {
	Birth, Provider, State, Folder, Tool string
	TS                                   time.Time
}

type MessageRow struct {
	ID                                           int64
	Ticket, Attempt, Sender, Text, State, Reason string
	Created, Updated                             time.Time
}

type scanner interface{ Scan(...any) error }
