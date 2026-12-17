package tui

import "time"

const (
	ModeWide Mode = iota
	ModeMedium
	ModeNarrow
	ModeTiny
)

const (
	BUCKET_ACTIVE  = "active"
	BUCKET_DONE    = "done"
	BUCKET_DROPPED = "dropped"
	BUCKET_FAILED  = "failed"
	BUCKET_ALL     = "all"
)

const (
	VIEW_AGENTS = ""
	VIEW_GRAPH  = "graph"
	VIEW_SETUP  = "setup"
	VIEW_CONFIG = "config"
)

const (
	DETAIL_SPLIT_MIN_WIDTH = 150
	TREE_MAX_RAILS         = 4
	SUB_ID_WIDTH           = 8
	GRAPH_GAP              = 6
	GRAPH_BOX_MIN          = 24
	GRAPH_BOX_MAX          = 42
	GRAPH_PAN              = 12
	GRAPH_BOX_HEIGHT       = 5
	GRAPH_OWNER_DEPTH      = 16
	GRAPH_GRID_MIN         = 4
	GRAPH_GRID_GAP         = 2
	GRAPH_GRID_MAX         = 4
	GRAPH_BOX_GRID         = 34
	QUOTA_OLD_AFTER        = 15 * time.Minute
)

var (
	BUCKETS = []struct{ key, title, state string }{
		{BUCKET_ACTIVE, "Active", ""},
		{BUCKET_DONE, "Done", "closed"},
		{BUCKET_DROPPED, "Dropped", "dropped"},
		{BUCKET_FAILED, "Failed", "failed"},
		{BUCKET_ALL, "All", ""},
	}
	VIEWS     = []struct{ key, title string }{{VIEW_AGENTS, "Agents"}, {VIEW_GRAPH, "Graph"}, {VIEW_SETUP, "Setup"}, {VIEW_CONFIG, "Config"}}
	APP_NAMES = map[string]string{
		"claude": "Claude Code", "codex": "Codex", "gemini": "Gemini", "agy": "Antigravity", "cursor": "Cursor",
	}
)
