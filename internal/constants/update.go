package constants

import (
	"errors"
	"time"
)

const (
	UPDATE_REPO             = "krafterlabs/agent-control-plane"
	UPDATE_LATEST_URL       = "https://github.com/" + UPDATE_REPO + "/releases/latest"
	UPDATE_DOWNLOAD_BASE    = "https://github.com/" + UPDATE_REPO + "/releases/download/"
	UPDATE_USER_AGENT       = "acp-update"
	UPDATE_MAX_DOWNLOAD     = 128 << 20
	UPDATE_HTTP_TIMEOUT     = 15 * time.Second
	UPDATE_DOWNLOAD_TIMEOUT = 10 * time.Minute
	UPDATE_CACHE_FILE       = "update-check.json"
	BREW_FORMULA            = "krafterlabs/tap/acp"
	BREW_DONE_MSG           = "updated acp through Homebrew"
	UPDATE_WARN_SETUP_FMT   = "warning: the new acp could not refresh the installed files: %v; run acp setup -g"
)

var ERR_UPDATE_CHECKSUM_MISMATCH = errors.New("update: checksum mismatch")

var BREW_PREFIXES = []string{"/opt/homebrew", "/usr/local", "/home/linuxbrew/.linuxbrew"}
