#!/bin/sh
set -eu

changelog=${1:?usage: release-version.sh CHANGELOG TAGS_FILE}
tags=${2:?usage: release-version.sh CHANGELOG TAGS_FILE}

heading=$(grep -m 1 '^## \[[^]]*\] - ' "$changelog" || true)
[ -n "$heading" ] || {
	echo "release-version: no released version heading in $changelog" >&2
	exit 1
}
ver=$(printf '%s\n' "$heading" | sed 's/^## \[\([^]]*\)\].*/\1/')
printf '%s\n' "$ver" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || {
	echo "release-version: '$ver' is not X.Y.Z" >&2
	exit 1
}
if grep -qx "v$ver" "$tags"; then
	exit 0
fi
latest=$(grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' "$tags" | sed 's/^v//' | sort -t. -k1,1n -k2,2n -k3,3n | tail -n 1)
if [ -n "$latest" ]; then
	top=$(printf '%s\n%s\n' "$latest" "$ver" | sort -t. -k1,1n -k2,2n -k3,3n | tail -n 1)
	[ "$top" = "$ver" ] || {
		echo "release-version: $ver is below the latest tag v$latest" >&2
		exit 1
	}
fi
echo "v$ver"
