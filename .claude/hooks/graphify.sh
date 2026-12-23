#!/bin/sh
cd "${CLAUDE_PROJECT_DIR:-.}" || exit 0
PATH="$PATH:$HOME/.local/bin"
if ! command -v graphify >/dev/null 2>&1; then
	[ "${1:-}" = start ] && [ "${CLAUDE_CODE_REMOTE:-}" = true ] && command -v uv >/dev/null 2>&1 || exit 0
	uv tool install --quiet --exclude-newer 2026-12-23T00:00:00Z graphifyy==0.9.132 >/dev/null 2>&1 || exit 0
fi
case "${1:-}" in
start | refresh) graphify update . >/dev/null 2>&1 ;;
search | read | compact) exec graphify hook-guard "$1" ;;
esac
exit 0
