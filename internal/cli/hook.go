package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
)

func cmdHook(ctx context.Context, args []string, io_ IO) (int, error) {
	if len(args) != 2 {
		return ExitUsage, usageError{"usage: acp hook PROVIDER subagent-start|subagent-stop|session-start|advisor|turn-start|turn-end|needs-input|tool-done"}
	}
	provider, event := args[0], args[1]
	if event == constants.HOOK_EVENT_SESSION_START {
		return sessionStartHook(ctx, provider, io_)
	}
	if _, ok := constants.HOOK_ACTIVITY[event]; ok {
		return activityHook(ctx, event, io_)
	}
	kind := map[string]string{constants.HOOK_EVENT_SUBAGENT_START: "start", constants.HOOK_EVENT_SUBAGENT_STOP: "stop", constants.HOOK_EVENT_ADVISOR: constants.NATIVE_KIND_ADVISOR}[event]
	if kind == "" {
		return ExitUsage, usageError{"unknown hook event " + event}
	}
	soft := func(err error) (int, error) {
		fmt.Fprintf(io_.Err, "acp hook: %v\n", err)
		return ExitOK, nil
	}
	var payload struct {
		SessionID    string `json:"session_id"`
		Conversation string `json:"conversation_id"`
		AgentID      string `json:"agent_id"`
		Subagent     string `json:"subagent_id"`
		EventID      string `json:"event_id"`
		ToolUseID    string `json:"tool_use_id"`
	}
	if io_.In != nil {
		b, _ := io.ReadAll(io.LimitReader(io_.In, 1<<20))
		if len(b) > 0 {
			if err := json.Unmarshal(b, &payload); err != nil {
				return soft(fmt.Errorf("unreadable payload: %w", err))
			}
		}
	}
	if payload.SessionID == "" {
		payload.SessionID = payload.Conversation
	}
	sub := payload.AgentID
	if sub == "" {
		sub = payload.Subagent
	}
	if payload.SessionID == "" || (kind != constants.NATIVE_KIND_ADVISOR && sub == "") {
		return soft(fmt.Errorf("payload lacks a stable identity (session_id/agent_id); event ignored"))
	}
	evid := payload.EventID
	if evid == "" {
		evid = payload.ToolUseID
	}
	if evid == "" {
		evid = kind + ":" + sub
	}
	a, err := app.Open(ctx, io_.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return soft(err)
	}
	defer a.Close()
	if a.Store == nil {
		return ExitOK, nil
	}
	acpSession := ""
	if s, err := a.Sess.Caller(ctx, io_.Proc, io_.Pid); err == nil {
		acpSession = s.ID
	}
	err = a.Store.Tx(ctx, func(tx *store.Tx) error {
		_, err := tx.RecordNative(store.NativeEvent{Provider: provider, Parent: payload.SessionID, Subagent: sub, Event: evid, Kind: kind, TS: time.Now(), ACPSession: acpSession})
		return err
	})
	if err != nil {
		return soft(err)
	}
	return ExitOK, nil
}
