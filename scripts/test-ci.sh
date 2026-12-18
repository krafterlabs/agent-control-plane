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
job_runner() {
	awk -v job="$1" '$0 ~ "^  " job ":$" {j=1; next} j && /^  [a-z-]+:$/ {exit} j && /^    runs-on:/ {sub(/^    runs-on: */, ""); print; exit}' "$ci"
}
for j in changes ci-ok approve; do
	[ "$(job_runner "$j")" = ubuntu-slim ] || fail "job $j only does bookkeeping and must run on the 1-core ubuntu-slim runner"
done
[ "$(job_runner test)" = ubuntu-latest ] || fail "the test job must run on 2-core ubuntu-latest; on ubuntu-slim it hit the 15-minute limit"
grep -q 'cancel-in-progress' "$ci" || fail "superseded runs must be cancelled"
awk '/^  ci-ok:/{c=1} c && /^    if: always\(\)/{ok=1} END{exit !ok}' "$ci" || fail "ci-ok must always report, the ruleset requires it"

grep -q 'codecov' "$ci" && fail "ci.yml must not use the Codecov action: the organization does not allow it, and an action that cannot start leaves ci-ok unreported"
[ -f "$root/.github/workflows/coverage.yml" ] && fail "coverage.yml needs codecov/codecov-action, which the organization does not allow; the floor is enforced in ci.yml"
allowed='^(actions|github)/|^(dorny/paths-filter|goreleaser/goreleaser-action|raven-actions/actionlint)@'
for wf in "$root"/.github/workflows/*.yml; do
	uses=$(grep -h 'uses:' "$wf" | sed 's/.*uses: *//; s/ .*//')
	for use in $uses; do
		printf '%s\n' "$use" | grep -Eq "$allowed" || fail "$(basename "$wf") uses $use, which is not on the organization's allowed actions"
	done
done
grep -q 'id-token' "$ci" && fail "ci.yml needs no id-token permission"
step_if cover >/dev/null
[ -z "$(step_if cover)" ] || fail "the coverage floor must run on every pull request"
grep -q '^      - name: cover$' "$ci" || fail "ci.yml must run the cover stage"
rel="$root/.github/workflows/release.yml"
awk '/^on:/{o=1} o && /^[a-z]/ && !/^on:/{exit} o{print}' "$rel" | grep -q 'branches: \[master\]' || fail "a merge to master must cut the release; release.yml must run on pushes to master"
grep -q 'sh scripts/release-version.sh CHANGELOG.md' "$rel" || fail "release.yml must take the version from CHANGELOG.md through scripts/release-version.sh"
grep -q 'cancel-in-progress: false' "$rel" || fail "a release in progress must never be cancelled"
grep -q 'GITHUB_REF" != refs/heads/master' "$rel" || fail "a manual run on a branch must never tag a release; only master or a v* tag may release"
[ "$(awk '/^  version:$/{v=1} v && /^    runs-on:/{sub(/^    runs-on: */, ""); print; exit}' "$rel")" = ubuntu-slim ] || fail "the version check runs on every merge and must use ubuntu-slim"
grep -q 'persist-credentials: true' "$rel" && fail "release.yml must not persist git credentials"
echo "ok: ci cost rules hold"
