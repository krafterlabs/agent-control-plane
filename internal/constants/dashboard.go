package constants

import "time"

const (
	DASHBOARD_HEADER_X_ACP_TOKEN = "X-ACP-Token"

	DASHBOARD_DEFAULT_PORT = 6900

	DASHBOARD_PING_INTERVAL = 15 * time.Second

	DASHBOARD_RESTART_DELAY = 5 * time.Second

	DASHBOARD_SSE_SCANNER_MAX = 1 << 20

	DASHBOARD_ROUTE_INDEX      = "/"
	DASHBOARD_ROUTE_API_STATE  = "/api/state"
	DASHBOARD_ROUTE_API_GRAPH  = "/api/graph"
	DASHBOARD_ROUTE_API_EVENTS = "/api/events"

	DASHBOARD_CONTENT_TYPE_HTML = "text/html; charset=utf-8"
	DASHBOARD_CONTENT_TYPE_JSON = "application/json"
	DASHBOARD_CONTENT_TYPE_SSE  = "text/event-stream"

	DASHBOARD_CACHE_CONTROL_NO_STORE = "no-store"

	DASHBOARD_HEADER_X_CONTENT_TYPE_OPTIONS = "X-Content-Type-Options"
	DASHBOARD_VALUE_NOSNIFF                 = "nosniff"

	DASHBOARD_HEADER_REFERRER_POLICY = "Referrer-Policy"
	DASHBOARD_VALUE_REFERRER_NONE    = "no-referrer"

	DASHBOARD_HEADER_X_FRAME_OPTIONS = "X-Frame-Options"
	DASHBOARD_VALUE_FRAME_DENY       = "DENY"

	DASHBOARD_HEADER_CONTENT_SECURITY_POLICY = "Content-Security-Policy"
	DASHBOARD_VALUE_CSP                      = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

	DASHBOARD_CMD_STATE = "state"
	DASHBOARD_CMD_GRAPH = "graph"
	DASHBOARD_CMD_WATCH = "watch"
	DASHBOARD_FLAG_JSON = "--json"

	DASHBOARD_RUNNER_STDERR_LIMIT = 4096

	DASHBOARD_GUARD_REASON_HOST          = "host not allowed"
	DASHBOARD_GUARD_REASON_ORIGIN        = "origin not allowed"
	DASHBOARD_GUARD_REASON_TOKEN_MISSING = "token missing"
	DASHBOARD_GUARD_REASON_TOKEN_INVALID = "token invalid"

	DASHBOARD_METHOD_GET = "GET"

	DASHBOARD_SERVE_READ_HEADER_TIMEOUT = 10 * time.Second
	DASHBOARD_SERVE_SHUTDOWN_TIMEOUT    = 5 * time.Second

	DASHBOARD_WANT_HOST_PREFIX = "127.0.0.1"
	DASHBOARD_LOCALHOST        = "localhost"

	DASHBOARD_DEFAULT_LISTEN      = "127.0.0.1"
	DASHBOARD_WARN_NON_LOOPBACK   = "warning: the dashboard has no login besides its token; anyone who can reach ADDR and has the URL can control agents"
	DASHBOARD_TOKEN_BYTES         = 16
	DASHBOARD_ERR_PORT_IN_USE_FMT = "port %d is in use; pass --port or set dashboard.port"
	DASHBOARD_ERR_PORT_RANGE_FMT  = "port %d outside 1..65535"
	DASHBOARD_ERR_OPEN_BROWSER    = "could not open a browser; open the URL yourself"
	DASHBOARD_USAGE               = "usage: acp dashboard [--port N] [--listen ADDR] [--open] [--json]"
)
