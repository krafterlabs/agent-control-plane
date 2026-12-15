package update

import "errors"

const UPDATE_REPO = "krafterlabs/agent-control-plane"

const UPDATE_LATEST_URL = "https://github.com/" + UPDATE_REPO + "/releases/latest"

const UPDATE_DOWNLOAD_BASE = "https://github.com/" + UPDATE_REPO + "/releases/download/"

const UPDATE_USER_AGENT = "acp-update"

var ERR_CHECKSUM_MISMATCH = errors.New("update: checksum mismatch")
