#!/bin/sh
set -eu

here=$(cd "$(dirname "$0")" && pwd)
file="$here/../.github/rulesets/master.json"

case "${1:-}" in
--yes) apply=1 ;;
"") apply=0 ;;
*)
	echo "usage: apply-ruleset.sh [--yes]" >&2
	exit 2
	;;
esac

command -v gh >/dev/null 2>&1 || { echo "apply-ruleset: gh CLI is required" >&2; exit 1; }
repo=$(gh repo view --json nameWithOwner --jq .nameWithOwner)
name=$(sed -n 's/^  "name": "\(.*\)",$/\1/p' "$file")
[ -n "$name" ] || { echo "apply-ruleset: no ruleset name in $file" >&2; exit 1; }
id=$(gh api "repos/$repo/rulesets" --jq ".[] | select(.name == \"$name\") | .id") || {
	echo "apply-ruleset: rulesets are not available for $repo (a private repository on a free plan cannot use them)" >&2
	exit 1
}

echo "repository: $repo"
echo "ruleset:    $name ($( [ -n "$id" ] && echo "update $id" || echo "create" ))"
echo "protects:   refs/heads/master (pull request required, squash only, 1 approval from a person, stale approvals dismissed on push, last push must be approved, threads resolved, status check ci-ok on an up-to-date branch, no force push, no deletion, linear history, repository admins may bypass on a pull request)"

if [ "$apply" -ne 1 ]; then
	echo "dry run: pass --yes to apply"
	exit 0
fi

if [ -n "$id" ]; then
	gh api -X PUT "repos/$repo/rulesets/$id" --input "$file" >/dev/null
else
	gh api -X POST "repos/$repo/rulesets" --input "$file" >/dev/null
fi
echo "applied"
