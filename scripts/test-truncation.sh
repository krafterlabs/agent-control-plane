#!/bin/sh
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

mkdir -p "$tmp/rel"
: >"$tmp/rel/checksums.txt"

total=$(wc -l <"$root/install.sh")
n=1
while [ "$n" -lt "$total" ]; do
	head -n "$n" "$root/install.sh" >"$tmp/part.sh"
	ACP_TEST_MODE=1 ACP_BASE_URL="file://$tmp/rel" ACP_VERSION=v0.0.0-test ACP_INSTALL_DIR="$tmp/bin" HOME="$tmp/home" \
		sh "$tmp/part.sh" >"$tmp/out" 2>&1 </dev/null || true
	if grep -q "install: downloading" "$tmp/out" || [ -e "$tmp/bin" ]; then
		fail "install.sh cut after line $n of $total still ran: $(cat "$tmp/out")"
	fi
	n=$((n + 1))
done

total=$(wc -l <"$root/uninstall.sh")
n=1
while [ "$n" -lt "$total" ]; do
	rm -rf "$tmp/uhome"
	mkdir -p "$tmp/uhome/.local/bin"
	: >"$tmp/uhome/.local/bin/acp"
	head -n "$n" "$root/uninstall.sh" >"$tmp/part.sh"
	HOME="$tmp/uhome" PATH=/usr/bin:/bin sh "$tmp/part.sh" --yes >"$tmp/out" 2>&1 </dev/null || true
	[ -e "$tmp/uhome/.local/bin/acp" ] || fail "uninstall.sh cut after line $n of $total removed the binary: $(cat "$tmp/out")"
	n=$((n + 1))
done

echo "test-truncation: ok"
