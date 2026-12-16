#!/bin/sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
ci="$root/.github/workflows/ci.yml"

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

step_if() {
	awk -v name="$1" '
		$0 ~ "^      - name: " name "$" { found = 1; next }
		found && /^      - / { exit }
		found && /^        if:/ { sub(/^        if: */, ""); print; exit }
	' "$ci"
}

grep -q 'types: \[opened, synchronize, reopened, ready_for_review\]' "$ci" || fail "pull_request must list its activity types so draft edits can be skipped"
awk '/^  test:/{t=1} t && /^    if:/{p=1} p && /^    runs-on:/{exit} p{print}' "$ci" | grep -q 'github.event.pull_request.draft' || fail "test job must skip draft pull requests"
step_if cmd-race | grep -q "github.event_name != 'pull_request'" || fail "cmd-race must run only after merge, not on pull requests"
for s in fmt vet check-generated tidy build race; do
	[ -z "$(step_if "$s")" ] || fail "stage $s must run on every pull request"
done
grep -q 'macos' "$ci" && fail "ci.yml must not use macOS runners"
grep -q "runs-on: ubuntu-latest" "$ci" && fail "ci.yml jobs must use the 1-core ubuntu-slim runner"
[ "$(grep -c "runs-on: ubuntu-slim" "$ci")" -eq 4 ] || fail "all four ci.yml jobs must run on ubuntu-slim"
awk '/^  test:/{t=1} t && /timeout-minutes:/{sub(/.*: */,""); print; exit}' "$ci" | { read -r m; [ "$m" -le 15 ]; } || fail "the test job timeout must fit the 15-minute ubuntu-slim limit"
grep -q 'cancel-in-progress' "$ci" || fail "superseded runs must be cancelled"
awk '/^  ci-ok:/{c=1} c && /^    if: always\(\)/{ok=1} END{exit !ok}' "$ci" || fail "ci-ok must always report, the ruleset requires it"

echo "ok: ci cost rules hold"
