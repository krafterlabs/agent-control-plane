package constants

const (
	HOME_DIR            = ".acp"
	HOME_CONFIG_FILE    = "config.yml"
	HOME_LEDGER_FILE    = "acp.db"
	HOME_MIGRATE_PREFIX = ".acp-migrate-"
	HOME_LEGACY_NAME    = "acp"
	HOME_LEGACY_CONFIG  = ".config"
	HOME_LEGACY_STATE   = ".local/state"
	HOME_LEDGER_TRIES   = 5
)

var HOME_LEDGER_SUFFIXES = []string{"", "-wal", "-shm"}
