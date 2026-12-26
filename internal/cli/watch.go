package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/types"
	"acp/internal/utils"
)

var watchNow = time.Now

var watchSleep = func(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func cmdWatch(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("watch", io)
	asJSON := fs.Bool("json", false, "one JSON object per line")
	interval := fs.Duration("interval", constants.WATCH_INTERVAL_DEFAULT, "how often to read the ledger")
	stall := fs.Duration("stall", constants.WATCH_STALL_DEFAULT, "report a running ticket that keeps one activity longer than this")
	timeout := fs.Duration("timeout", 0, "stop after this long while a ticket is still live")
	follow := fs.Bool("follow", false, "keep watching when every ticket has settled")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	timeoutSet := false
	fs.Visit(func(f *flag.Flag) { timeoutSet = timeoutSet || f.Name == "timeout" })
	if *interval <= 0 || *stall <= 0 || (timeoutSet && *timeout <= 0) {
		return ExitUsage, usageError{"--interval, --stall and --timeout must be positive"}
	}
	if *follow && timeoutSet {
		return ExitUsage, usageError{"--follow and --timeout cannot be used together"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	return watchRun(ctx, a, io, fs.Args(), *asJSON, *interval, *stall, *follow, timeoutSet, *timeout)
}

func watchRun(ctx context.Context, a *app.App, io IO, names []string, asJSON bool, interval, stall time.Duration, follow, timeoutSet bool, timeout time.Duration) (int, error) {
	var prev snapshot
	var deadline time.Time
	if timeoutSet {
		deadline = watchNow().Add(timeout)
	}
	first := true
	for {
		if err := ctx.Err(); err != nil {
			return ExitError, err
		}
		loaded, err := loadWatch(ctx, a, names, prev, asJSON && first)
		if err != nil {
			return ExitError, err
		}
		loaded.quotaFlagged = prev.quotaFlagged
		if loaded.quotaFlagged == nil {
			loaded.quotaFlagged = map[string]bool{}
		}
		cur := watchTrack(prev, loaded, watchNow())
		now := watchNow()
		var events []watchEvent
		if first {
			events = watchInitial(cur, now)
			first = false
		} else {
			events = diff(prev, cur, now, stall)
		}
		if a.Store != nil {
			readings, qerr := watchLoadQuotaReadings(ctx, a, now)
			if qerr != nil {
				return ExitError, qerr
			}
			var next map[string]bool
			var qev []watchEvent
			qev, next = quotaEvents(cur.quotaTickets, readings, a.Rules.Profiles, cur.quotaFlagged, now)
			events = append(events, qev...)
			cur.quotaFlagged = next
		}
		if err := writeWatch(io, events, asJSON); err != nil {
			return ExitError, err
		}
		prev = watchMark(cur, events)
		if watchAllSettled(cur) && (!follow || a.Store == nil) {
			return ExitOK, writeWatch(io, watchDone(cur, watchNow()), asJSON)
		}
		if timeoutSet && !watchNow().Before(deadline) {
			err := fmt.Errorf("timed out after %s; a watched ticket is still live", timeout)
			if watchAnyQueuedOrReserved(cur) {
				return ExitQueued, err
			}
			return ExitError, err
		}
		wait := interval
		if timeoutSet {
			if remain := deadline.Sub(watchNow()); remain < wait {
				wait = remain
			}
		}
		if err := watchSleep(ctx, wait); err != nil {
			return ExitError, err
		}
	}
}

func loadWatch(ctx context.Context, a *app.App, names []string, prev snapshot, dated bool) (snapshot, error) {
	var ts []task.Ticket
	if a.Store != nil {
		if err := a.Store.View(ctx, func(tx *store.Tx) (err error) { ts, err = watchTickets(tx, names, prev); return }); err != nil {
			return snapshot{}, err
		}
	}
	picked, err := watchSelect(ts, names, prev)
	if err != nil {
		return snapshot{}, err
	}
	acts, err := collectActivity(ctx, a, picked)
	if err != nil {
		acts = map[string]types.Activity{}
	}
	s := snapshot{byID: make(map[string]watchItem, len(picked))}
	var moves map[string]store.StateMove
	if dated && a.Store != nil {
		if err := a.Store.View(ctx, func(tx *store.Tx) (err error) { moves, err = tx.LastMoves(); return }); err != nil {
			return snapshot{}, err
		}
	}
	for _, t := range picked {
		item := watchFrom(t, acts[t.ID])
		if m := moves[t.ID]; m.To == item.State {
			item.From, item.Moved = m.From, m.TS
		}
		s.byID[t.ID] = item
		if watchQuotaLive(t.State) {
			s.quotaTickets = append(s.quotaTickets, watchQuotaTicket{ID: t.ID, Name: t.Label(), State: string(t.State), Profile: t.Profile, Provider: t.Provider})
		}
	}
	return s, nil
}

func watchTickets(tx *store.Tx, names []string, prev snapshot) ([]task.Ticket, error) {
	if len(names) > 0 {
		return tx.List()
	}
	ts, err := tx.List(task.Queued, task.Reserved, task.Running, task.Reported, task.Blocked, task.Uncertain, task.Failed, task.Stale)
	if err != nil {
		return nil, err
	}
	listed := make(map[string]bool, len(ts))
	for _, t := range ts {
		listed[t.ID] = true
	}
	for id := range prev.byID {
		if listed[id] {
			continue
		}
		t, err := tx.Get(id)
		if errors.Is(err, store.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		ts = append(ts, t)
	}
	return ts, nil
}

func watchSelect(all []task.Ticket, names []string, prev snapshot) ([]task.Ticket, error) {
	if len(names) == 0 {
		var out []task.Ticket
		for _, t := range all {
			if _, keep := prev.byID[t.ID]; keep || (t.State != task.Closed && t.State != task.Dropped) {
				out = append(out, t)
			}
		}
		return out, nil
	}
	seen := map[string]bool{}
	var out []task.Ticket
	for _, name := range names {
		tk, err := matchTicket(name, all)
		if err != nil {
			return nil, err
		}
		if seen[tk.ID] {
			continue
		}
		seen[tk.ID] = true
		out = append(out, tk)
	}
	return out, nil
}

func watchFrom(t task.Ticket, act types.Activity) watchItem {
	activity := act.State
	if activity == "" && t.State == task.Running {
		activity = constants.ACTIVITY_UNKNOWN
	}
	return watchItem{ID: t.ID, Name: t.Label(), State: string(t.State), Activity: activity, Since: act.Since}
}

func watchTrack(prev, loaded snapshot, now time.Time) snapshot {
	out := snapshot{byID: make(map[string]watchItem, len(loaded.byID)), quotaTickets: loaded.quotaTickets, quotaFlagged: loaded.quotaFlagged}
	for id, t := range loaded.byID {
		p, seen := prev.byID[id]
		if t.Activity == "" && seen {
			t.Activity = p.Activity
		}
		if seen && p.Activity == t.Activity && p.State == t.State {
			t.Stalled = p.Stalled
		}
		if seen && p.Activity == t.Activity && !p.Since.IsZero() && (t.Since.IsZero() || p.Since.Before(t.Since)) {
			t.Since = p.Since
		}
		if t.Since.IsZero() {
			t.Since = now
		}
		out.byID[id] = t
	}
	return out
}

func watchMark(cur snapshot, events []watchEvent) snapshot {
	for _, e := range events {
		if e.Kind != constants.WATCH_KIND_STALLED {
			continue
		}
		t := cur.byID[e.Ticket]
		t.Stalled = true
		cur.byID[e.Ticket] = t
	}
	return cur
}

func watchLoadQuotaReadings(ctx context.Context, a *app.App, now time.Time) (map[string]int, error) {
	var rows []store.QuotaRow
	if err := a.Store.View(ctx, func(tx *store.Tx) (err error) { rows, err = tx.Quotas(now); return }); err != nil {
		return nil, err
	}
	return store.PoolQuota(rows, constants.QUOTA_POOL_SEVEN_DAY), nil
}

func watchInitial(s snapshot, now time.Time) []watchEvent {
	var out []watchEvent
	for _, t := range s.ordered() {
		e := watchEvent{Time: now, Ticket: t.ID, Name: t.Name, Kind: constants.WATCH_KIND_STATE, To: t.State}
		if !t.Moved.IsZero() {
			e.Time, e.From = t.Moved, t.From
		}
		out = append(out, e)
	}
	return out
}

func watchDone(s snapshot, now time.Time) []watchEvent {
	var out []watchEvent
	for _, t := range s.ordered() {
		out = append(out, watchEvent{Time: now, Ticket: t.ID, Name: t.Name, Kind: constants.WATCH_KIND_DONE, To: t.State})
	}
	return out
}

func watchAllSettled(s snapshot) bool {
	for _, t := range s.byID {
		if !watchSettled(t.State) {
			return false
		}
	}
	return true
}

func watchSettled(state string) bool {
	switch task.State(state) {
	case task.Closed, task.Dropped, task.Failed, task.Reported, task.Blocked, task.Stale:
		return true
	}
	return false
}

func watchAnyQueuedOrReserved(s snapshot) bool {
	for _, t := range s.byID {
		if watchSettled(t.State) {
			continue
		}
		switch task.State(t.State) {
		case task.Queued, task.Reserved:
			return true
		}
	}
	return false
}

func writeWatch(io IO, events []watchEvent, asJSON bool) error {
	for _, e := range events {
		if err := writeWatchEvent(io, e, asJSON); err != nil {
			return err
		}
	}
	return nil
}

func writeWatchEvent(io IO, e watchEvent, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(io.Out).Encode(struct {
			Time   string `json:"time"`
			Ticket string `json:"ticket"`
			Name   string `json:"name"`
			Kind   string `json:"kind"`
			From   string `json:"from"`
			To     string `json:"to"`
		}{e.Time.Format(time.RFC3339), e.Ticket, e.Name, e.Kind, e.From, e.To})
	}
	fmt.Fprintf(io.Out, "%s %s %s", e.Time.Format(time.RFC3339), utils.Safe(e.Name), e.Kind)
	if detail := utils.Safe(watchDetail(e)); detail != "" {
		fmt.Fprintf(io.Out, " %s", detail)
	}
	fmt.Fprintln(io.Out)
	return nil
}

func watchDetail(e watchEvent) string {
	switch e.Kind {
	case constants.WATCH_KIND_STALLED, constants.WATCH_KIND_NEW, constants.WATCH_KIND_DONE:
		return e.To
	}
	if e.From == "" {
		return e.To
	}
	return e.From + " -> " + e.To
}
