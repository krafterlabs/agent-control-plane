package tui

const (
	ModeWide Mode = iota
	ModeMedium
	ModeNarrow
	ModeTiny
)

const (
	paneAgents pane = iota
	paneQueue
	paneHealth
)

const activityMinWidth = 44

const treeMaxRails = 4
