#!/bin/sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

log="$tmp/log"
: >"$log"
export LOG="$log"
cat >"$tmp/table" <<'EOF'
alpha|fast|echo alpha >>"$LOG"
bravo|all|echo bravo >>"$LOG"; false
charlie|fast|echo charlie >>"$LOG"
EOF
export VERIFY_TABLE="$tmp/table"

if out=$(sh "$root/scripts/verify.sh" 2>&1); then fail "a failing stage did not fail the run"; fi
[ "$(cat "$log")" = "alpha
bravo" ] || fail "stages after the failure ran or earlier ones were skipped: $(cat "$log")"
case "$out" in *"PASS alpha"*) ;; *) fail "summary lacks PASS alpha: $out" ;; esac
case "$out" in *"FAIL bravo"*) ;; *) fail "summary lacks FAIL bravo: $out" ;; esac
case "$out" in *"charlie"*) fail "summary lists a stage that never ran: $out" ;; esac
case "$out" in *"s"*) ;; esac
printf '%s\n' "$out" | grep -Eq 'PASS alpha +[0-9]+s' || fail "summary lacks per-stage seconds: $out"
printf '%s\n' "$out" | grep -q 'FAIL' || fail "no overall FAIL line"

: >"$log"
out=$(sh "$root/scripts/verify.sh" fast 2>&1) || fail "fast mode failed: $out"
[ "$(cat "$log")" = "alpha
charlie" ] || fail "fast mode ran the wrong stages: $(cat "$log")"
case "$out" in *"PASS"*) ;; *) fail "no PASS summary in fast mode: $out" ;; esac

: >"$log"
sh "$root/scripts/verify.sh" charlie >/dev/null 2>&1 || fail "naming one stage failed"
[ "$(cat "$log")" = "charlie" ] || fail "naming one stage ran others: $(cat "$log")"

if sh "$root/scripts/verify.sh" nosuchstage >/dev/null 2>"$tmp/err"; then fail "an unknown stage was accepted"; fi
grep -q 'unknown stage' "$tmp/err" || fail "unknown stage message missing"

# shellcheck disable=SC2016
printf 'unit|fast|echo unit >>"$LOG"\nrace|all|echo race >>"$LOG"\n' >"$tmp/table"
: >"$log"
sh "$root/scripts/verify.sh" >/dev/null 2>&1 || fail "all mode failed"
[ "$(cat "$log")" = "race" ] || fail "all mode must not run the tests twice: $(cat "$log")"
: >"$log"
sh "$root/scripts/verify.sh" fast >/dev/null 2>&1 || fail "fast mode failed with unit and race"
[ "$(cat "$log")" = "unit" ] || fail "fast mode must run unit: $(cat "$log")"

unset VERIFY_TABLE
list=$(sh "$root/scripts/verify.sh" list 2>&1) || fail "list failed"
for s in fmt vet check-generated tidy build unit race cover cmd-race scripts no-python goreleaser-check goreleaser-snapshot; do
	printf '%s\n' "$list" | grep -q "^$s " || fail "default stage $s missing from the table"
done

echo "ok: verify verified"
