package tmux

import "time"

const sessionPrefix = "acp-"

var fallbackDirs = []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin"}

const pasteBufferPrefix = "acp-msg-"

const submitDelay = 200 * time.Millisecond
