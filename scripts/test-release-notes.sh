#!/bin/sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

cat >"$tmp/CHANGELOG.md" <<'EOF'
# Changelog

Intro text.

## [Unreleased]

### Fixed
- not released yet

## [0.5.0] - 2026-12-20

### Added
- a new command

### Fixed
- a crash

## [0.4.0] - 2026-12-16

### Changed
- the first release
EOF

out=$(GITHUB_REPOSITORY=o/r sh "$root/scripts/release-notes.sh" 0.5.0 "$tmp/CHANGELOG.md") || fail "a listed version was refused"
printf '%s\n' "$out" | head -n 1 | grep -qx 'acp 0.5.0, released 2026-12-20' || fail "the first line must name the version and date, got: $(printf '%s\n' "$out" | head -n 1)"
printf '%s\n' "$out" | grep -qx -- '- a new command' || fail "the Added line is missing"
printf '%s\n' "$out" | grep -qx -- '- a crash' || fail "the Fixed line is missing"
printf '%s\n' "$out" | grep -q 'not released yet' && fail "the Unreleased section leaked into the notes"
printf '%s\n' "$out" | grep -q 'the first release' && fail "the next version leaked into the notes"
printf '%s\n' "$out" | grep -q 'ACP_VERSION=v0.5.0' || fail "the install line must pin the version"
printf '%s\n' "$out" | grep -q 'acp update' || fail "the update line is missing"
printf '%s\n' "$out" | grep -q 'https://github.com/o/r/blob/v0.5.0/CHANGELOG.md' || fail "the changelog link must use the repository and tag"

out=$(sh "$root/scripts/release-notes.sh" v0.4.0 "$tmp/CHANGELOG.md") || fail "a v-prefixed version was refused"
printf '%s\n' "$out" | grep -qx -- '- the first release' || fail "the last section must be printed to the end of the file"
printf '%s\n' "$out" | grep -q 'krafterlabs/agent-control-plane' || fail "the repository must default to krafterlabs/agent-control-plane"

if sh "$root/scripts/release-notes.sh" 0.9.9 "$tmp/CHANGELOG.md" >/dev/null 2>&1; then fail "a version missing from the changelog was accepted"; fi

printf '# Changelog\n\n## [0.6.0] - 2026-12-21\n\n## [0.5.0] - 2026-12-20\n- x\n' >"$tmp/empty.md"
if sh "$root/scripts/release-notes.sh" 0.6.0 "$tmp/empty.md" >/dev/null 2>&1; then fail "a version with an empty section was accepted"; fi

echo "ok: release notes verified"
