package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/utils"
)

func activityHook(ctx context.Context, event string, io_ IO) (int, error) {
	now := time.Now()
	payload := readActivityPayload(io_.In)
	soft := func(err error) (int, error) {
		fmt.Fprintf(io_.Err, "acp hook: %v\n", err)
		return ExitOK, nil
	}
	ctx, cancel := context.WithTimeout(ctx, constants.HOOK_ACTIVITY_TIMEOUT)
	defer cancel()
	a, err := app.Open(ctx, io_.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return soft(err)
	}
	defer a.Close()
	if a.Store == nil {
		return ExitOK, nil
	}
	tool := agentLabel(payload.Tool)
	if io_.Getenv(constants.ENV_ACP_TICKET) == "" {
		birth, name, ok := session.AgentOf(io_.Proc, io_.Pid, agentNames(a))
		if !ok {
			return ExitOK, nil
		}
		row := store.AgentRow{Birth: birth, Provider: name, State: constants.HOOK_ACTIVITY[event], TS: now}
		if event == constants.HOOK_NEEDS_INPUT {
			row.Tool = tool
		}
		if payload.CWD != "" {
			row.Folder = agentLabel(filepath.Base(payload.CWD))
		}
		if err := recordAgent(ctx, a.Store, row, event, tool); err != nil {
			return soft(err)
		}
		return ExitOK, nil
	}
	s, err := a.Sess.Caller(ctx, io_.Proc, io_.Pid)
	if err != nil {
		return ExitOK, nil
	}
	if err := recordActivity(ctx, a.Store, s, event, tool, now); err != nil {
		return soft(err)
	}
	return ExitOK, nil
}

func readActivityPayload(in io.Reader) (p struct {
	CWD  string `json:"cwd"`
	Tool string `json:"tool_name"`
}) {
	if in == nil {
		return p
	}
	if b, err := io.ReadAll(io.LimitReader(in, constants.HOOK_PAYLOAD_MAX_BYTES)); err == nil {
		_ = json.Unmarshal(b, &p)
	}
	_, _ = io.Copy(io.Discard, in)
	return p
}

func agentLabel(s string) string {
	r := []rune(utils.Safe(s))
	return string(r[:min(len(r), constants.AGENT_LABEL_MAX)])
}

func recordAgent(ctx context.Context, st *store.Store, row store.AgentRow, event, finished string) error {
	if event == constants.HOOK_TOOL_DONE {
		var was store.AgentRow
		if err := st.View(ctx, func(tx *store.Tx) error {
			rows, err := tx.AgentActivities()
			was = rows[row.Birth]
			return err
		}); err != nil || !answers(was.State, was.Tool, finished) {
			return err
		}
	}
	return st.Tx(ctx, func(tx *store.Tx) error { return tx.PutAgentActivity(row) })
}

func recordActivity(ctx context.Context, st *store.Store, s store.Session, event, tool string, now time.Time) error {
	id, ok := strings.CutPrefix(s.ID, constants.SESSION_RUN_PREFIX)
	if s.Attempt == "" || !ok {
		return nil
	}
	asked := ""
	if event == constants.HOOK_NEEDS_INPUT {
		asked = tool
	}
	if event == constants.HOOK_TOOL_DONE {
		var was store.ActivityRow
		if err := st.View(ctx, func(tx *store.Tx) error {
			rows, err := tx.Activities()
			was = rows[id]
			return err
		}); err != nil || !answers(was.State, was.Tool, tool) {
			return err
		}
	}
	return st.Tx(ctx, func(tx *store.Tx) error {
		t, err := tx.Get(id)
		if err != nil || t.Attempt != s.Attempt {
			return nil
		}
		return tx.PutActivity(store.ActivityRow{Ticket: id, Attempt: s.Attempt, State: constants.HOOK_ACTIVITY[event], Event: event, Tool: asked, TS: now})
	})
}

func answers(state, asked, finished string) bool {
	return state == constants.ACTIVITY_WAITING_INPUT && (asked == "" || asked == finished)
}
