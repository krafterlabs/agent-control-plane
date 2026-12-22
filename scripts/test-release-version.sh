#!/bin/sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

log() {
	printf '# Changelog\n\n## [Unreleased]\n\n## [%s] - 2026-12-16\n\n### Added\n- x\n\n## [0.4.0] - 2026-12-16\n' "$1" >"$tmp/CHANGELOG.md"
}

printf 'v0.3.0\nv0.4.0\n' >"$tmp/tags"
log 0.5.0
out=$(sh "$root/scripts/release-version.sh" "$tmp/CHANGELOG.md" "$tmp/tags") || fail "a new version was refused"
[ "$out" = v0.5.0 ] || fail "want v0.5.0, got '$out'"

printf 'v0.5.0\n' >>"$tmp/tags"
out=$(sh "$root/scripts/release-version.sh" "$tmp/CHANGELOG.md" "$tmp/tags") || fail "an already tagged version must not be an error"
[ -z "$out" ] || fail "an already tagged version must print nothing, got '$out'"

printf 'v0.3.0\nv0.4.0\n' >"$tmp/tags"
log 0.3.9
if sh "$root/scripts/release-version.sh" "$tmp/CHANGELOG.md" "$tmp/tags" >/dev/null 2>&1; then fail "a version below the latest tag was accepted"; fi

log 0.10.0
printf 'v0.9.0\n' >"$tmp/tags"
out=$(sh "$root/scripts/release-version.sh" "$tmp/CHANGELOG.md" "$tmp/tags") || fail "0.10.0 after 0.9.0 was refused"
[ "$out" = v0.10.0 ] || fail "versions must compare numerically, got '$out'"

printf '# Changelog\n\n## [Unreleased]\n' >"$tmp/CHANGELOG.md"
if sh "$root/scripts/release-version.sh" "$tmp/CHANGELOG.md" "$tmp/tags" >/dev/null 2>&1; then fail "a changelog without a version was accepted"; fi

log '0.5'
if sh "$root/scripts/release-version.sh" "$tmp/CHANGELOG.md" "$tmp/tags" >/dev/null 2>&1; then fail "a version that is not X.Y.Z was accepted"; fi

: >"$tmp/none"
log 0.1.0
out=$(sh "$root/scripts/release-version.sh" "$tmp/CHANGELOG.md" "$tmp/none") || fail "the first release was refused"
[ "$out" = v0.1.0 ] || fail "first release: got '$out'"

out=$(sh "$root/scripts/release-version.sh" "$root/CHANGELOG.md" "$tmp/none")
case "$out" in v[0-9]*.[0-9]*.[0-9]*) ;; *) fail "the repository CHANGELOG has no release version: '$out'" ;; esac

printf '## [Unreleased]\n\n### Added\n- a\n- b\n\n## [0.4.0] - 2026-12-16\n- old\n' >"$tmp/CHANGELOG.md"
out=$(sh "$root/scripts/release-pending.sh" "$tmp/CHANGELOG.md") || fail "pending entries must not be an error"
case "$out" in "2 "*) ;; *) fail "want 2 pending entries, got '$out'" ;; esac

printf '## [Unreleased]\n\n## [0.4.0] - 2026-12-16\n- old\n' >"$tmp/CHANGELOG.md"
out=$(sh "$root/scripts/release-pending.sh" "$tmp/CHANGELOG.md") || fail "an empty Unreleased section must not be an error"
[ -z "$out" ] || fail "nothing pending must print nothing, got '$out'"

if sh "$root/scripts/release-pending.sh" "$tmp/missing.md" >/dev/null 2>&1; then fail "a missing changelog was accepted"; fi

cut() {
	printf '## [Unreleased]\n\n### %s\n- a\n\n## [0.4.2] - 2026-12-16\n- old\n' "$1" >"$tmp/CHANGELOG.md"
	sh "$root/scripts/release-cut.sh" "$tmp/CHANGELOG.md" 2026-12-20
}

for pair in Fixed:v0.4.3 Added:v0.5.0 Changed:v0.5.0 Removed:v0.5.0; do
	out=$(cut "${pair%:*}") || fail "cutting a ${pair%:*} release failed"
	[ "$out" = "${pair#*:}" ] || fail "${pair%:*}: want ${pair#*:}, got '$out'"
done
printf '## [Unreleased]\n\n## [0.5.0] - 2026-12-20\n\n### Removed\n- a\n\n## [0.4.2] - 2026-12-16\n- old\n' >"$tmp/want"
cmp -s "$tmp/CHANGELOG.md" "$tmp/want" || fail "cut changelog differs: $(cat "$tmp/CHANGELOG.md")"
out=$(sh "$root/scripts/release-cut.sh" "$tmp/CHANGELOG.md" 2026-12-21) || fail "nothing to cut must not be an error"
[ -z "$out" ] || fail "nothing to cut must print nothing, got '$out'"
cmp -s "$tmp/CHANGELOG.md" "$tmp/want" || fail "nothing to cut must not change the changelog"

echo "ok: release version verified"
