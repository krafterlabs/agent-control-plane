#!/bin/sh
set -eu

changelog=${1:?usage: release-cut.sh CHANGELOG DATE}
day=${2:?usage: release-cut.sh CHANGELOG DATE}

pending=$(sh "$(dirname "$0")/release-pending.sh" "$changelog")
[ -n "$pending" ] || exit 0

last=$(sed -n 's/^## \[\([0-9]*\.[0-9]*\.[0-9]*\)\] - .*/\1/p' "$changelog" | head -n 1)
last=${last:-0.0.0}
bump=$(awk '
	/^## / { pending = /^## \[Unreleased\]/; next }
	pending && /^### (Added|Changed|Removed)/ { minor = 1 }
	END { print minor ? "minor" : "patch" }
' "$changelog")
major=${last%%.*}
rest=${last#*.}
minor=${rest%%.*}
patch=${rest#*.}
if [ "$bump" = minor ]; then
	next=$major.$((minor + 1)).0
else
	next=$major.$minor.$((patch + 1))
fi

cut=$(awk -v head="## [$next] - $day" '
	{ print }
	/^## \[Unreleased\]/ { print ""; print head }
' "$changelog")
printf '%s\n' "$cut" >"$changelog"
echo "v$next"
