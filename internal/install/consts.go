package install

import (
	"errors"

	"acp/internal/constants"
)

var ErrLocked = errors.New("install: another setup is running")

var ErrConflict = errors.New("install: conflicts found, nothing written")

const acpHookPrefix = "acp hook "

const installedHookPrefix = `"$HOME/.local/bin/acp" hook `

const binaryRel = constants.INSTALL_BINARY_REL

const hookNeverBlocks = " || true"
