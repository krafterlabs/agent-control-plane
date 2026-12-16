#!/bin/sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
profile=${1:-bin/cover.out}
[ -f "$profile" ] || {
	echo "cover-check: no profile at $profile" >&2
	exit 2
}
floor=$(sed -n 's/^ *target: *\([0-9.]*\)%.*/\1/p' "$root/codecov.yml" | head -n 1)
[ -n "$floor" ] || {
	echo "cover-check: no target in codecov.yml" >&2
	exit 2
}

awk -v floor="$floor" '
	NR == 1 { next }
	$1 ~ /\/[a-z]+mock\// || $1 ~ /wire_gen\.go:/ { next }
	{
		if (!($1 in stmts)) order[n++] = $1
		stmts[$1] = $2
		if ($3 > 0) hit[$1] = 1
	}
	END {
		for (i = 0; i < n; i++) {
			k = order[i]
			total += stmts[k]
			if (k in hit) covered += stmts[k]
		}
		pct = total ? 100 * covered / total : 0
		printf "coverage %.1f%% of %d statements (floor %s%%, generated code excluded)\n", pct, total, floor
		if (pct + 0.0001 < floor) {
			printf "coverage %.1f%% is below the %s%% floor in codecov.yml\n", pct, floor
			exit 1
		}
	}
' "$profile"
