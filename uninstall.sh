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
  ACP_HOME          base directory for config and state (overrides XDG paths)
  XDG_CONFIG_HOME   config base directory (default: \$HOME/.config)
  XDG_STATE_HOME    state base directory (default: \$HOME/.local/state)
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

if [ "${ACP_HOME+set}" = "set" ]; then
	[ -n "$ACP_HOME" ] || die "unsafe ACP_HOME: empty"
	acp_home=$(norm_path "$ACP_HOME")
	check_safe_path "ACP_HOME" "$acp_home"
	config_dir="$acp_home/config"
	state_dir="$acp_home/state"
else
	acp_home=""
	if [ "${XDG_CONFIG_HOME+set}" = "set" ]; then
		[ -n "$XDG_CONFIG_HOME" ] || die "unsafe XDG_CONFIG_HOME: empty"
		xdg_config=$(norm_path "$XDG_CONFIG_HOME")
		check_safe_path "XDG_CONFIG_HOME" "$xdg_config"
	else
		xdg_config="$home_dir/.config"
	fi
	if [ "${XDG_STATE_HOME+set}" = "set" ]; then
		[ -n "$XDG_STATE_HOME" ] || die "unsafe XDG_STATE_HOME: empty"
		xdg_state=$(norm_path "$XDG_STATE_HOME")
		check_safe_path "XDG_STATE_HOME" "$xdg_state"
	else
		xdg_state="$home_dir/.local/state"
	fi
	config_dir="$xdg_config/acp"
	state_dir="$xdg_state/acp"
fi
check_safe_path "config" "$config_dir"
check_safe_path "state" "$state_dir"

printf 'Uninstall plan:\n'
if [ -x "$bin_path" ]; then
	printf '  rollback: %s setup --rollback -g --generation 0\n' "$bin_path"
else
	printf '  rollback: skipped (binary missing or not executable: %s)\n' "$bin_path"
fi
printf '  tmux:     tmux -L acp kill-server (if running)\n'
printf '  remove:   %s\n' "$bin_path"
printf '  remove:   %s/.acp.prev and %s/.acp.* (if present)\n' "$bin_dir" "$bin_dir"
if [ "$purge" -eq 1 ]; then
	printf '  remove:   %s (config)\n' "$config_dir"
	printf '  remove:   %s (state)\n' "$state_dir"
else
	printf '  keep:     %s (config)\n' "$config_dir"
	printf '  keep:     %s (state)\n' "$state_dir"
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
	printf 'uninstall: rolling back host setup (%s setup --rollback -g --generation 0)\n' "$bin_path"
	if run_rollback; then
		printf 'uninstall: host setup rolled back\n'
	else
		rc=$?
		printf 'uninstall: host setup rollback failed (exit %d)\n' "$rc" >&2
		add_failure "setup rollback failed (exit $rc)"
	fi
elif [ -e "$bin_path" ] || [ -L "$bin_path" ]; then
	printf 'uninstall: binary is not executable (%s); skipping setup rollback\n' "$bin_path" >&2
	add_failure "binary not executable ($bin_path)"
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

safe_rm_rf() {
	target=$1
	label=$2
	check_safe_path "$label" "$target"
	case "$target" in
	"$config_dir" | "$state_dir") ;;
	*)
		printf 'uninstall: refusing non-allowlisted path: %s\n' "$target" >&2
		add_failure "unsafe $label path ($target)"
		return 1
		;;
	esac
	if [ -n "$acp_home" ]; then
		if [ -L "$acp_home" ]; then
			printf 'uninstall: refusing to follow symlinked ACP_HOME: %s\n' "$acp_home" >&2
			add_failure "symlinked ACP_HOME ($acp_home)"
			return 1
		fi
		case "$target" in
		"$acp_home/config" | "$acp_home/state") ;;
		*)
			printf 'uninstall: refusing unexpected path: %s\n' "$target" >&2
			add_failure "unexpected $label path ($target)"
			return 1
			;;
		esac
	else
		if [ "$label" = "config" ] && [ -L "$xdg_config" ]; then
			printf 'uninstall: refusing to follow symlinked config parent: %s\n' "$xdg_config" >&2
			add_failure "symlinked config parent ($xdg_config)"
			return 1
		fi
		if [ "$label" = "state" ] && [ -L "$xdg_state" ]; then
			printf 'uninstall: refusing to follow symlinked state parent: %s\n' "$xdg_state" >&2
			add_failure "symlinked state parent ($xdg_state)"
			return 1
		fi
		case "$target" in
		*/acp) ;;
		*)
			printf 'uninstall: refusing unexpected path: %s\n' "$target" >&2
			add_failure "unexpected $label path ($target)"
			return 1
			;;
		esac
	fi
	if [ -L "$target" ]; then
		printf 'uninstall: refusing to follow symlink: %s\n' "$target" >&2
		add_failure "symlinked $label ($target)"
		return 1
	fi
	if [ ! -e "$target" ]; then
		printf 'uninstall: %s not present: %s\n' "$label" "$target"
		return 0
	fi
	rm -rf -- "$target"
	printf 'uninstall: removed %s: %s\n' "$label" "$target"
}

if [ "$purge" -eq 1 ]; then
	safe_rm_rf "$config_dir" "config" || true
	safe_rm_rf "$state_dir" "state" || true
else
	printf 'uninstall: kept config: %s\n' "$config_dir"
	printf 'uninstall: kept state: %s\n' "$state_dir"
fi

if [ -n "$failures" ]; then
	printf 'uninstall: finished with errors: %s\n' "$failures" >&2
	exit 1
fi
printf 'uninstall: done\n'
}

main "$@"
