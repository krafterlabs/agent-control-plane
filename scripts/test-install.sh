#!/bin/sh
set -eu

here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

case "$(uname -s)" in Linux) os=linux ;; Darwin) os=darwin ;; *) fail "unsupported host" ;; esac
case "$(uname -m)" in x86_64 | amd64) arch=amd64 ;; aarch64 | arm64) arch=arm64 ;; *) fail "unsupported host arch" ;; esac

rel="$tmp/release"
mkdir -p "$rel" "$tmp/stage"
root=$(cd "$here/.." && pwd)
installer="$root/install.sh"
(cd "$root" && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X acp/internal/cli.Version=v0.0.0-test" -o "$tmp/stage/acp" ./cmd/acp)
archive="$rel/acp_0.0.0-test_${os}_${arch}.tar.gz"
tar -czf "$archive" -C "$tmp/stage" acp
(cd "$rel" && sha256sum acp_*.tar.gz >checksums.txt)
[ -s "$rel/checksums.txt" ] || fail "checksums.txt missing"

ok="$tmp/ok"
out=$(ACP_TEST_MODE=1 ACP_BASE_URL="file://$rel" ACP_VERSION=v0.0.0-test ACP_INSTALL_DIR="$ok" HOME="$tmp/home" sh "$installer" 2>"$tmp/ok.err") || fail "install failed: $out $(cat "$tmp/ok.err")"
for step in "install: downloading acp_0.0.0-test_${os}_${arch}.tar.gz (v0.0.0-test, pinned)" "install: verifying checksum" "install: installed $ok/acp"; do
	grep -q "$step" "$tmp/ok.err" || fail "step line missing on stderr: $step"
done
case "$out" in *"acp setup -g"*) ;; *) fail "next steps must contain acp setup -g: $out" ;; esac
case "$out" in *"acp doctor"*) ;; *) fail "next steps must contain acp doctor" ;; esac
case "$out" in *"nothing was configured"*) ;; *) fail "next steps must say nothing was configured" ;; esac
[ -x "$ok/acp" ] || fail "binary not installed"
[ "$("$ok/acp" version)" = "acp v0.0.0-test" ] || fail "unexpected version output: $("$ok/acp" version)"
case "$out" in *"acp setup --apply"*) fail "installer must not suggest applying setup" ;; esac
if [ -e "$tmp/home/.config" ] || [ -e "$tmp/home/.acp" ] || [ -e "$tmp/home/.claude" ]; then fail "installer touched the home directory"; fi

latest="$tmp/latest"
mkdir -p "$latest/releases"
: >"$latest/releases/v0.0.0-test"
lout=$(env -u ACP_VERSION ACP_TEST_MODE=1 ACP_LATEST_URL="file://$latest/releases/v0.0.0-test" ACP_BASE_URL="file://$rel" ACP_INSTALL_DIR="$tmp/latest-install" HOME="$tmp/home" sh "$installer" 2>"$tmp/latest.err") || fail "latest install failed: $lout"
grep -q 'install: resolving latest release' "$tmp/latest.err" || fail "resolving step line missing"
grep -q '(v0.0.0-test, latest)' "$tmp/latest.err" || fail "latest install did not report the resolved version"
[ "$("$tmp/latest-install/acp" version)" = "acp v0.0.0-test" ] || fail "latest install produced the wrong binary"

tampered="$tmp/tampered"
mkdir "$tampered"
cp "$rel"/* "$tampered/"
printf 'x' >>"$tampered/$(basename "$archive")"
bad="$tmp/bad-install"
if ACP_TEST_MODE=1 ACP_BASE_URL="file://$tampered" ACP_VERSION=v0.0.0-test ACP_INSTALL_DIR="$bad" HOME="$tmp/home" sh "$installer" >/dev/null 2>"$tmp/tamper.err"; then
	fail "a tampered archive was installed"
fi
grep -q 'checksum mismatch' "$tmp/tamper.err" || fail "tamper error did not mention the checksum"
[ ! -e "$bad/acp" ] || fail "binary exists after a failed install"

unlisted="$tmp/unlisted"
mkdir "$unlisted"
cp "$rel/$(basename "$archive")" "$unlisted/"
: >"$unlisted/checksums.txt"
if ACP_TEST_MODE=1 ACP_BASE_URL="file://$unlisted" ACP_VERSION=v0.0.0-test ACP_INSTALL_DIR="$tmp/unlisted-install" HOME="$tmp/home" sh "$installer" >/dev/null 2>&1; then
	fail "an archive missing from checksums.txt was installed"
fi

nosums="$tmp/nosums"
mkdir "$nosums"
cp "$rel/$(basename "$archive")" "$nosums/"
if ACP_TEST_MODE=1 ACP_BASE_URL="file://$nosums" ACP_VERSION=v0.0.0-test ACP_INSTALL_DIR="$tmp/nosums-install" HOME="$tmp/home" sh "$installer" >/dev/null 2>"$tmp/nosums.err"; then
	fail "an install without checksums.txt succeeded"
fi
grep -q 'checksums.txt' "$tmp/nosums.err" || fail "missing checksums error did not name checksums.txt"
[ ! -e "$tmp/nosums-install/acp" ] || fail "binary exists after a failed checksum download"

if ACP_OS=plan9 ACP_TEST_MODE=1 ACP_BASE_URL="file://$rel" ACP_VERSION=v0.0.0-test ACP_INSTALL_DIR="$tmp/plan9" HOME="$tmp/home" sh "$installer" >/dev/null 2>"$tmp/os.err"; then
	fail "an unsupported OS was accepted"
fi
grep -q 'unsupported operating system' "$tmp/os.err" || fail "unsupported OS message missing"

dwin="$tmp/darwin-release"
mkdir "$dwin"
fix="$tmp/fixture"
mkdir "$fix"
printf '#!/bin/sh\necho "acp v0.0.0-test"\n' >"$fix/acp"
chmod 0755 "$fix/acp"
tar -czf "$dwin/acp_0.0.0-test_darwin_arm64.tar.gz" -C "$fix" acp
(cd "$dwin" && sha256sum acp_*.tar.gz >checksums.txt)
if ! ACP_TEST_MODE=1 ACP_OS=darwin ACP_ARCH=arm64 ACP_BASE_URL="file://$dwin" ACP_VERSION=v0.0.0-test ACP_INSTALL_DIR="$tmp/darwin" HOME="$tmp/home" sh "$installer" >"$tmp/darwin.out" 2>"$tmp/darwin.err"; then
	fail "a darwin archive was refused: $(cat "$tmp/darwin.err")"
fi
[ -x "$tmp/darwin/acp" ] || fail "darwin binary not installed"
grep -q 'brew install tmux' "$tmp/darwin.out" || fail "macOS next step should mention brew install tmux"

if env -u HOME sh "$installer" >/dev/null 2>&1; then
	fail "install ran without HOME"
fi

echo "ok: build, checksums and install verified"
