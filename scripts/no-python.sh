#!/bin/sh
set -eu

cd "$(git rev-parse --show-toplevel)"
bad=0
report() {
	echo "no-python: $*" >&2
	bad=1
}

files=$(git ls-files --cached --others --exclude-standard)

hits=$(printf '%s\n' "$files" | grep -Ei '(^|/)(.*\.(py|pyi|pyc|pyw|ipynb)|pyproject\.toml|setup\.(py|cfg)|requirements.*\.txt|Pipfile(\.lock)?|poetry\.lock|uv\.lock|tox\.ini|conftest\.py|__pycache__/.*|\.python-version)$' || true)
[ -z "$hits" ] || report "Python files are tracked:
$hits"

shebangs=""
for f in $files; do
	[ -f "$f" ] || continue
	if [ "$(head -c 2 "$f" 2>/dev/null)" = "#!" ] && head -n 1 "$f" | grep -Eq 'python'; then
		shebangs="$shebangs $f"
	fi
done
[ -z "$shebangs" ] || report "Python shebang in:$shebangs"

uses=$(printf '%s\n' "$files" | grep -E '^(install\.sh$|scripts/|\.github/|Makefile$|internal/.*\.go$|cmd/.*\.go$|go\.mod$)' | xargs grep -nEi '\bpython3?\b|\bpip3?\b|\bpytest\b|\bvirtualenv\b' 2>/dev/null | grep -v 'no-python' || true)
[ -z "$uses" ] || report "Python is invoked from code or CI:
$uses"

[ "$bad" -eq 0 ] || exit 1
echo "no-python: ok"
