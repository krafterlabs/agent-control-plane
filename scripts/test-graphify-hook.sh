#!/bin/sh
set -eu
repo=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail() {
	echo "test-graphify-hook: $1" >&2
	exit 1
}
run() {
	HOME="$tmp/home" PATH="$tmp/bin:/usr/bin:/bin" CLAUDE_PROJECT_DIR="$tmp" CLAUDE_CODE_REMOTE="$2" sh "$repo/.claude/hooks/graphify.sh" "$1"
}
mkdir -p "$tmp/bin" "$tmp/home"

for mode in start refresh search read compact; do
	out=$(run "$mode" false 2>&1) || fail "$mode must not fail without graphify"
	[ -z "$out" ] || fail "$mode must be silent without graphify, got: $out"
done

printf '#!/bin/sh\necho "$@" >>"%s/uv.log"\nexit 1\n' "$tmp" >"$tmp/bin/uv"
chmod +x "$tmp/bin/uv"
run start false || fail "start outside a cloud session must not fail"
[ ! -e "$tmp/uv.log" ] || fail "nothing is installed outside a cloud session"
run start true || fail "a failed install must not fail the session"
grep -q 'graphifyy==' "$tmp/uv.log" || fail "a cloud session installs a pinned version"

printf '#!/bin/sh\necho "$@" >>"%s/graphify.log"\nexit 1\n' "$tmp" >"$tmp/bin/graphify"
chmod +x "$tmp/bin/graphify"
run refresh false || fail "a failed update must not fail the session"
grep -qx 'update .' "$tmp/graphify.log" || fail "refresh updates the graph"

echo "test-graphify-hook: ok"
