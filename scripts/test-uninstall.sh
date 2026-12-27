#!/bin/sh
set -eu
unset CLAUDE_CONFIG_DIR ZDOTDIR XDG_CONFIG_HOME XDG_STATE_HOME ACP_HOME ACP_INSTALL_HOME ACP_INSTALL_DIR

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
uninstaller="$root/uninstall.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() {
	printf 'FAIL: %s\n' "$*" >&2
	exit 1
}

make_fake_acp() {
	dest=$1
	log=$2
	rc=${3:-0}
	mkdir -p "$(dirname "$dest")"
	cat >"$dest" <<EOF
#!/bin/sh
printf '%s\n' "\$*" >>"$log"
exit $rc
EOF
	chmod 0755 "$dest"
}

make_fake_tmux() {
	dest=$1
	log=$2
	has_server=${3:-1}
	mkdir -p "$(dirname "$dest")"
	cat >"$dest" <<EOF
#!/bin/sh
printf '%s\n' "\$*" >>"$log"
case "\$*" in
"-L acp list-sessions")
	exit $has_server
	;;
"-L acp kill-server")
	exit 0
	;;
*)
	exit 1
	;;
esac
EOF
	chmod 0755 "$dest"
}

assert_tmux_only_acp() {
	log=$1
	[ -s "$log" ] || fail "expected tmux calls in $log"
	while IFS= read -r line; do
		case "$line" in
		"-L acp list-sessions" | "-L acp kill-server") ;;
		*) fail "tmux touched unexpected target: $line" ;;
		esac
	done <"$log"
}

help_out=$(sh "$uninstaller" --help) || fail "--help exited non-zero"
for tok in "--yes" "--dry-run" "--purge" "ACP_INSTALL_DIR" "ACP_HOME" "XDG_CONFIG_HOME" "XDG_STATE_HOME"; do
	case "$help_out" in
	*"$tok"*) ;;
	*) fail "--help missing $tok" ;;
	esac
done

bad_rc=0
sh "$uninstaller" --bogus-flag >/dev/null 2>&1 || bad_rc=$?
[ "$bad_rc" -eq 2 ] || fail "unknown flag returned $bad_rc, want 2"

dry_dir="$tmp/dry"
dry_home="$dry_dir/home"
dry_bin="$dry_dir/bin"
dry_cfg="$dry_dir/acp/config"
dry_state="$dry_dir/acp/state"
dry_acp_log="$dry_dir/acp.log"
dry_tmux_log="$dry_dir/tmux.log"
mkdir -p "$dry_home" "$dry_cfg" "$dry_state/briefs" "$dry_state/logs" "$dry_dir/fakebin"
make_fake_acp "$dry_bin/acp" "$dry_acp_log" 0
make_fake_tmux "$dry_dir/fakebin/tmux" "$dry_tmux_log" 0
: >"$dry_bin/.acp.prev"
: >"$dry_cfg/config.yml"
: >"$dry_state/acp.db"
: >"$dry_state/briefs/T1.md"
: >"$dry_state/logs/acp.log"

dry_out=$(
	PATH="$dry_dir/fakebin:$PATH" \
	HOME="$dry_home" \
	ACP_INSTALL_DIR="$dry_bin" \
	ACP_HOME="$dry_dir/acp" \
	sh "$uninstaller" --dry-run --purge </dev/null
) || fail "--dry-run failed"

case "$dry_out" in *"$dry_bin/acp"*) ;; *) fail "dry-run missing binary path" ;; esac
case "$dry_out" in *"$dry_dir/acp (ACP data)"*) ;; *) fail "dry-run missing ACP data path" ;; esac
[ -x "$dry_bin/acp" ] || fail "dry-run removed binary"
[ -e "$dry_bin/.acp.prev" ] || fail "dry-run removed .acp.prev"
[ -e "$dry_cfg/config.yml" ] || fail "dry-run removed config"
[ -e "$dry_state/acp.db" ] || fail "dry-run removed state"
[ ! -e "$dry_acp_log" ] || fail "dry-run invoked acp"
[ ! -e "$dry_tmux_log" ] || fail "dry-run invoked tmux"

nonint_rc=0
PATH="$dry_dir/fakebin:$PATH" \
HOME="$dry_home" \
ACP_INSTALL_DIR="$dry_bin" \
ACP_HOME="$dry_dir/acp" \
sh "$uninstaller" </dev/null >/dev/null 2>"$tmp/nonint.err" || nonint_rc=$?
[ "$nonint_rc" -eq 1 ] || fail "non-interactive without --yes returned $nonint_rc, want 1"
grep -q -- "--yes" "$tmp/nonint.err" || fail "non-interactive refusal did not mention --yes"
[ -x "$dry_bin/acp" ] || fail "non-interactive refusal removed binary"
[ ! -e "$dry_acp_log" ] || fail "non-interactive refusal invoked acp"
[ ! -e "$dry_tmux_log" ] || fail "non-interactive refusal invoked tmux"

nonint_purge_rc=0
PATH="$dry_dir/fakebin:$PATH" \
HOME="$dry_home" \
ACP_INSTALL_DIR="$dry_bin" \
ACP_HOME="$dry_dir/acp" \
sh "$uninstaller" --purge </dev/null >/dev/null 2>&1 || nonint_purge_rc=$?
[ "$nonint_purge_rc" -eq 1 ] || fail "non-interactive --purge without --yes returned $nonint_purge_rc, want 1"
[ -e "$dry_cfg/config.yml" ] || fail "non-interactive --purge without --yes removed config"

yes_dir="$tmp/yes"
yes_home="$yes_dir/home"
yes_bin="$yes_dir/bin"
yes_cfg="$yes_dir/xdg-cfg/acp"
yes_state="$yes_dir/xdg-state/acp"
yes_acp_log="$yes_dir/acp.log"
yes_tmux_log="$yes_dir/tmux.log"
mkdir -p "$yes_home" "$yes_cfg/roles" "$yes_state/briefs" "$yes_state/logs" "$yes_dir/fakebin"
make_fake_acp "$yes_bin/acp" "$yes_acp_log" 0
make_fake_tmux "$yes_dir/fakebin/tmux" "$yes_tmux_log" 0
: >"$yes_bin/.acp.prev"
: >"$yes_bin/.acp.12345"
: >"$yes_bin/other-tool"
: >"$yes_cfg/config.yml"
: >"$yes_cfg/roles/custom.md"
: >"$yes_state/acp.db"
: >"$yes_state/briefs/T1.md"
: >"$yes_state/logs/acp.log"

yes_out=$(
	env -u ACP_HOME \
		PATH="$yes_dir/fakebin:$PATH" \
		HOME="$yes_home" \
		ACP_INSTALL_DIR="$yes_bin" \
		XDG_CONFIG_HOME="$yes_dir/xdg-cfg" \
		XDG_STATE_HOME="$yes_dir/xdg-state" \
		sh "$uninstaller" --yes </dev/null
) || fail "--yes failed: $yes_out"

[ ! -e "$yes_bin/acp" ] || fail "--yes did not remove binary"
[ ! -e "$yes_bin/.acp.prev" ] || fail "--yes did not remove .acp.prev"
[ ! -e "$yes_bin/.acp.12345" ] || fail "--yes did not remove .acp.* leftover"
[ -e "$yes_bin/other-tool" ] || fail "--yes removed unrelated file in bin dir"
[ -e "$yes_cfg/config.yml" ] || fail "--yes without --purge removed config"
[ -e "$yes_cfg/roles/custom.md" ] || fail "--yes without --purge removed roles"
[ -e "$yes_state/acp.db" ] || fail "--yes without --purge removed state db"
[ -e "$yes_state/briefs/T1.md" ] || fail "--yes without --purge removed briefs"
[ -e "$yes_state/logs/acp.log" ] || fail "--yes without --purge removed logs"
case "$yes_out" in *"$yes_cfg"*) ;; *) fail "--yes output did not print kept config path" ;; esac
case "$yes_out" in *"$yes_state"*) ;; *) fail "--yes output did not print kept state path" ;; esac
grep -q -- "^dashboard --stop$" "$yes_acp_log" || fail "dashboard was not stopped"
grep -q -- "setup --rollback -g" "$yes_acp_log" || fail "rollback was not called with -g: $(cat "$yes_acp_log")"
assert_tmux_only_acp "$yes_tmux_log"
grep -q -- "^-L acp kill-server$" "$yes_tmux_log" || fail "kill-server was not called for acp socket"

purge_dir="$tmp/purge-xdg"
purge_home="$purge_dir/home"
purge_bin="$purge_dir/bin"
purge_cfg="$purge_dir/xdg-cfg/acp"
purge_state="$purge_dir/xdg-state/acp"
purge_acp_log="$purge_dir/acp.log"
purge_tmux_log="$purge_dir/tmux.log"
mkdir -p "$purge_home/.acp/briefs" "$purge_cfg" "$purge_state/briefs" "$purge_state/logs" "$purge_dir/xdg-cfg/other" "$purge_dir/fakebin"
: >"$purge_home/.acp/acp.db"
make_fake_acp "$purge_bin/acp" "$purge_acp_log" 0
make_fake_tmux "$purge_dir/fakebin/tmux" "$purge_tmux_log" 1
: >"$purge_cfg/config.yml"
: >"$purge_dir/xdg-cfg/other/keep"
: >"$purge_state/acp.db"
: >"$purge_state/briefs/T2.md"
: >"$purge_state/logs/acp.log"

env -u ACP_HOME \
	PATH="$purge_dir/fakebin:$PATH" \
	HOME="$purge_home" \
	ACP_INSTALL_DIR="$purge_bin" \
	XDG_CONFIG_HOME="$purge_dir/xdg-cfg" \
	XDG_STATE_HOME="$purge_dir/xdg-state" \
	sh "$uninstaller" --yes --purge </dev/null >/dev/null || fail "--purge (XDG) failed"

[ ! -e "$purge_bin/acp" ] || fail "--purge did not remove binary"
[ ! -e "$purge_cfg" ] || fail "--purge did not remove XDG config dir"
[ ! -e "$purge_state" ] || fail "--purge did not remove XDG state dir"
[ ! -e "$purge_home/.acp" ] || fail "--purge did not remove ~/.acp"
[ -d "$purge_home" ] || fail "--purge removed HOME"
[ -e "$purge_dir/xdg-cfg/other/keep" ] || fail "--purge touched sibling XDG config dir"
if grep -q -- "kill-server" "$purge_tmux_log"; then
	fail "kill-server called when no acp tmux server was running"
fi

ah_dir="$tmp/purge-acphome"
ah_home="$ah_dir/home"
ah_bin="$ah_dir/bin"
ah_root="$ah_dir/acp-home"
ah_acp_log="$ah_dir/acp.log"
ah_tmux_log="$ah_dir/tmux.log"
mkdir -p "$ah_home" "$ah_root/config" "$ah_root/state/briefs" "$ah_root/state/logs" "$ah_dir/fakebin"
make_fake_acp "$ah_bin/acp" "$ah_acp_log" 0
make_fake_tmux "$ah_dir/fakebin/tmux" "$ah_tmux_log" 0
: >"$ah_root/config/config.yml"
: >"$ah_root/state/acp.db"
: >"$ah_root/state/briefs/T3.md"
: >"$ah_root/state/logs/acp.log"
mkdir -p "$ah_root/briefs"
: >"$ah_root/config.yml"
: >"$ah_root/acp.db"
: >"$ah_root/briefs/T4.md"
: >"$ah_root/not-ours"
mkdir -p "$ah_root/quota" "$ah_root/worktrees"
: >"$ah_root/quota/claude-statusline.json"
: >"$ah_root/cost-cache.json"
: >"$ah_root/config.yml.lock"
: >"$ah_root/dashboard.json"
: >"$ah_root/dashboard.json.lock"

PATH="$ah_dir/fakebin:$PATH" \
HOME="$ah_home" \
ACP_INSTALL_DIR="$ah_bin" \
ACP_HOME="$ah_root" \
sh "$uninstaller" --yes --purge </dev/null >/dev/null || fail "--purge (ACP_HOME) failed"

for gone in config state config.yml acp.db briefs quota worktrees cost-cache.json config.yml.lock dashboard.json dashboard.json.lock; do
	[ ! -e "$ah_root/$gone" ] || fail "--purge did not remove ACP_HOME/$gone"
done
[ -e "$ah_root/not-ours" ] || fail "--purge removed a file ACP does not own from ACP_HOME"

foreign_dir="$tmp/purge-foreign"
foreign_root="$foreign_dir/projects"
mkdir -p "$foreign_dir/home" "$foreign_dir/bin" "$foreign_root/roles" "$foreign_root/briefs" "$foreign_root/install" "$foreign_dir/fakebin"
make_fake_acp "$foreign_dir/bin/acp" "$foreign_dir/acp.log" 0
make_fake_tmux "$foreign_dir/fakebin/tmux" "$foreign_dir/tmux.log" 1
: >"$foreign_root/roles/precious"
: >"$foreign_root/briefs/precious"
foreign_rc=0
PATH="$foreign_dir/fakebin:$PATH" \
HOME="$foreign_dir/home" \
ACP_INSTALL_DIR="$foreign_dir/bin" \
ACP_HOME="$foreign_root" \
sh "$uninstaller" --yes --purge </dev/null >/dev/null 2>"$tmp/foreign.err" || foreign_rc=$?
[ "$foreign_rc" -eq 1 ] || fail "purge of an ACP_HOME without acp.db or config.yml returned $foreign_rc, want 1"
grep -q "not an ACP directory" "$tmp/foreign.err" || fail "foreign ACP_HOME refusal message missing"
[ -e "$foreign_root/roles/precious" ] || fail "purge removed roles/ from a non-ACP directory"
[ -e "$foreign_root/briefs/precious" ] || fail "purge removed briefs/ from a non-ACP directory"
[ -d "$foreign_root/install" ] || fail "purge removed install/ from a non-ACP directory"
[ -d "$ah_home" ] || fail "--purge (ACP_HOME) touched HOME"

miss_dir="$tmp/missing-bin"
miss_home="$miss_dir/home"
miss_bin="$miss_dir/bin"
miss_root="$miss_dir/acp-home"
miss_tmux_log="$miss_dir/tmux.log"
mkdir -p "$miss_home" "$miss_bin" "$miss_root/config" "$miss_root/state" "$miss_dir/fakebin"
make_fake_tmux "$miss_dir/fakebin/tmux" "$miss_tmux_log" 0
: >"$miss_bin/.acp.prev"
: >"$miss_root/config/config.yml"
: >"$miss_root/state/acp.db"

miss_rc=0
PATH="$miss_dir/fakebin:$PATH" \
HOME="$miss_home" \
ACP_INSTALL_DIR="$miss_bin" \
ACP_HOME="$miss_root" \
sh "$uninstaller" --yes --purge </dev/null >/dev/null 2>"$tmp/miss.err" || miss_rc=$?
[ "$miss_rc" -eq 1 ] || fail "missing binary returned $miss_rc, want 1"
grep -q "not found" "$tmp/miss.err" || fail "missing binary error message missing"
[ ! -e "$miss_bin/.acp.prev" ] || fail "missing binary did not clean .acp.prev"
[ ! -e "$miss_root/config" ] || fail "missing binary did not clean config with --purge"
[ ! -e "$miss_root/state" ] || fail "missing binary did not clean state with --purge"
assert_tmux_only_acp "$miss_tmux_log"

rfail_dir="$tmp/rollback-fail"
rfail_home="$rfail_dir/home"
rfail_bin="$rfail_dir/bin"
rfail_root="$rfail_dir/acp-home"
rfail_acp_log="$rfail_dir/acp.log"
rfail_tmux_log="$rfail_dir/tmux.log"
mkdir -p "$rfail_home" "$rfail_bin" "$rfail_root/config" "$rfail_root/state" "$rfail_dir/fakebin"
make_fake_acp "$rfail_bin/acp" "$rfail_acp_log" 1
make_fake_tmux "$rfail_dir/fakebin/tmux" "$rfail_tmux_log" 0
: >"$rfail_root/config/config.yml"
: >"$rfail_root/state/acp.db"

rfail_rc=0
PATH="$rfail_dir/fakebin:$PATH" \
HOME="$rfail_home" \
ACP_INSTALL_DIR="$rfail_bin" \
ACP_HOME="$rfail_root" \
sh "$uninstaller" --yes --purge </dev/null >/dev/null 2>"$tmp/rfail.err" || rfail_rc=$?
[ "$rfail_rc" -eq 1 ] || fail "rollback failure returned $rfail_rc, want 1"
grep -q "rollback failed" "$tmp/rfail.err" || fail "rollback failure error message missing"
[ -x "$rfail_bin/acp" ] || fail "rollback failure removed the binary needed to finish"
[ -e "$rfail_root/config" ] || fail "rollback failure purged config"
[ -e "$rfail_root/state" ] || fail "rollback failure purged the rollback records"
[ ! -e "$rfail_tmux_log" ] || fail "rollback failure went on to stop tmux"

for stop_case in "flag provided but not defined: -stop" "port 6900 is held by a process acp cannot confirm is its dashboard"; do
	stop_dir=$(mktemp -d "$tmp/stop.XXXXXX")
	mkdir -p "$stop_dir/home" "$stop_dir/bin"
	cat >"$stop_dir/bin/acp" <<EOF
#!/bin/sh
case "\$*" in
"dashboard --stop")
	printf '%s\n' "$stop_case" >&2
	exit 1
	;;
esac
EOF
	chmod 0755 "$stop_dir/bin/acp"
	HOME="$stop_dir/home" ACP_INSTALL_DIR="$stop_dir/bin" PATH="$rfail_dir/fakebin:$PATH" \
		sh "$uninstaller" --yes </dev/null >/dev/null 2>"$stop_dir/err" || fail "an unstoppable dashboard blocked uninstall: $(cat "$stop_dir/err")"
	grep -q "dashboard may still be running" "$stop_dir/err" || fail "a failed dashboard stop was hidden ($stop_case): $(cat "$stop_dir/err")"
	grep -q -e "-sTCP:LISTEN" "$stop_dir/err" || fail "the suggested kill would also hit clients of the port: $(cat "$stop_dir/err")"
done

safe_home="$tmp/safe-home"
mkdir -p "$safe_home"
: >"$safe_home/keep"

for bad_dir in "" "/" "$safe_home"; do
	rc=0
	HOME="$safe_home" ACP_INSTALL_DIR="$bad_dir" sh "$uninstaller" --yes </dev/null >/dev/null 2>&1 || rc=$?
	[ "$rc" -eq 1 ] || fail "unsafe ACP_INSTALL_DIR='$bad_dir' returned $rc, want 1"
	rc=0
	HOME="$safe_home" ACP_INSTALL_DIR="$tmp/unused-bin" ACP_HOME="$bad_dir" sh "$uninstaller" --yes --purge </dev/null >/dev/null 2>&1 || rc=$?
	[ "$rc" -eq 1 ] || fail "unsafe ACP_HOME='$bad_dir' returned $rc, want 1"
done

for bad_xdg in "/" "$safe_home"; do
	rc=0
	env -u ACP_HOME HOME="$safe_home" ACP_INSTALL_DIR="$tmp/unused-bin" XDG_CONFIG_HOME="$bad_xdg" sh "$uninstaller" --yes --purge </dev/null >/dev/null 2>&1 || rc=$?
	[ "$rc" -eq 1 ] || fail "unsafe XDG_CONFIG_HOME='$bad_xdg' returned $rc, want 1"
	rc=0
	env -u ACP_HOME HOME="$safe_home" ACP_INSTALL_DIR="$tmp/unused-bin" XDG_STATE_HOME="$bad_xdg" sh "$uninstaller" --yes --purge </dev/null >/dev/null 2>&1 || rc=$?
	[ "$rc" -eq 1 ] || fail "unsafe XDG_STATE_HOME='$bad_xdg' returned $rc, want 1"
done

rel_out=$(cd "$tmp" && env -u ACP_HOME HOME="$safe_home" ACP_INSTALL_DIR="$tmp/unused-bin" XDG_CONFIG_HOME="rel" sh "$uninstaller" --dry-run --purge </dev/null) || fail "relative XDG_CONFIG_HOME was not ignored"
case "$rel_out" in *"$safe_home/.acp (ACP data)"*) ;; *) fail "dry-run with relative XDG lacks ~/.acp: $rel_out" ;; esac
rc=0
(cd "$tmp" && HOME="$safe_home" ACP_INSTALL_DIR="$tmp/unused-bin" ACP_HOME="relhome" sh "$uninstaller" --dry-run --purge </dev/null >/dev/null 2>&1) || rc=$?
[ "$rc" -eq 1 ] || fail "relative ACP_HOME returned $rc, want 1"

def_dir="$tmp/default-paths"
def_home="$def_dir/home"
def_acp_log="$def_dir/acp.log"
def_tmux_log="$def_dir/tmux.log"
mkdir -p "$def_home/.local/bin" "$def_home/.config/acp" "$def_home/.local/state/acp" "$def_home/.acp" "$def_dir/fakebin"
: >"$def_home/.acp/config.yml"
make_fake_acp "$def_home/.local/bin/acp" "$def_acp_log" 0
make_fake_tmux "$def_dir/fakebin/tmux" "$def_tmux_log" 1
: >"$def_home/.config/acp/config.yml"
: >"$def_home/.local/state/acp/acp.db"

def_out=$(
	env -u ACP_INSTALL_DIR -u ACP_HOME -u XDG_CONFIG_HOME -u XDG_STATE_HOME -u ACP_INSTALL_HOME \
		PATH="$def_dir/fakebin:$PATH" \
		HOME="$def_home" \
		sh "$uninstaller" --yes </dev/null
) || fail "default paths --yes failed: $def_out"

[ ! -e "$def_home/.local/bin/acp" ] || fail "default path binary not removed"
[ -e "$def_home/.config/acp/config.yml" ] || fail "default path config not kept"
[ -e "$def_home/.local/state/acp/acp.db" ] || fail "default path state not kept"
[ -e "$def_home/.acp/config.yml" ] || fail "default path ~/.acp not kept"
grep -q -- "setup --rollback -g" "$def_acp_log" || fail "default path rollback missing -g"

for bad_home in "" "/"; do
	rc=0
	HOME="$bad_home" sh "$uninstaller" --yes </dev/null >/dev/null 2>&1 || rc=$?
	[ "$rc" -eq 1 ] || fail "unsafe HOME='$bad_home' returned $rc, want 1"
done

[ -e "$safe_home/keep" ] || fail "unsafe path checks modified safe_home"

sym_dir="$tmp/sym"
sym_outside="$sym_dir/outside"
sym_cfg="$sym_dir/xdg-cfg"
sym_state="$sym_dir/xdg-state"
sym_bin="$sym_dir/bin"
mkdir -p "$sym_outside" "$sym_cfg" "$sym_state/acp" "$sym_bin" "$sym_dir/fakebin"
make_fake_acp "$sym_bin/acp" "$sym_dir/acp.log" 0
make_fake_tmux "$sym_dir/fakebin/tmux" "$sym_dir/tmux.log" 1
: >"$sym_outside/precious"
ln -s "$sym_outside" "$sym_cfg/acp"

sym_rc=0
env -u ACP_HOME \
	PATH="$sym_dir/fakebin:$PATH" \
	HOME="$safe_home" \
	ACP_INSTALL_DIR="$sym_bin" \
	XDG_CONFIG_HOME="$sym_cfg" \
	XDG_STATE_HOME="$sym_state" \
	sh "$uninstaller" --yes --purge </dev/null >/dev/null 2>&1 || sym_rc=$?
[ "$sym_rc" -eq 1 ] || fail "symlinked config_dir returned $sym_rc, want 1"
[ -e "$sym_outside/precious" ] || fail "symlink target was removed"

old_dir="$tmp/no-g"
mkdir -p "$old_dir/home" "$old_dir/fakebin"
make_fake_tmux "$old_dir/fakebin/tmux" "$old_dir/tmux.log" 1
make_fake_acp "$old_dir/bin/acp" "$old_dir/acp.log" 0
cat >"$old_dir/bin/acp" <<EOF
#!/bin/sh
printf '%s\n' "\$*" >>"$old_dir/acp.log"
case "\$*" in
*-g*)
	printf 'flag provided but not defined: -g\n' >&2
	exit 2
	;;
esac
EOF
old_rc=0
PATH="$old_dir/fakebin:$PATH" HOME="$old_dir/home" ACP_INSTALL_DIR="$old_dir/bin" \
	sh "$uninstaller" --yes </dev/null >/dev/null 2>&1 || old_rc=$?
[ "$old_rc" -eq 1 ] || fail "a failed rollback returned $old_rc, want 1"
[ -x "$old_dir/bin/acp" ] || fail "a failed rollback removed the binary"
if grep -q -- "^setup --rollback --generation" "$old_dir/acp.log"; then
	fail "rollback was retried without -g"
fi

for wt_case in default acphome legacy-state; do
	wt_dir="$tmp/worktree-$wt_case"
	mkdir -p "$wt_dir/home" "$wt_dir/fakebin"
	make_fake_acp "$wt_dir/bin/acp" "$wt_dir/acp.log" 0
	make_fake_tmux "$wt_dir/fakebin/tmux" "$wt_dir/tmux.log" 1
	case "$wt_case" in
	default) data="$wt_dir/home/.acp" ;;
	acphome) data="$wt_dir/data" ;;
	legacy-state) data="$wt_dir/home/.local/state/acp" ;;
	esac
	mkdir -p "$data/worktrees/repo-task-1"
	: >"$data/acp.db"
	: >"$data/worktrees/repo-task-1/work.go"
	wt_rc=0
	(
		[ "$wt_case" != acphome ] || export ACP_HOME="$data"
		PATH="$wt_dir/fakebin:$PATH" HOME="$wt_dir/home" ACP_INSTALL_DIR="$wt_dir/bin" \
			sh "$uninstaller" --yes --purge </dev/null >/dev/null 2>"$wt_dir/err"
	) || wt_rc=$?
	[ "$wt_rc" -eq 1 ] || fail "$wt_case: purge over a worktree returned $wt_rc, want 1"
	grep -q "$data/worktrees/repo-task-1" "$wt_dir/err" || fail "$wt_case: worktree path not listed: $(cat "$wt_dir/err")"
	[ -e "$data/worktrees/repo-task-1/work.go" ] || fail "$wt_case: purge removed uncommitted work"
	[ -x "$wt_dir/bin/acp" ] || fail "$wt_case: refused purge removed the binary"
	[ ! -e "$wt_dir/acp.log" ] || fail "$wt_case: refused purge ran acp"
done

real_dir="$tmp/real-scratch"
real_home="$real_dir/home"
real_bin="$real_home/.local/bin"
mkdir -p "$real_home/.claude" "$real_bin" "$real_dir/fakebin"
make_fake_tmux "$real_dir/fakebin/tmux" "$real_dir/tmux.log" 1
printf '{"hooks":{"PreToolUse":[{"matcher":"keep-me"}]}}\n' >"$real_home/.claude/settings.json"
(cd "$root" && go build -o "$real_bin/acp" ./cmd/acp)
env -u ACP_INSTALL_HOME -u ACP_HOME -u XDG_CONFIG_HOME -u XDG_STATE_HOME -u ACP_INSTALL_DIR \
	HOME="$real_home" \
	"$real_bin/acp" setup -g --no-marketplace >/dev/null || fail "real acp setup -g failed"

[ -f "$real_home/.claude/agents/acp-code-reviewer.md" ] || fail "setup did not install claude agent"
[ -f "$real_home/.claude/skills/acp-orchestrator/SKILL.md" ] || fail "setup did not install acp-orchestrator claude skill"
[ -f "$real_home/.claude/skills/acp-worker/SKILL.md" ] || fail "setup did not install acp-worker claude skill"
[ -f "$real_home/.agents/skills/acp-orchestrator/SKILL.md" ] || fail "setup did not install acp-orchestrator shared skill"
[ -f "$real_home/.agents/skills/acp-worker/SKILL.md" ] || fail "setup did not install acp-worker shared skill"
[ -f "$real_home/.gemini/agents/acp-code-reviewer.md" ] || fail "setup did not install gemini agent"
[ -f "$real_home/.cursor/agents/acp-code-reviewer.md" ] || fail "setup did not install cursor agent"
[ -f "$real_home/.codex/agents/acp-code-reviewer.toml" ] || fail "setup did not install codex agent"
[ -f "$real_home/.cursor/hooks.json" ] || fail "setup did not install cursor hooks"
[ -f "$real_home/.codex/hooks.json" ] || fail "setup did not install codex hooks"
grep -q "SubagentStart" "$real_home/.claude/settings.json" || fail "setup did not merge claude hooks"
[ -f "$real_home/.acp/install/go/manifest.json" ] || fail "setup did not keep its manifest in ~/.acp"
mkdir -p "$real_home/.local/state"
mv "$real_home/.acp" "$real_home/.local/state/acp"

env -u ACP_INSTALL_HOME -u ACP_HOME -u XDG_CONFIG_HOME -u XDG_STATE_HOME -u ACP_INSTALL_DIR \
	PATH="$real_dir/fakebin:$PATH" \
	HOME="$real_home" \
	sh "$uninstaller" --yes </dev/null >/dev/null || fail "real uninstall --yes failed"

[ ! -e "$real_bin/acp" ] || fail "real uninstall did not remove binary"
[ ! -e "$real_home/.claude/agents/acp-code-reviewer.md" ] || fail "real uninstall left claude agent"
[ ! -e "$real_home/.claude/skills/acp-orchestrator" ] || fail "real uninstall left acp-orchestrator claude skill"
[ ! -e "$real_home/.claude/skills/acp-worker" ] || fail "real uninstall left acp-worker claude skill"
[ ! -e "$real_home/.agents/skills/acp-orchestrator" ] || fail "real uninstall left acp-orchestrator shared skill"
[ ! -e "$real_home/.agents/skills/acp-worker" ] || fail "real uninstall left acp-worker shared skill"
[ ! -e "$real_home/.gemini/agents/acp-code-reviewer.md" ] || fail "real uninstall left gemini agent"
[ ! -e "$real_home/.cursor/agents/acp-code-reviewer.md" ] || fail "real uninstall left cursor agent"
[ ! -e "$real_home/.codex/agents/acp-code-reviewer.toml" ] || fail "real uninstall left codex agent"
[ ! -e "$real_home/.cursor/hooks.json" ] || fail "real uninstall left cursor hooks"
[ ! -e "$real_home/.codex/hooks.json" ] || fail "real uninstall left codex hooks"
grep -q "keep-me" "$real_home/.claude/settings.json" || fail "real uninstall removed foreign claude hook"
if grep -q "SubagentStart" "$real_home/.claude/settings.json"; then
	fail "real uninstall left acp SubagentStart hook in claude settings"
fi
[ -e "$real_home/.local/state/acp/install/go/manifest.json" ] || fail "real uninstall changed the old-layout state"

cp_dir="$tmp/completion"
cp_home="$cp_dir/home"
cp_fish="$cp_home/.config/fish/completions/acp.fish"
mkdir -p "$cp_home/.acp/completions" "$cp_home/.local/state/acp/completions" "$cp_home/.config/fish/completions" "$cp_home/zdot" "$cp_home/dotfiles" "$cp_dir/fakebin"
make_fake_acp "$cp_home/.local/bin/acp" "$cp_dir/acp.log" 0
make_fake_tmux "$cp_dir/fakebin/tmux" "$cp_dir/tmux.log" 1
cp_block='# >>> acp completion >>>
anything
# <<< acp completion <<<'
printf 'before  \n%s\nafter without newline' "$cp_block" >"$cp_home/dotfiles/zshrc"
ln -s "$cp_home/dotfiles/zshrc" "$cp_home/.zshrc"
printf 'before  \nafter without newline' >"$cp_dir/zshrc.want"
printf '%s\nz\n' "$cp_block" >"$cp_home/zdot/.zshrc"
printf 'z\n' >"$cp_dir/zdot.want"
printf '%s\n' "$cp_block" >"$cp_home/.bashrc"
printf 'no block here' >"$cp_home/.profile"
printf 'no block here' >"$cp_dir/profile.want"
printf 'keep\n# >>> acp completion >>>\nunterminated\n' >"$cp_home/.bash_login"
cp "$cp_home/.bash_login" "$cp_dir/login.want"
printf '# installed by acp completion; removed by uninstall.sh\nx\n' >"$cp_fish"
: >"$cp_home/.acp/completions/acp.zsh"
: >"$cp_home/.acp/completions/mine"
: >"$cp_home/.local/state/acp/completions/acp.bash"

cp_run() {
	PATH="$cp_dir/fakebin:$PATH" HOME="$cp_home" ZDOTDIR="$cp_home/zdot" sh "$uninstaller" "$@" </dev/null
}

cp_out=$(cp_run --dry-run) || fail "completion dry-run failed"
case "$cp_out" in *"shell completions"*) ;; *) fail "dry-run plan does not mention completions" ;; esac
grep -q "acp completion >>>" "$cp_home/.bashrc" || fail "dry-run edited .bashrc"
[ -e "$cp_fish" ] || fail "dry-run removed the fish completion"

cp_run --yes >/dev/null || fail "completion uninstall failed"
[ -L "$cp_home/.zshrc" ] || fail "uninstall replaced the symlinked .zshrc"
cmp "$cp_dir/zshrc.want" "$cp_home/dotfiles/zshrc" || fail "uninstall changed .zshrc beyond the block"
cmp "$cp_dir/zdot.want" "$cp_home/zdot/.zshrc" || fail "uninstall did not clean ZDOTDIR/.zshrc"
[ -f "$cp_home/.bashrc" ] && [ ! -s "$cp_home/.bashrc" ] || fail "uninstall did not empty a block-only .bashrc"
cmp "$cp_dir/profile.want" "$cp_home/.profile" || fail "uninstall touched an rc without a block"
cmp "$cp_dir/login.want" "$cp_home/.bash_login" || fail "uninstall touched an rc with an unterminated block"
[ ! -e "$cp_fish" ] || fail "uninstall left the fish completion"
[ ! -e "$cp_home/.acp/completions/acp.zsh" ] || fail "uninstall left acp.zsh"
[ -e "$cp_home/.acp/completions/mine" ] || fail "uninstall removed a foreign file from completions/"
[ ! -e "$cp_home/.local/state/acp/completions" ] || fail "uninstall left the old-layout completions dir"

printf 'mine\n' >"$cp_fish"
make_fake_acp "$cp_home/.local/bin/acp" "$cp_dir/acp.log" 0
cp_run --yes >/dev/null || fail "second completion uninstall failed"
[ -e "$cp_fish" ] || fail "uninstall removed a fish completion acp did not write"

printf 'ok: uninstall script checks passed\n'
