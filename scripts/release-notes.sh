#!/bin/sh
# shellcheck disable=SC2016
set -eu

ver=${1:?usage: release-notes.sh VERSION CHANGELOG}
changelog=${2:?usage: release-notes.sh VERSION CHANGELOG}
ver=${ver#v}
repo=${GITHUB_REPOSITORY:-krafterlabs/agent-control-plane}

heading=$(grep -m 1 "^## \[$ver\] - " "$changelog" || true)
[ -n "$heading" ] || {
	echo "release-notes: no '## [$ver] - date' section in $changelog" >&2
	exit 1
}
date=${heading##* - }
body=$(awk -v h="$heading" '
	$0 == h { on = 1; next }
	on && /^## \[/ { exit }
	on { print }
' "$changelog" | sed '/./,$!d')
[ -n "$body" ] || {
	echo "release-notes: the $ver section is empty" >&2
	exit 1
}

printf 'acp %s, released %s\n\n%s\n\n' "$ver" "$date" "$body"
printf '### Install or update\n\n'
printf -- '- New install: `curl -fsSL https://raw.githubusercontent.com/%s/master/install.sh | ACP_VERSION=v%s sh`, then `acp setup -g`.\n' "$repo" "$ver"
printf -- '- Existing install: `acp update` replaces the binary and refreshes the installed agents, skills and hooks.\n\n'
printf 'Full changelog: https://github.com/%s/blob/v%s/CHANGELOG.md\n' "$repo" "$ver"
