package dashserver

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"acp/internal/constants"
	"acp/internal/types"
)

func Handler(cfg types.DashConfig, run types.Runner, page []byte, assets fs.FS) http.Handler {
	wantHost := constants.DASHBOARD_WANT_HOST_PREFIX + ":" + strconv.Itoa(cfg.Port)
	hub := newWatchHub(run, constants.DASHBOARD_RESTART_DELAY)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case constants.DASHBOARD_ROUTE_INDEX:
			if r.Method != constants.DASHBOARD_METHOD_GET {
				dashMethodNotAllowed(w, constants.DASHBOARD_METHOD_GET)
				return
			}
			if ok, _ := hostAllowed(r.Host, wantHost); !ok {
				http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
				return
			}
			dashWriteIndex(w, page)
			return
		case constants.DASHBOARD_ROUTE_API_STATE:
			dashAPI(w, r, run, wantHost, constants.DASHBOARD_METHOD_GET, []string{constants.DASHBOARD_CMD_STATE, constants.DASHBOARD_FLAG_JSON})
			return
		case constants.DASHBOARD_ROUTE_API_GRAPH:
			dashAPI(w, r, run, wantHost, constants.DASHBOARD_METHOD_GET, []string{constants.DASHBOARD_CMD_GRAPH, constants.DASHBOARD_FLAG_JSON})
			return
		case constants.DASHBOARD_ROUTE_API_QUOTA:
			dashAPI(w, r, run, wantHost, constants.DASHBOARD_METHOD_POST, []string{constants.DASHBOARD_CMD_QUOTA, constants.DASHBOARD_FLAG_JSON})
			return
		case constants.DASHBOARD_ROUTE_API_REFRESH:
			dashAPI(w, r, run, wantHost, constants.DASHBOARD_METHOD_POST, []string{constants.DASHBOARD_CMD_QUOTA, constants.DASHBOARD_FLAG_JSON, constants.DASHBOARD_FLAG_REFRESH})
			return
		case constants.DASHBOARD_ROUTE_API_ACTIONS:
			dashActions(w, r, cfg, wantHost)
			return
		case constants.DASHBOARD_ROUTE_API_ROLES:
			dashAPI(w, r, run, wantHost, constants.DASHBOARD_METHOD_GET, []string{"roles", "list", constants.DASHBOARD_FLAG_JSON})
			return
		case constants.DASHBOARD_ROUTE_API_SCHEDULES:
			dashAPI(w, r, run, wantHost, constants.DASHBOARD_METHOD_GET, []string{"schedule", constants.DASHBOARD_FLAG_JSON})
			return
		case constants.DASHBOARD_ROUTE_API_CONFIG:
			dashConfig(w, r, run, wantHost)
			return
		case constants.DASHBOARD_ROUTE_API_DETAIL:
			dashDetail(w, r, cfg, run, wantHost)
			return
		case constants.DASHBOARD_ROUTE_API_DO:
			dashDo(w, r, cfg, run, wantHost)
			return
		case constants.DASHBOARD_ROUTE_API_EVENTS:
			if r.Method != constants.DASHBOARD_METHOD_GET {
				dashMethodNotAllowed(w, constants.DASHBOARD_METHOD_GET)
				return
			}
			if ok, reason := Allowed(r.Method, r.Host, r.Header.Get("Origin"), r.Header.Get(constants.DASHBOARD_HEADER_FETCH_SITE), wantHost); !ok {
				dashWriteJSONError(w, http.StatusForbidden, reason, 0)
				return
			}
			serveHubEvents(w, r, hub, constants.DASHBOARD_PING_INTERVAL)
			return
		default:
			if strings.HasPrefix(r.URL.Path, constants.DASHBOARD_ROUTE_ASSETS_PREFIX) {
				dashWriteAssets(w, r, assets, wantHost)
				return
			}
			if r.Method != constants.DASHBOARD_METHOD_GET {
				dashMethodNotAllowed(w, constants.DASHBOARD_METHOD_GET)
				return
			}
			http.NotFound(w, r)
		}
	})
}

func dashAPI(w http.ResponseWriter, r *http.Request, run types.Runner, wantHost, method string, argv []string) {
	if r.Method != method {
		dashMethodNotAllowed(w, method)
		return
	}
	if ok, reason := Allowed(r.Method, r.Host, r.Header.Get("Origin"), r.Header.Get(constants.DASHBOARD_HEADER_FETCH_SITE), wantHost); !ok {
		dashWriteJSONError(w, http.StatusForbidden, reason, 0)
		return
	}
	stdout, stderr, code, err := run.Run(r.Context(), argv...)
	if err != nil {
		dashWriteJSONError(w, http.StatusBadGateway, err.Error(), 0)
		return
	}
	if code != 0 {
		dashWriteJSONError(w, http.StatusBadGateway, dashFirstLine(stderr), code)
		return
	}
	w.Header().Set("Content-Type", constants.DASHBOARD_CONTENT_TYPE_JSON)
	w.Header().Set("Cache-Control", constants.DASHBOARD_CACHE_CONTROL_NO_STORE)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(stdout)
}

func dashWriteIndex(w http.ResponseWriter, page []byte) {
	w.Header().Set("Content-Type", constants.DASHBOARD_CONTENT_TYPE_HTML)
	w.Header().Set("Cache-Control", constants.DASHBOARD_CACHE_CONTROL_NO_STORE)
	w.Header().Set(constants.DASHBOARD_HEADER_X_CONTENT_TYPE_OPTIONS, constants.DASHBOARD_VALUE_NOSNIFF)
	w.Header().Set(constants.DASHBOARD_HEADER_REFERRER_POLICY, constants.DASHBOARD_VALUE_REFERRER_NONE)
	w.Header().Set(constants.DASHBOARD_HEADER_X_FRAME_OPTIONS, constants.DASHBOARD_VALUE_FRAME_DENY)
	w.Header().Set(constants.DASHBOARD_HEADER_CONTENT_SECURITY_POLICY, constants.DASHBOARD_VALUE_CSP)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(page)
}

func dashMethodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
}

func dashWriteJSONError(w http.ResponseWriter, status int, msg string, exitCode int) {
	w.Header().Set("Content-Type", constants.DASHBOARD_CONTENT_TYPE_JSON)
	w.Header().Set("Cache-Control", constants.DASHBOARD_CACHE_CONTROL_NO_STORE)
	w.WriteHeader(status)
	payload := map[string]any{"error": msg}
	if exitCode != 0 {
		payload["exit_code"] = exitCode
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func dashFirstLine(stderr string) string {
	line, _, _ := strings.Cut(stderr, "\n")
	return line
}
