package constants

import "time"

const (
	KEEP_AWAKE_ASK        = "ask"
	KEEP_AWAKE_YES        = "yes"
	KEEP_AWAKE_NO         = "no"
	POWER_CAFFEINATE      = "caffeinate"
	POWER_SYSTEMD_INHIBIT = "systemd-inhibit"
	POWER_PMSET           = "pmset"
	POWER_SUPPLY_DIR      = "/sys/class/power_supply"
	POWER_PMSET_BATTERY   = "'Battery Power'"
	POWER_INHIBIT_WHY     = "acp worker running"
	POWER_KEEP_AWAKE_ASK  = "Keep the computer awake while acp workers run? Sleep pauses them; a shutdown or a dead battery ends them. [Y/n] "
	POWER_BATTERY_HINT    = "acp: on battery with keep_awake %q; if the computer sleeps the workers pause, and a dead battery ends them (acp config set keep_awake yes)"
	POWER_DOCTOR_CHECK    = "keep awake"
	POWER_REFUSED         = "keep_awake yes, but this session cannot block sleep; workers may run without it"
	POWER_PROBE_TIMEOUT   = 5 * time.Second
	POWER_SHELL           = "/bin/sh"
	POWER_SHELL_NAME      = "acp-keep-awake"
	POWER_INHIBIT_SCRIPT  = `secs=$1 whats=$2 tool=$3 why=$4; shift 4
for what in $whats; do
	if timeout "$secs" "$tool" --no-ask-password --what="$what" --who=acp --why="$why" true </dev/null >/dev/null 2>&1; then
		exec "$tool" --no-ask-password --what="$what" --who=acp --why="$why" -- "$@"
	fi
done
exec "$@"`
)

var POWER_INHIBIT_WHATS = []string{"idle:sleep", "idle"}

var KEEP_AWAKE_MODES = []string{KEEP_AWAKE_ASK, KEEP_AWAKE_YES, KEEP_AWAKE_NO}
