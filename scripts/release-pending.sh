#!/bin/sh
set -eu

changelog=${1:?usage: release-pending.sh CHANGELOG}

awk '
	/^## / { pending = /^## \[Unreleased\]/; next }
	pending && /^- / { n++ }
	END { if (n) print n " changelog entries under [Unreleased] are not released. To ship them, move them under a new \"## [X.Y.Z] - date\" heading and merge to master." }
' "$changelog"
