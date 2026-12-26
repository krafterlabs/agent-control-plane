package constants

import "time"

const (
	DASHBOARD_DEFAULT_PORT = 6900

	DASHBOARD_PING_INTERVAL = 15 * time.Second

	DASHBOARD_RESTART_DELAY = 5 * time.Second

	DASHBOARD_SSE_SCANNER_MAX = 1 << 20

	DASHBOARD_ROUTE_INDEX         = "/"
	DASHBOARD_ROUTE_ASSETS_PREFIX = "/assets/"
	DASHBOARD_ROUTE_API_STATE     = "/api/state"
	DASHBOARD_ROUTE_API_GRAPH     = "/api/graph"
	DASHBOARD_ROUTE_API_EVENTS    = "/api/events"
	DASHBOARD_ROUTE_API_QUOTA     = "/api/quota"
	DASHBOARD_ROUTE_API_REFRESH   = "/api/quota/refresh"

	DASHBOARD_ROUTE_API_ACTIONS   = "/api/actions"
	DASHBOARD_ROUTE_API_DO        = "/api/do"
	DASHBOARD_ROUTE_API_CONFIG    = "/api/config"
	DASHBOARD_ROUTE_API_DETAIL    = "/api/detail"
	DASHBOARD_ACTION_SETTING      = "setting"
	DASHBOARD_ACTION_UNSET        = "unset"
	DASHBOARD_ACTION_UNSCHEDULE   = "schedule-remove"
	DASHBOARD_ROUTE_API_SCHEDULES = "/api/schedules"
	DASHBOARD_TICK_INTERVAL       = time.Minute
	DASHBOARD_WORD_PATTERN        = `^[A-Za-z0-9][A-Za-z0-9._/-]*$`
	DASHBOARD_ACTION_ROLE_ADD     = "role-add"
	DASHBOARD_ACTION_ROLE_DEL     = "role-remove"
	DASHBOARD_ROUTE_API_ROLES     = "/api/roles"
	DASHBOARD_REMOVABLE_KEYS      = `^profiles::N$`
	DASHBOARD_SETTABLE_KEYS       = `^(retention_days|keep_awake|default_role|review_required|dashboard::(port|theme|density|notify)|usage::enabled|usage::providers::N::window_tokens|native::advisor::(enabled|max_calls_per_task)|native::subagents::mode|providers::N::(enabled|opt_in|max_sessions|quota_ceiling_pct|stop_ceiling_pct|quota_source)|profiles::N(::(provider|model|model_ref|effort|access|weekly_ceiling_pct|max_minutes))?|routes::N(::(small|normal|complex))?|scoring::complex_at_impact|scoring::(dimensions|bands)::N|models::N)$`
	DASHBOARD_SETTABLE_NAME       = `[a-z0-9_.-]+`
	DASHBOARD_HEADER_CODE         = "X-Acp-Code"
	DASHBOARD_GUARD_REASON_CODE   = "actions need the link printed by acp dashboard --actions"
	DASHBOARD_ERR_ACTION          = "that action is missing or has a bad field"
	DASHBOARD_ACTION_MAX_BYTES    = 64 << 10
	DASHBOARD_CODE_BYTES          = 16
	DASHBOARD_EXIT_QUEUED         = 3
	DASHBOARD_BRIEF_PATTERN       = "acp-brief-*.md"
	DASHBOARD_DEFAULT_REASON      = "from the dashboard"
	DASHBOARD_ACTION_REVIEW       = "review"
	DASHBOARD_REVIEW_ROLE         = "code-reviewer"
	DASHBOARD_ACTION_PAUSE        = "pause"
	DASHBOARD_ACTION_RESUME       = "resume"
	DASHBOARD_ACTION_PRIORITY     = "priority"
	DASHBOARD_ACTION_QUEUE_PAUSE  = "queue-pause"
	DASHBOARD_ACTION_QUEUE_RESUME = "queue-resume"
	DASHBOARD_ACTION_ACCEPT       = "accept"
	DASHBOARD_ACTION_FAIL         = "fail"
	DASHBOARD_ACTION_STOP         = "stop"
	DASHBOARD_ACTION_REWORK       = "rework"
	DASHBOARD_ACTION_SEND         = "send"
	DASHBOARD_ACTION_LAUNCH       = "launch"
	DASHBOARD_ERR_ACTIONS_MODE    = "--actions cannot be used with --open or --ensure: open the printed link yourself"

	DASHBOARD_CONTENT_TYPE_HTML  = "text/html; charset=utf-8"
	DASHBOARD_CONTENT_TYPE_JSON  = "application/json"
	DASHBOARD_CONTENT_TYPE_SSE   = "text/event-stream"
	DASHBOARD_CONTENT_TYPE_JS    = "text/javascript"
	DASHBOARD_CONTENT_TYPE_CSS   = "text/css"
	DASHBOARD_CONTENT_TYPE_WOFF2 = "font/woff2"
	DASHBOARD_CONTENT_TYPE_SVG   = "image/svg+xml"

	DASHBOARD_CACHE_CONTROL_NO_STORE  = "no-store"
	DASHBOARD_CACHE_CONTROL_IMMUTABLE = "public, max-age=31536000, immutable"

	DASHBOARD_HEADER_X_CONTENT_TYPE_OPTIONS = "X-Content-Type-Options"
	DASHBOARD_VALUE_NOSNIFF                 = "nosniff"

	DASHBOARD_HEADER_REFERRER_POLICY = "Referrer-Policy"
	DASHBOARD_VALUE_REFERRER_NONE    = "no-referrer"

	DASHBOARD_HEADER_X_FRAME_OPTIONS = "X-Frame-Options"
	DASHBOARD_VALUE_FRAME_DENY       = "DENY"

	DASHBOARD_HEADER_CONTENT_SECURITY_POLICY = "Content-Security-Policy"
	DASHBOARD_VALUE_CSP                      = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

	DASHBOARD_CMD_STATE    = "state"
	DASHBOARD_CMD_GRAPH    = "graph"
	DASHBOARD_CMD_WATCH    = "watch"
	DASHBOARD_CMD_QUOTA    = "quota"
	DASHBOARD_FLAG_JSON    = "--json"
	DASHBOARD_FLAG_FOLLOW  = "--follow"
	DASHBOARD_FLAG_REFRESH = "--refresh"

	DASHBOARD_RUNNER_STDERR_LIMIT = 4096
	DASHBOARD_RUNNER_WAIT_DELAY   = time.Second
	DASHBOARD_ACTION_TIMEOUT      = 2 * time.Minute
	DASHBOARD_HUB_BACKLOG         = 500
	DASHBOARD_HUB_TAB_BUFFER      = 1024

	DASHBOARD_GUARD_REASON_HOST   = "host not allowed"
	DASHBOARD_GUARD_REASON_ORIGIN = "origin not allowed"

	DASHBOARD_METHOD_GET        = "GET"
	DASHBOARD_METHOD_HEAD       = "HEAD"
	DASHBOARD_PROBE_TIMEOUT     = 2 * time.Second
	DASHBOARD_HEADER_FETCH_SITE = "Sec-Fetch-Site"
	DASHBOARD_SITE_SAME         = "same-origin"
	DASHBOARD_SITE_NONE         = "none"
	DASHBOARD_METHOD_POST       = "POST"

	DASHBOARD_SERVE_READ_HEADER_TIMEOUT = 10 * time.Second
	DASHBOARD_SERVE_SHUTDOWN_TIMEOUT    = 5 * time.Second

	DASHBOARD_WANT_HOST_PREFIX = "127.0.0.1"
	DASHBOARD_LOCALHOST        = "localhost"

	DASHBOARD_ERR_PORT_IN_USE_FMT   = "port %d is in use; pass --port or set dashboard.port"
	DASHBOARD_ERR_PORT_RANGE_FMT    = "port %d outside 1..65535"
	DASHBOARD_ERR_OPEN_BROWSER      = "could not open a browser; open the URL yourself"
	DASHBOARD_USAGE                 = "usage: acp dashboard [--port N] [--open] [--json] [--actions] [--ensure] [--stop]"
	DASHBOARD_STATE_FILE            = "dashboard.json"
	DASHBOARD_ENSURE_POLL_INTERVAL  = 100 * time.Millisecond
	DASHBOARD_ENSURE_POLL_TIMEOUT   = 5 * time.Second
	DASHBOARD_ERR_DID_NOT_START_FMT = "dashboard did not start (port %d in use?)"
	DASHBOARD_LOCK_TIMEOUT          = 20 * time.Second
	DASHBOARD_STOP_TIMEOUT          = 3 * time.Second
	DASHBOARD_BUILD_HASH_BYTES      = 6
	DASHBOARD_ERR_DID_NOT_STOP_FMT  = "the running dashboard (pid %d) is from another acp build and did not stop; stop it with kill %d and run again"
	DASHBOARD_ERR_NOT_ANSWERING_FMT = "the dashboard (pid %d) is not answering on port %d; run again, or stop it with kill %d"
	DASHBOARD_STOPPED               = "stopped the dashboard"
	DASHBOARD_ERR_LOCKED            = "another acp is starting or stopping the dashboard; run again"
	DASHBOARD_ERR_PORT_HELD_FMT     = "port %d is held by a process acp cannot confirm is its dashboard, probably one from an older acp; stop it with kill $(lsof -ti tcp:%d -sTCP:LISTEN)"
	DASHBOARD_WARN_RESTART_FMT      = "warning: could not restart the dashboard on the new acp: %v; then start it with acp dashboard --ensure"
	DASHBOARD_RESTARTED_FMT         = "restarted dashboard %s"
)

var (
	DASHBOARD_THEMES    = []string{"dark", "light", "auto"}
	DASHBOARD_DENSITIES = []string{"compact", "comfortable"}
)
