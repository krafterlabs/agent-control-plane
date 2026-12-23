#!/bin/sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
ci="$root/.github/workflows/ci.yml"
rel="$root/.github/workflows/release.yml"
ruleset="$root/.github/rulesets/master.json"

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

on_block() {
	awk '/^on:/{o=1; next} o && /^[a-z]/{exit} o{print}' "$1"
}

job_block() {
	awk -v job="$1" '$0 ~ "^  " job ":$" {j=1; next} j && /^  [a-z-]+:$/ {exit} j{print}' "$ci"
}

job_runner() {
	job_block "$1" | awk '/^    runs-on:/ {sub(/^    runs-on: */, ""); print; exit}'
}

step_block() {
	awk -v name="$1" '
		$0 ~ "^      - name: " name "$" { found = 1; print; next }
		found && /^      - / { exit }
		found { print }
	' "$ci"
}

step_block release-cut | grep -q 'scripts/release-pending.sh CHANGELOG.md' || fail "ci must refuse unreleased changelog entries, so a merge releases them (ADR-5)"
step_block release-cut | grep -q '^        if:' && fail "the release-cut step must run on every pull request"

on_block "$ci" | grep -q 'types: \[opened, synchronize, reopened, ready_for_review\]' || fail "pull_request must list its activity types so draft edits can be skipped"
on_block "$ci" | grep -q '^  schedule:' || fail "a nightly schedule must run the full checks and warm the caches"
on_block "$ci" | grep -q '^  workflow_dispatch:' || fail "ci must be runnable by hand"
on_block "$ci" | grep -q '^  push:' && fail "ci must not run on pushes to master: the ruleset requires an up-to-date branch, so the merge run repeats the pull request run (ADR-5)"
grep -q '"strict_required_status_checks_policy": true' "$ruleset" || fail "dropping the push run is safe only while the ruleset requires up-to-date branches"
grep -q '"context": "ci-ok"' "$ruleset" || fail "the ruleset must require ci-ok"
grep -q '"required_approving_review_count": 0' "$ruleset" || fail "one owner cannot approve their own pull request: the ruleset requires no approval (ADR-5)"
grep -q '"require_last_push_approval": false' "$ruleset" || fail "requiring approval of the last push locks out a one-owner repository (ADR-5)"

jobs=$(awk '/^jobs:/{j=1; next} j && /^  [a-z-]+:$/ {gsub(/[ :]/, ""); print}' "$ci" | tr '\n' ' ')
[ "$jobs" = "ci ci-ok " ] || fail "ci.yml must have exactly the jobs ci and ci-ok (every job bills a rounded-up minute); found: $jobs"
[ "$(job_runner ci)" = ubuntu-latest ] || fail "the ci job must run on 2-core ubuntu-latest; on ubuntu-slim it hit the 15-minute limit"
[ "$(job_runner ci-ok)" = ubuntu-slim ] || fail "ci-ok only does bookkeeping and must run on the 1-core ubuntu-slim runner"
job_block ci | awk '/^    if:/{p=1} p && /^    runs-on:/{exit} p{print}' | grep -q 'github.event.pull_request.draft' || fail "the ci job must skip draft pull requests"
job_block ci-ok | grep -q '^    if: always()' || fail "ci-ok must always report, the ruleset requires it"
grep -q 'cancel-in-progress' "$ci" || fail "superseded runs must be cancelled"
grep -q 'macos' "$ci" && fail "ci.yml must not use macOS runners"
grep -q 'id-token' "$ci" && fail "ci.yml needs no id-token permission"
grep -q 'codecov' "$ci" && fail "ci.yml must not use the Codecov action: the organization does not allow it, and an action that cannot start leaves ci-ok unreported"
[ -f "$root/.github/workflows/coverage.yml" ] && fail "coverage.yml needs codecov/codecov-action, which the organization does not allow; the floor is enforced in ci.yml"

grep -q 'gh pr review' "$root"/.github/workflows/*.yml && fail "no workflow may approve a pull request"
grep -q 'pull-requests: write' "$ci" && fail "ci.yml needs no pull-requests: write"
grep -q 'can_approve_pull_request_reviews=false' "$root/scripts/apply-settings.sh" || fail "Actions must not be allowed to approve pull requests"
grep -h 'secrets\.' "$root"/.github/workflows/*.yml | grep -v 'secrets\.GITHUB_TOKEN' | grep -q . && fail "workflows use only the automatic GITHUB_TOKEN, no stored secrets"
# shellcheck disable=SC2016
grep -q 'if: ${{ !github.event.repository.private }}' "$rel" || fail "attestation needs a public repository on this plan"

step_block conflict-markers | grep -q '^        if:' && fail "the conflict marker check needs no toolchain and must run on every change, docs included"
step_block conflict-markers | grep -q 'git grep' || fail "ci must check for merge conflict markers without a toolchain"

grep -q "'!\*\*/\*.md'" "$ci" && fail "the go filter skips only named documentation paths: '!**/*.md' also skips embedded skill and role files that tests read"
grep -q "'!docs/\*\*'" "$ci" || fail "the go filter must skip docs/**"
grep -q -e "- '\*\*'" "$ci" || fail "the go filter must start from every path and subtract documentation"

grep -q 'cache: true' "$ci" || fail "setup-go's own cache is the Go cache; do not hand-build one"
grep -q 'actions/cache' "$ci" && fail "use the caching built into setup-go and setup-node, not a hand-built actions/cache layer"
grep -q 'cmd-race' "$ci" || fail "ci must run the cmd tests three times somewhere"
step_block verify | grep -q 'GITHUB_EVENT_NAME" != pull_request' || fail "cmd-race must run only on the nightly and manual runs, not on pull requests"
for s in fmt vet check-generated tidy build vuln race cover scripts setup-dry-run; do
	step_block verify | grep -q "$s" || fail "stage $s must run on every pull request that changes code"
done

allowed='^(actions|github)/|^(dorny/paths-filter|goreleaser/goreleaser-action|raven-actions/actionlint)@'
for wf in "$root"/.github/workflows/*.yml; do
	uses=$(grep -h 'uses:' "$wf" | sed 's/.*uses: *//; s/ .*//')
	for use in $uses; do
		printf '%s\n' "$use" | grep -Eq "$allowed" || fail "$(basename "$wf") uses $use, which is not on the organization's allowed actions"
		printf '%s\n' "$use" | grep -Eq '^(actions|github)/|@[0-9a-f]{40}$' || fail "$(basename "$wf") must pin $use to a full commit SHA"
	done
done

on_block "$rel" | grep -q 'branches: \[master\]' || fail "a merge to master must cut the release; release.yml must run on pushes to master"
on_block "$rel" | grep -q 'CHANGELOG.md' || fail "release.yml must start on master only when CHANGELOG.md changes"
grep -q 'sh scripts/release-version.sh CHANGELOG.md' "$rel" || fail "release.yml must take the version from CHANGELOG.md through scripts/release-version.sh"
grep -q 'sh scripts/release-pending.sh CHANGELOG.md' "$rel" || fail "a run that releases nothing must warn about unreleased entries"
grep -q '::warning ' "$rel" || fail "the unreleased warning must show on the run page"
grep -q 'sh scripts/release-notes.sh .* CHANGELOG.md' "$rel" || fail "the release text must come from the CHANGELOG section through scripts/release-notes.sh"
grep -q -- '--release-notes' "$rel" || fail "goreleaser must publish the CHANGELOG notes, not commit subjects"
grep -q 'cancel-in-progress: false' "$rel" || fail "a release in progress must never be cancelled"
grep -q 'GITHUB_REF" != refs/heads/master' "$rel" || fail "a manual run on a branch must never tag a release; only master or a v* tag may release"
[ "$(awk '/^  version:$/{v=1} v && /^    runs-on:/{sub(/^    runs-on: */, ""); print; exit}' "$rel")" = ubuntu-slim ] || fail "the version check runs on every merge and must use ubuntu-slim"
grep -q 'persist-credentials: true' "$rel" && fail "release.yml must not persist git credentials"
tpl="$root/.github/pull_request_template.md"
[ -f "$tpl" ] || fail ".github/pull_request_template.md is missing"
for heading in What Why Impact "Release notes"; do
	grep -qx "## $heading" "$tpl" || fail "the pull request template lacks the '## $heading' heading"
done
grep -q 'at most 4 bullets' "$tpl" || fail "the pull request template must say 'at most 4 bullets'"
echo "ok: ci cost rules hold"
