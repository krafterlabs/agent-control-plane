package store

import (
	"errors"
	"time"
)

const NativeRetention = 7 * 24 * time.Hour

var ErrUnknownSchema = errors.New("store: database schema is newer than this binary")

var ErrConflict = errors.New("store: state changed concurrently")

var ErrNotFound = errors.New("store: not found")

const insertCols = `id, role, kind, name, priority, cwd, text, scope, scores, after_ids,
	state, reason, attempt, generation, arrival, owner, provider, profile, receipt, wanted_provider, goal, allow`

const ticketCols = insertCols + `, reserved_at, closed_at, held`
