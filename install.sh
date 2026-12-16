#!/bin/sh
set -eu

main() {
REPO="krafterlabs/agent-control-plane"

usage() {
	cat <<EOF
Install acp from a GitHub release.

Environment:
  ACP_VERSION      release tag (default: latest)
  ACP_INSTALL_DIR  target directory (default: \$HOME/.local/bin)
  ACP_LATEST_URL   test-only: URL whose last path element is the latest tag
  ACP_BASE_URL     download base URL (default: https://github.com/$REPO/releases/download/<tag>)
  ACP_OS, ACP_ARCH test-only overrides for platform detection

This script verifies the archive against checksums.txt before installing and never
runs 'acp setup'. When done it prints the next steps: acp doctor, then acp setup -g
(installs agents, skills and hooks for every supported host; preview with
acp setup --plan -g).
EOF
}

case "${1:-}" in
-h | --help)
	usage
	exit 0
	;;
"") ;;
*)
	usage >&2
	exit 2
	;;
esac

die() {
	echo "install: $*" >&2
	exit 1
}

[ -n "${HOME:-}" ] || die "HOME is not set"

os=${ACP_OS:-$(uname -s | tr '[:upper:]' '[:lower:]')}
case "$os" in
linux | darwin) ;;
*) die "unsupported operating system '$os' (Ubuntu/Linux and macOS only)" ;;
esac

arch=${ACP_ARCH:-$(uname -m)}
case "$arch" in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) die "unsupported architecture '$arch' (amd64 and arm64 only)" ;;
esac

proto='=https'
if [ -n "${ACP_TEST_MODE:-}" ]; then
	proto='=https,file'
fi

if command -v curl >/dev/null 2>&1; then
	fetch() { curl -fsSL --proto "$proto" --proto-redir '=https' --retry 3 --connect-timeout 10 -o "$2" "$1"; }
	if [ -t 2 ]; then
		fetch_big() { curl -fSL -# --proto "$proto" --proto-redir '=https' --retry 3 --connect-timeout 10 -o "$2" "$1"; }
	else
		fetch_big() { fetch "$1" "$2"; }
	fi
elif command -v wget >/dev/null 2>&1; then
	fetch() { wget -q --https-only -O "$2" "$1"; }
	if [ -t 2 ]; then
		fetch_big() { wget -q --show-progress --https-only -O "$2" "$1"; }
	else
		fetch_big() { fetch "$1" "$2"; }
	fi
else
	die "need curl or wget"
fi

if command -v sha256sum >/dev/null 2>&1; then
	sha256() { sha256sum "$1" | cut -d' ' -f1; }
elif command -v shasum >/dev/null 2>&1; then
	sha256() { shasum -a 256 "$1" | cut -d' ' -f1; }
else
	die "need sha256sum or shasum to verify the download"
fi

latest_tag() {
	latest_url="https://github.com/$REPO/releases/latest"
	[ -z "${ACP_TEST_MODE:-}" ] || latest_url=${ACP_LATEST_URL:-$latest_url}
	if command -v curl >/dev/null 2>&1; then
		url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$latest_url") || return 1
	else
		url=$(wget -q --max-redirect=0 -S -O /dev/null "$latest_url" 2>&1 | sed -n 's/^ *[Ll]ocation: *//p' | tr -d '\r' | head -n 1) || return 1
	fi
	tag=${url##*/}
	case "$tag" in v[0-9]*) printf '%s\n' "$tag" ;; *) return 1 ;; esac
}

version=${ACP_VERSION:-}
if [ -z "$version" ]; then
	echo "install: resolving latest release" >&2
	version=$(latest_tag) || die "could not resolve the latest release of $REPO; set ACP_VERSION"
fi
tag="v${version#v}"
ver=${tag#v}

archive="acp_${ver}_${os}_${arch}.tar.gz"
base=${ACP_BASE_URL:-https://github.com/$REPO/releases/download/$tag}
case "$base" in
https://*) ;;
file://*) [ -n "${ACP_TEST_MODE:-}" ] || die "file:// sources are for tests only (set ACP_TEST_MODE=1)" ;;
*) die "refusing to download over an insecure or unknown scheme: $base" ;;
esac
dir=${ACP_INSTALL_DIR:-$HOME/.local/bin}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM

how=latest
[ -z "${ACP_VERSION:-}" ] || how=pinned
echo "install: downloading $archive ($tag, $how)" >&2
fetch "$base/checksums.txt" "$tmp/checksums.txt" &
sums_pid=$!
if ! fetch_big "$base/$archive" "$tmp/$archive"; then
	wait "$sums_pid" || true
	die "could not download $base/$archive"
fi
wait "$sums_pid" || die "could not download $base/checksums.txt"

echo "install: verifying checksum" >&2

want=$(awk -v n="$archive" '$2 == n { print $1 }' "$tmp/checksums.txt")
[ -n "$want" ] || die "$archive is not listed in checksums.txt"
got=$(sha256 "$tmp/$archive")
[ "$want" = "$got" ] || die "checksum mismatch for $archive (expected $want, got $got); nothing installed"

mkdir "$tmp/x"
tar -xzmf "$tmp/$archive" -C "$tmp/x"
[ -f "$tmp/x/acp" ] || die "archive does not contain acp"

mkdir -p "$dir"
install -m 0755 "$tmp/x/acp" "$dir/.acp.$$"
mv -f "$dir/.acp.$$" "$dir/acp"

echo "install: installed $dir/acp" >&2
"$dir/acp" version

case "$os" in
darwin) tmux_hint="brew install tmux" ;;
*) tmux_hint="sudo apt install tmux" ;;
esac

path_hint=""
case ":$PATH:" in
*":$dir:"*) ;;
*) path_hint="
  export PATH=\"$dir:\$PATH\"   # $dir is not on PATH; add it to your shell profile so hooks can run acp" ;;
esac

cat <<EOF

Next steps (nothing was configured):
  $tmux_hint                # acp runs workers in tmux 3.2 or newer$path_hint
  acp doctor                # check tmux, PATH and provider CLIs
  acp setup --plan -g       # preview what setup would write
  acp setup -g              # install agents, skills and hooks for every supported host
EOF
}

main "$@"
