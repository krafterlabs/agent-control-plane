#!/bin/sh
set -eu

main() {
usage() {
	cat <<EOF
Uninstall acp and optionally remove its config and state.

Usage:
  uninstall.sh [--yes] [--dry-run] [--purge]

Flags:
  -y, --yes      skip confirmation prompt (required when stdin is not a terminal)
      --dry-run  print the plan and make no changes
      --purge    also remove config and state directories
  -h, --help     show this help

Environment:
  ACP_INSTALL_DIR   binary directory (default: \$HOME/.local/bin)
  ACP_HOME          directory holding all ACP data (default: \$HOME/.acp)
  XDG_CONFIG_HOME   only used to find a pre-~/.acp install (\$XDG_CONFIG_HOME/acp)
  XDG_STATE_HOME    only used to find a pre-~/.acp install (\$XDG_STATE_HOME/acp)
  ACP_INSTALL_HOME  target home passed through to 'acp setup --rollback -g'
EOF
}

die() {
	printf 'uninstall: %s\n' "$*" >&2
	exit 1
}

norm_path() {
	p=$1
	while [ "$p" != "/" ] && [ "${p%/}" != "$p" ]; do
		p=${p%/}
	done
	printf '%s\n' "$p"
}

check_safe_path() {
	label=$1
	p=$2
	[ -n "$p" ] || die "unsafe $label path: empty"
	case "$p" in
	/*) ;;
	*) die "unsafe $label path (must be absolute): $p" ;;
	esac
	case "$p" in
	.. | */.. | ../* | */../*) die "unsafe $label path (contains ..): $p" ;;
	esac
	if [ "$p" = "/" ]; then
		die "unsafe $label path: /"
	fi
	if [ -n "${home_dir:-}" ] && [ "$p" = "$home_dir" ]; then
		die "unsafe $label path (equals HOME): $p"
	fi
}

yes=0
dry_run=0
purge=0

while [ "$#" -gt 0 ]; do
	case "$1" in
	-h | --help)
		usage
		exit 0
		;;
	-y | --yes)
		yes=1
		;;
	--dry-run)
		dry_run=1
		;;
	--purge)
		purge=1
		;;
	--)
		shift
		break
		;;
	-*)
		printf 'uninstall: unknown option: %s\n' "$1" >&2
		usage >&2
		exit 2
		;;
	*)
		printf 'uninstall: unexpected argument: %s\n' "$1" >&2
		usage >&2
		exit 2
		;;
	esac
	shift
done

if [ "$#" -gt 0 ]; then
	printf 'uninstall: unexpected argument: %s\n' "$1" >&2
	usage >&2
	exit 2
fi

[ -n "${HOME:-}" ] || die "HOME is not set"
home_check=$(norm_path "$HOME")
home_dir=""
check_safe_path "HOME" "$home_check"
home_dir=$home_check

if [ "${ACP_INSTALL_DIR+set}" = "set" ]; then
	[ -n "$ACP_INSTALL_DIR" ] || die "unsafe ACP_INSTALL_DIR: empty"
	bin_dir=$(norm_path "$ACP_INSTALL_DIR")
else
	bin_dir="$home_dir/.local/bin"
fi
check_safe_path "ACP_INSTALL_DIR" "$bin_dir"
bin_path="$bin_dir/acp"
check_safe_path "binary" "$bin_path"

xdg_base() {
	case "$1" in
	/*) norm_path "$1" ;;
	*) printf '%s\n' "$2" ;;
	esac
}

if [ "${ACP_HOME+set}" = "set" ]; then
	[ -n "$ACP_HOME" ] || die "unsafe ACP_HOME: empty"
	acp_home=$(norm_path "$ACP_HOME")
	check_safe_path "ACP_HOME" "$acp_home"
	root_dir=$acp_home
	xdg_config=""
	xdg_state=""
	old_config=""
	old_state=""
else
	acp_home=""
	root_dir="$home_dir/.acp"
	xdg_config=$(xdg_base "${XDG_CONFIG_HOME:-}" "$home_dir/.config")
	xdg_state=$(xdg_base "${XDG_STATE_HOME:-}" "$home_dir/.local/state")
	check_safe_path "XDG_CONFIG_HOME" "$xdg_config"
	check_safe_path "XDG_STATE_HOME" "$xdg_state"
	old_config="$xdg_config/acp"
	old_state="$xdg_state/acp"
	check_safe_path "old config" "$old_config"
	check_safe_path "old state" "$old_state"
fi
check_safe_path "ACP data" "$root_dir"

printf 'Uninstall plan:\n'
if [ -x "$bin_path" ]; then
	printf '  rollback: %s setup --rollback -g --generation 0\n' "$bin_path"
else
	printf '  rollback: skipped (binary missing or not executable: %s)\n' "$bin_path"
fi
printf '  stop:     the background dashboard\n'
printf '  tmux:     tmux -L acp kill-server (if running)\n'
printf '  remove:   %s\n' "$bin_path"
printf '  remove:   %s/.acp.prev and %s/.acp.* (if present)\n' "$bin_dir" "$bin_dir"
printf '  remove:   shell completions installed by acp completion, and their block in shell rc files\n'
plan_word=keep
[ "$purge" -eq 0 ] || plan_word=remove
printf '  %-10s%s (ACP data)\n' "$plan_word:" "$root_dir"
if [ -n "$old_config" ] && { [ -e "$old_config" ] || [ -L "$old_config" ]; }; then
	printf '  %-10s%s (old config)\n' "$plan_word:" "$old_config"
fi
if [ -n "$old_state" ] && { [ -e "$old_state" ] || [ -L "$old_state" ]; }; then
	printf '  %-10s%s (old state)\n' "$plan_word:" "$old_state"
fi

if [ "$dry_run" -eq 1 ]; then
	printf 'uninstall: dry run, nothing changed\n'
	exit 0
fi

if [ "$yes" -ne 1 ]; then
	if [ ! -t 0 ]; then
		printf 'uninstall: non-interactive stdin requires --yes\n' >&2
		exit 1
	fi
	if [ "$purge" -eq 1 ]; then
		printf 'Proceed with uninstall and purge? [y/N] '
	else
		printf 'Proceed with uninstall? [y/N] '
	fi
	IFS= read -r reply || reply=""
	case "$reply" in
	y | Y | yes | YES) ;;
	*)
		printf 'uninstall: aborted\n' >&2
		exit 1
		;;
	esac
fi

failures=""
add_failure() {
	if [ -z "$failures" ]; then
		failures=$1
	else
		failures="$failures; $1"
	fi
}

run_rollback() {
	rb_rc=0
	rb_err=$({ "$bin_path" setup --rollback -g --generation 0 2>&1 1>&3; } 3>&1) || rb_rc=$?
	if [ "$rb_rc" -eq 0 ]; then
		[ -z "$rb_err" ] || printf '%s\n' "$rb_err" >&2
		return 0
	fi
	case "$rb_err" in
	*"flag provided but not defined: -g"*)
		printf 'uninstall: binary does not support -g; retrying rollback without -g\n'
		if [ -n "${ACP_INSTALL_HOME:-}" ]; then
			"$bin_path" setup --rollback --home "$ACP_INSTALL_HOME" --generation 0
		else
			ACP_SETUP_LIVE=1 "$bin_path" setup --rollback --generation 0
		fi
		;;
	*)
		[ -z "$rb_err" ] || printf '%s\n' "$rb_err" >&2
		return "$rb_rc"
		;;
	esac
}

if [ -x "$bin_path" ]; then
	if ! stop_err=$("$bin_path" dashboard --stop 2>&1 >/dev/null); then
		printf 'uninstall: warning: the dashboard may still be running: %s\n' "$stop_err" >&2
		printf 'uninstall: stop it with: kill \044(lsof -ti tcp:6900 -sTCP:LISTEN) (use your dashboard.port)\n' >&2
	fi
	printf 'uninstall: rolling back host setup (%s setup --rollback -g --generation 0)\n' "$bin_path"
	if run_rollback; then
		printf 'uninstall: host setup rolled back\n'
	else
		rc=$?
		printf 'uninstall: host setup rollback failed (exit %d)\n' "$rc" >&2
		die "host setup rollback failed, so nothing was removed. Fix the error above and run this again."
	fi
elif [ -e "$bin_path" ] || [ -L "$bin_path" ]; then
	die "binary is not executable ($bin_path), so setup cannot be rolled back and nothing was removed. Run chmod +x on it and try again."
else
	printf 'uninstall: binary not found (%s); nothing to roll back\n' "$bin_path" >&2
	add_failure "binary not found ($bin_path); nothing to roll back"
fi

if command -v tmux >/dev/null 2>&1; then
	if (unset TMUX TMUX_PANE; tmux -L acp list-sessions >/dev/null 2>&1); then
		printf 'uninstall: stopping acp tmux server (tmux -L acp kill-server)\n'
		if ! (unset TMUX TMUX_PANE; tmux -L acp kill-server); then
			printf 'uninstall: failed to stop acp tmux server\n' >&2
			add_failure "tmux kill-server failed"
		fi
	else
		printf 'uninstall: no acp tmux server running\n'
	fi
else
	printf 'uninstall: tmux not installed; skipping tmux cleanup\n'
fi

if [ -L "$bin_dir" ]; then
	printf 'uninstall: refusing to follow symlinked binary directory: %s\n' "$bin_dir" >&2
	add_failure "symlinked binary directory ($bin_dir)"
else
	if [ -e "$bin_path" ] || [ -L "$bin_path" ]; then
		if [ -d "$bin_path" ] && [ ! -L "$bin_path" ]; then
			printf 'uninstall: refusing to remove directory at binary path: %s\n' "$bin_path" >&2
			add_failure "binary path is a directory ($bin_path)"
		else
			rm -f -- "$bin_path"
			printf 'uninstall: removed binary: %s\n' "$bin_path"
		fi
	else
		printf 'uninstall: binary already absent: %s\n' "$bin_path"
	fi
	for f in "$bin_dir"/.acp.*; do
		[ -e "$f" ] || [ -L "$f" ] || continue
		base=${f##*/}
		case "$base" in
		. | ..) continue ;;
		.acp.*)
			if [ -d "$f" ] && [ ! -L "$f" ]; then
				printf 'uninstall: refusing to remove directory: %s\n' "$f" >&2
				add_failure "leftover is a directory ($f)"
			else
				rm -f -- "$f"
				printf 'uninstall: removed leftover: %s\n' "$f"
			fi
			;;
		esac
	done
fi

remove_completion_block() {
	rc_file=$1
	[ -f "$rc_file" ] || return 0
	b=$(grep -n -x -F '# >>> acp completion >>>' "$rc_file" | head -n 1 | cut -d: -f1)
	[ -n "$b" ] || return 0
	e=$(grep -n -x -F '# <<< acp completion <<<' "$rc_file" | cut -d: -f1 | awk -v b="$b" '$1 > b { print; exit }')
	[ -n "$e" ] || return 0
	rc_tmp=$(mktemp) || {
		add_failure "could not edit $rc_file"
		return 0
	}
	if {
		{ [ "$b" -eq 1 ] || head -n "$((b - 1))" "$rc_file"; } &&
			tail -n "+$((e + 1))" "$rc_file"
	} >"$rc_tmp" && cat "$rc_tmp" >"$rc_file"; then
		rm -f -- "$rc_tmp"
		printf 'uninstall: removed completion block from %s\n' "$rc_file"
	else
		printf 'uninstall: could not edit %s (new content left in %s)\n' "$rc_file" "$rc_tmp" >&2
		add_failure "could not edit $rc_file"
	fi
}

for rc_path in "$home_dir/.zshrc" "${ZDOTDIR:-$home_dir}/.zshrc" "$home_dir/.bashrc" "$home_dir/.bash_profile" "$home_dir/.bash_login" "$home_dir/.profile"; do
	remove_completion_block "$rc_path"
done
for d in "$root_dir" "$old_state"; do
	[ -n "$d" ] && [ -d "$d/completions" ] && [ ! -L "$d/completions" ] || continue
	rm -f -- "$d/completions/acp.zsh" "$d/completions/acp.bash"
	rmdir -- "$d/completions" 2>/dev/null || true
done
fish_file="$(xdg_base "${XDG_CONFIG_HOME:-}" "$home_dir/.config")/fish/completions/acp.fish"
if [ -f "$fish_file" ] && [ "$(head -n 1 "$fish_file")" = '# installed by acp completion; removed by uninstall.sh' ]; then
	rm -f -- "$fish_file"
	printf 'uninstall: removed fish completion: %s\n' "$fish_file"
fi

safe_rm_rf() {
	target=$1
	label=$2
	check_safe_path "$label" "$target"
	case "$label:$target" in
	"ACP data:$root_dir") ;;
	"old config:$old_config" | "old state:$old_state")
		[ -n "$target" ] || return 0
		;;
	*)
		printf 'uninstall: refusing non-allowlisted path: %s\n' "$target" >&2
		add_failure "unsafe $label path ($target)"
		return 1
		;;
	esac
	if [ "$label" = "ACP data" ] && [ -z "$acp_home" ] && [ "$target" != "$home_dir/.acp" ]; then
		printf 'uninstall: refusing unexpected path: %s\n' "$target" >&2
		add_failure "unexpected $label path ($target)"
		return 1
	fi
	if [ "$label" = "old config" ] && [ -L "$xdg_config" ]; then
		printf 'uninstall: refusing to follow symlinked config parent: %s\n' "$xdg_config" >&2
		add_failure "symlinked config parent ($xdg_config)"
		return 1
	fi
	if [ "$label" = "old state" ] && [ -L "$xdg_state" ]; then
		printf 'uninstall: refusing to follow symlinked state parent: %s\n' "$xdg_state" >&2
		add_failure "symlinked state parent ($xdg_state)"
		return 1
	fi
	case "$label:$target" in
	old*:*/acp | "ACP data:"*) ;;
	*)
		printf 'uninstall: refusing unexpected path: %s\n' "$target" >&2
		add_failure "unexpected $label path ($target)"
		return 1
		;;
	esac
	if [ -L "$target" ]; then
		printf 'uninstall: refusing to follow symlink: %s\n' "$target" >&2
		add_failure "symlinked $label ($target)"
		return 1
	fi
	if [ ! -e "$target" ]; then
		printf 'uninstall: %s not present: %s\n' "$label" "$target"
		return 0
	fi
	if [ "$label" = "ACP data" ] && [ -n "$acp_home" ]; then
		if [ ! -f "$target/acp.db" ] && [ ! -f "$target/config.yml" ] && [ ! -f "$target/state/acp.db" ] && [ ! -f "$target/config/config.yml" ]; then
			printf 'uninstall: refusing to purge ACP_HOME without acp.db or config.yml (not an ACP directory?): %s\n' "$target" >&2
			add_failure "ACP_HOME does not look like ACP data ($target)"
			return 1
		fi
		for name in config.yml roles acp.db acp.db-wal acp.db-shm briefs install update-check.json config state; do
			if [ -e "$target/$name" ] || [ -L "$target/$name" ]; then
				rm -rf -- "${target:?}/$name"
			fi
		done
		if rmdir -- "$target" 2>/dev/null; then
			printf 'uninstall: removed %s: %s\n' "$label" "$target"
		else
			printf 'uninstall: removed ACP files from %s; kept the directory because it holds other files\n' "$target"
		fi
		return 0
	fi
	rm -rf -- "$target"
	printf 'uninstall: removed %s: %s\n' "$label" "$target"
}

if [ "$purge" -eq 1 ]; then
	safe_rm_rf "$root_dir" "ACP data" || true
	if [ -n "$old_config" ]; then
		safe_rm_rf "$old_config" "old config" || true
	fi
	if [ -n "$old_state" ]; then
		safe_rm_rf "$old_state" "old state" || true
	fi
else
	printf 'uninstall: kept ACP data: %s\n' "$root_dir"
	for d in "$old_config" "$old_state"; do
		if [ -n "$d" ] && { [ -e "$d" ] || [ -L "$d" ]; }; then
			printf 'uninstall: kept old data: %s\n' "$d"
		fi
	done
fi

if [ -n "$failures" ]; then
	printf 'uninstall: finished with errors: %s\n' "$failures" >&2
	exit 1
fi
printf 'uninstall: done\n'
}

main "$@"
