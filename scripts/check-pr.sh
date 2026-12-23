#!/bin/sh
# The PR title becomes the squash commit title and the body its message.
set -eu

fail() {
  echo "$1" >&2
  exit 1
}

printf '%s\n' "$PR_TITLE" | grep -Eq '^(feat|fix|docs|refactor|test|chore|ci|build|perf|revert)(\([a-z0-9._/-]+\))?!?: .+' ||
  fail "PR title must follow Conventional Commits, e.g. 'feat(api): add health check'"

[ "${PR_AUTHOR:-}" = "dependabot[bot]" ] && exit 0

for heading in What Why Impact "Release notes"; do
  printf '%s\n' "${PR_BODY:-}" | tr -d '\r' | grep -qx "## $heading" || fail "PR description is missing '## $heading'"
done
