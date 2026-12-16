#!/bin/sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

profile() {
	printf 'mode: atomic\n'
	printf 'acp/internal/task/brief.go:1.1,2.2 %s 1\n' "$1"
	printf 'acp/internal/task/brief.go:3.1,4.2 %s 0\n' "$2"
	printf 'acp/internal/terminal/terminalmock/host.go:1.1,2.2 50 0\n'
	printf 'acp/internal/app/wire_gen.go:1.1,2.2 50 0\n'
}

profile 80 20 >"$tmp/high.out"
out=$(sh "$root/scripts/cover-check.sh" "$tmp/high.out" 2>&1) || fail "80% must pass the 77% floor: $out"
case "$out" in *"80.0%"*) ;; *) fail "generated files must not count toward the total: $out" ;; esac

profile 70 30 >"$tmp/low.out"
if out=$(sh "$root/scripts/cover-check.sh" "$tmp/low.out" 2>&1); then fail "70% passed the floor: $out"; fi
case "$out" in *"below"*"77"*) ;; *) fail "failure must name the floor: $out" ;; esac

if sh "$root/scripts/cover-check.sh" "$tmp/missing.out" >/dev/null 2>&1; then fail "a missing profile passed"; fi

grep -q 'target: 77%' "$root/codecov.yml" || fail "codecov.yml must hold the 77% project target"

echo "ok: cover check verified"
