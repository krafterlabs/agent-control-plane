#!/bin/sh
# shellcheck disable=SC2016
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

mkdir -p "$tmp/bin" "$tmp/dist" "$tmp/tap/Formula" "$tmp/tap/scripts"
: >"$tmp/dist/acp_1.2.3_linux_amd64.tar.gz"
: >"$tmp/dist/checksums.txt"
: >"$tmp/dist/secret.txt"
printf '      url "https://github.com/krafterlabs/agent-control-plane/releases/download/v1.0.0/acp_1.0.0_linux_amd64.tar.gz"\n' >"$tmp/tap/Formula/acp.rb"
printf 'echo "bumped $1 $2" >>"$LOG"\n' >"$tmp/tap/scripts/bump.sh"
cat >"$tmp/bin/gh" <<'STUB'
#!/bin/sh
echo "gh $*" >>"$LOG"
case "$1 $2" in
"release view") exit 1 ;;
"repo clone") cp -R "$FAKE_TAP/." "$4" ;;
"pr list") echo "$EXISTING_PR" ;;
esac
STUB
printf '#!/bin/sh\necho "git $*" >>"$LOG"\n' >"$tmp/bin/git"
chmod +x "$tmp/bin/gh" "$tmp/bin/git"

run() {
	: >"$tmp/log"
	PATH="$tmp/bin:$PATH" LOG="$tmp/log" FAKE_TAP="$tmp/tap" TAP_DIR="$tmp/clone" GH_TOKEN="$1" EXISTING_PR="${2:-}" \
		sh "$root/scripts/publish-tap.sh" v1.2.3 "$tmp/dist" >"$tmp/out" 2>&1
	code=$?
	rm -rf "$tmp/clone"
	return $code
}

run "" || fail "without a token it must skip, not fail"
[ -s "$tmp/log" ] && fail "without a token it must call neither gh nor git"

run s3cret-token || fail "publish failed: $(cat "$tmp/out")"
grep -q 'gh release create acp-v1.2.3 --repo krafterlabs/homebrew-tap' "$tmp/log" || fail "no release on the tap"
grep -q 'gh release upload acp-v1.2.3 .*acp_1.2.3_linux_amd64.tar.gz .*checksums.txt' "$tmp/log" || fail "archives and checksums not uploaded"
grep -q 'secret.txt' "$tmp/log" && fail "only archives and checksums may be published"
grep -q 'bumped Formula/acp.rb 1.2.3' "$tmp/log" || fail "formula not bumped"
grep -q 'git .*push .*acp-1.2.3' "$tmp/log" || fail "branch not pushed"
grep -q 'gh pr create' "$tmp/log" || fail "no pull request"
grep -q 's3cret-token' "$tmp/log" "$tmp/out" && fail "the token reached a command line or the output"

run s3cret-token 9 || fail "a second run must succeed"
grep -q 'gh pr create' "$tmp/log" && fail "it must not open a second pull request"

rel="$root/.github/workflows/release.yml"
grep -q 'sh scripts/publish-tap.sh' "$rel" || fail "release.yml must publish to the tap"
grep -q 'if: ${{ !github.event.repository.private }}' "$rel" || fail "attestation needs a public repository on this plan"
[ "$(grep -c 'secrets.HOMEBREW_TAP_TOKEN' "$rel")" = 1 ] || fail "the tap token belongs to exactly one step"
echo "test-publish-tap: ok"
