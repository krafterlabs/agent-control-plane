package dashserver

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"acp/internal/constants"
	"acp/internal/types"
)

func dashActions(w http.ResponseWriter, r *http.Request, cfg types.DashConfig, wantHost string) {
	if r.Method != constants.DASHBOARD_METHOD_GET {
		dashMethodNotAllowed(w, constants.DASHBOARD_METHOD_GET)
		return
	}
	if ok, reason := Allowed(r.Method, r.Host, r.Header.Get("Origin"), r.Header.Get(constants.DASHBOARD_HEADER_FETCH_SITE), wantHost); !ok {
		dashWriteJSONError(w, http.StatusForbidden, reason, 0)
		return
	}
	dashWriteJSON(w, map[string]any{"enabled": cfg.Code != ""})
}

func dashDo(w http.ResponseWriter, r *http.Request, cfg types.DashConfig, run types.Runner, wantHost string) {
	if !dashCoded(w, r, cfg, wantHost) {
		return
	}
	var in types.DashAction
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, constants.DASHBOARD_ACTION_MAX_BYTES)).Decode(&in); err != nil {
		dashWriteJSONError(w, http.StatusBadRequest, constants.DASHBOARD_ERR_ACTION, 0)
		return
	}
	brief := ""
	if in.Action == constants.DASHBOARD_ACTION_LAUNCH {
		var err error
		if brief, err = dashBriefFile(in.Text); err != nil {
			dashWriteJSONError(w, http.StatusInternalServerError, err.Error(), 0)
			return
		}
		defer os.Remove(brief)
	}
	argv, err := actionArgs(in, brief)
	if err != nil {
		dashWriteJSONError(w, http.StatusBadRequest, err.Error(), 0)
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), constants.DASHBOARD_ACTION_TIMEOUT)
	defer cancel()
	_, stderr, code, err := run.Run(ctx, argv...)
	switch {
	case err != nil:
		dashWriteJSONError(w, http.StatusBadGateway, err.Error(), 0)
	case code != 0 && code != constants.DASHBOARD_EXIT_QUEUED:
		dashWriteJSONError(w, http.StatusConflict, strings.Join(strings.Fields(stderr), " "), code)
	default:
		dashWriteJSON(w, map[string]any{"ok": true, "queued": code == constants.DASHBOARD_EXIT_QUEUED})
	}
}

func dashDetail(w http.ResponseWriter, r *http.Request, cfg types.DashConfig, run types.Runner, wantHost string) {
	if !dashCoded(w, r, cfg, wantHost) {
		return
	}
	var in types.DashAction
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, constants.DASHBOARD_ACTION_MAX_BYTES)).Decode(&in); err != nil || !dashWord.MatchString(in.Ticket) {
		dashWriteJSONError(w, http.StatusBadRequest, constants.DASHBOARD_ERR_ACTION, 0)
		return
	}
	stdout, stderr, code, err := run.Run(r.Context(), "status", "--detail", "--json", in.Ticket)
	var row map[string]any
	switch {
	case err != nil:
		dashWriteJSONError(w, http.StatusBadGateway, err.Error(), 0)
	case json.Unmarshal(stdout, &row) != nil:
		dashWriteJSONError(w, http.StatusBadGateway, dashFirstLine(stderr), code)
	default:
		dashWriteJSON(w, row)
	}
}

func dashCoded(w http.ResponseWriter, r *http.Request, cfg types.DashConfig, wantHost string) bool {
	if r.Method != constants.DASHBOARD_METHOD_POST {
		dashMethodNotAllowed(w, constants.DASHBOARD_METHOD_POST)
		return false
	}
	if ok, reason := Allowed(r.Method, r.Host, r.Header.Get("Origin"), r.Header.Get(constants.DASHBOARD_HEADER_FETCH_SITE), wantHost); !ok {
		dashWriteJSONError(w, http.StatusForbidden, reason, 0)
		return false
	}
	if cfg.Code == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get(constants.DASHBOARD_HEADER_CODE)), []byte(cfg.Code)) != 1 {
		dashWriteJSONError(w, http.StatusForbidden, constants.DASHBOARD_GUARD_REASON_CODE, 0)
		return false
	}
	return true
}

func dashConfig(w http.ResponseWriter, r *http.Request, run types.Runner, wantHost string) {
	if r.Method != constants.DASHBOARD_METHOD_GET {
		dashMethodNotAllowed(w, constants.DASHBOARD_METHOD_GET)
		return
	}
	if ok, reason := Allowed(r.Method, r.Host, r.Header.Get("Origin"), r.Header.Get(constants.DASHBOARD_HEADER_FETCH_SITE), wantHost); !ok {
		dashWriteJSONError(w, http.StatusForbidden, reason, 0)
		return
	}
	stdout, stderr, code, err := run.Run(r.Context(), "config", "show", "--effective", "--json")
	if err != nil {
		dashWriteJSONError(w, http.StatusBadGateway, err.Error(), 0)
		return
	}
	var cfg map[string]any
	if code != 0 || json.Unmarshal(stdout, &cfg) != nil {
		dashWriteJSONError(w, http.StatusBadGateway, dashFirstLine(stderr), code)
		return
	}
	providers, _ := cfg["providers"].(map[string]any)
	for _, p := range providers {
		if fields, ok := p.(map[string]any); ok {
			delete(fields, "command")
		}
	}
	dashWriteJSON(w, cfg)
}

func dashKeys(pattern string) *regexp.Regexp {
	return regexp.MustCompile(strings.ReplaceAll(pattern, "N", constants.DASHBOARD_SETTABLE_NAME))
}

func actionArgs(in types.DashAction, brief string) ([]string, error) {
	bad := errors.New(constants.DASHBOARD_ERR_ACTION)
	reason := strings.TrimSpace(in.Text)
	if reason == "" {
		reason = constants.DASHBOARD_DEFAULT_REASON
	}
	if in.Action == constants.DASHBOARD_ACTION_LAUNCH {
		if !dashWord.MatchString(in.Role) || !filepath.IsAbs(in.CWD) || strings.TrimSpace(in.Text) == "" {
			return nil, bad
		}
		argv := []string{"launch", "--operator", "--json", "--cwd=" + in.CWD, "--brief=" + brief}
		if in.Name != "" {
			argv = append(argv, "--name="+in.Name)
		}
		switch {
		case in.ReadOnly:
			argv = append(argv, "--read-only")
		case in.Paths != "":
			argv = append(argv, "--paths="+in.Paths)
		}
		if in.Worktree {
			argv = append(argv, "--worktree")
		}
		if in.Goal != "" {
			argv = append(argv, "--goal="+in.Goal)
		}
		if in.Every != "" {
			argv = append(argv, "--every="+in.Every)
		}
		return append(argv, in.Role), nil
	}
	if in.Action == constants.DASHBOARD_ACTION_SETTING {
		if !dashSettable.MatchString(in.Key) {
			return nil, bad
		}
		return []string{"config", "set", "--", in.Key, in.Value}, nil
	}
	switch in.Action {
	case constants.DASHBOARD_ACTION_QUEUE_PAUSE:
		return []string{"pause", "--operator", "--json", "--queue"}, nil
	case constants.DASHBOARD_ACTION_QUEUE_RESUME:
		return []string{"resume", "--operator", "--json", "--queue"}, nil
	case constants.DASHBOARD_ACTION_UNSCHEDULE:
		if !dashWord.MatchString(in.Name) {
			return nil, bad
		}
		return []string{"schedule", "--operator", "remove", in.Name}, nil
	case constants.DASHBOARD_ACTION_UNSET:
		if !dashRemovable.MatchString(in.Key) {
			return nil, bad
		}
		return []string{"config", "unset", "--", in.Key}, nil
	case constants.DASHBOARD_ACTION_ROLE_ADD:
		if !dashWord.MatchString(in.Name) || in.Access != "read" && in.Access != "write" {
			return nil, bad
		}
		return []string{"roles", "add", "--access=" + in.Access, "--description=" + in.Description, "--body=" + in.Text, "--", in.Name}, nil
	case constants.DASHBOARD_ACTION_ROLE_DEL:
		if !dashWord.MatchString(in.Name) {
			return nil, bad
		}
		return []string{"roles", "remove", "--", in.Name}, nil
	}
	if !dashWord.MatchString(in.Ticket) {
		return nil, bad
	}
	switch in.Action {
	case constants.DASHBOARD_ACTION_PRIORITY:
		if !constants.PRIORITY_NAMES[in.Value] {
			return nil, bad
		}
		return []string{"priority", "--operator", "--json", in.Ticket, in.Value}, nil
	case constants.DASHBOARD_ACTION_PAUSE:
		return []string{"pause", "--operator", "--json", in.Ticket}, nil
	case constants.DASHBOARD_ACTION_RESUME:
		return []string{"resume", "--operator", "--json", in.Ticket}, nil
	case constants.DASHBOARD_ACTION_ACCEPT:
		return []string{"close", "--operator", "--json", in.Ticket}, nil
	case constants.DASHBOARD_ACTION_FAIL:
		return []string{"close", "--operator", "--failed", "--reason=" + reason, "--json", in.Ticket}, nil
	case constants.DASHBOARD_ACTION_STOP:
		return []string{"close", "--operator", "--dropped", "--reason=" + reason, "--json", in.Ticket}, nil
	case constants.DASHBOARD_ACTION_REVIEW:
		return []string{"launch", "--operator", "--json", "--review=" + in.Ticket, constants.DASHBOARD_REVIEW_ROLE}, nil
	case constants.DASHBOARD_ACTION_REWORK:
		return []string{"rework", "--operator", "--json", in.Ticket}, nil
	case constants.DASHBOARD_ACTION_SEND:
		if strings.TrimSpace(in.Text) == "" {
			return nil, bad
		}
		return []string{"send", "--operator", "--json", "--", in.Ticket, in.Text}, nil
	}
	return nil, bad
}

func dashBriefFile(text string) (string, error) {
	f, err := os.CreateTemp("", constants.DASHBOARD_BRIEF_PATTERN)
	if err != nil {
		return "", err
	}
	_, werr := f.WriteString(text)
	if err := errors.Join(werr, f.Close()); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func dashWriteJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", constants.DASHBOARD_CONTENT_TYPE_JSON)
	w.Header().Set("Cache-Control", constants.DASHBOARD_CACHE_CONTROL_NO_STORE)
	_ = json.NewEncoder(w).Encode(payload)
}

var (
	dashWord      = regexp.MustCompile(constants.DASHBOARD_WORD_PATTERN)
	dashSettable  = dashKeys(constants.DASHBOARD_SETTABLE_KEYS)
	dashRemovable = dashKeys(constants.DASHBOARD_REMOVABLE_KEYS)
)
