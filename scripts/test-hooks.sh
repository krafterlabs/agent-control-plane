#!/bin/sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

repo="$tmp/repo"
mkdir -p "$repo/scripts" "$tmp/shim"
cp -R "$root/.githooks" "$repo/.githooks"
cp "$root/scripts/no-python.sh" "$repo/scripts/no-python.sh"
cp "$root/scripts/test-hooks.sh" "$repo/scripts/test-hooks.sh"
cp "$root/scripts/verify.sh" "$repo/scripts/verify.sh"
git -C "$repo" init -q
git -C "$repo" config user.name test
git -C "$repo" config user.email test@example.invalid
git -C "$repo" config core.hooksPath .githooks

export SHIM_LOG="$tmp/shim.log"
: >"$SHIM_LOG"
cat >"$tmp/table" <<'EOF'
fmt|fast|echo fmt >>"$SHIM_LOG"
slow|all|echo slow >>"$SHIM_LOG"
unit|fast|echo unit >>"$SHIM_LOG"
EOF
export VERIFY_TABLE="$tmp/table"

run_hook() {
	(cd "$repo" && env PATH="$tmp/shim:$PATH" sh ".githooks/$1") 2>&1
}

printf 'package x\n\nfunc F() int { return 1 }\n' >"$repo/ok.go"
git -C "$repo" add ok.go
out=$(run_hook pre-commit) || fail "pre-commit rejected a formatted file: $out"

printf 'package x\nfunc  F( ) int {return 1}\n' >"$repo/bad.go"
git -C "$repo" add bad.go
if out=$(run_hook pre-commit); then fail "pre-commit accepted an unformatted .go file"; fi
case "$out" in *bad.go*) ;; *) fail "pre-commit did not name the unformatted file: $out" ;; esac
git -C "$repo" rm -q --cached -f bad.go
rm -f "$repo/bad.go"

git -C "$repo" commit -q -m first
printf 'notes\n' >"$repo/NOTES.md"
git -C "$repo" add NOTES.md
printf 'package x\nfunc  G( ) int {return 1}\n' >"$repo/unstaged.go"
out=$(run_hook pre-commit) || fail "pre-commit ran checks for a docs-only commit: $out"
rm -f "$repo/unstaged.go"
git -C "$repo" commit -q -m docs
docs_sha=$(git -C "$repo" rev-parse HEAD)

zero=0000000000000000000000000000000000000000
first_sha=$(git -C "$repo" rev-parse HEAD~1)
: >"$SHIM_LOG"
printf 'refs/heads/x %s refs/heads/x %s\n' "$docs_sha" "$first_sha" | (cd "$repo" && env PATH="$tmp/shim:$PATH" sh .githooks/pre-push origin url) >/dev/null 2>&1 || fail "pre-push failed on a docs-only range"
[ ! -s "$SHIM_LOG" ] || fail "pre-push ran checks for docs-only changes: $(cat "$SHIM_LOG")"

printf 'package x\n\nfunc H() int { return 2 }\n' >"$repo/h.go"
git -C "$repo" add h.go
git -C "$repo" commit -q -m code
code_sha=$(git -C "$repo" rev-parse HEAD)
: >"$SHIM_LOG"
out=$(printf 'refs/heads/x %s refs/heads/x %s\n' "$code_sha" "$docs_sha" | (cd "$repo" && env PATH="$tmp/shim:$PATH" sh .githooks/pre-push origin url) 2>&1) || fail "pre-push failed on a code range: $out"
[ "$(cat "$SHIM_LOG")" = "fmt
unit" ] || fail "pre-push must run only the fast stages: $(cat "$SHIM_LOG")"
case "$out" in *"CI runs -race"*) ;; *) fail "pre-push did not mention that CI runs -race" ;; esac

: >"$SHIM_LOG"
unknown=1111111111111111111111111111111111111111
printf 'refs/heads/x %s refs/heads/x %s\n' "$code_sha" "$unknown" | (cd "$repo" && env PATH="$tmp/shim:$PATH" sh .githooks/pre-push origin url) >/dev/null 2>&1 || fail "pre-push failed on an unknown remote commit"
[ -s "$SHIM_LOG" ] || fail "pre-push skipped the checks when the remote commit is not known locally"

: >"$SHIM_LOG"
printf 'refs/heads/x (delete) %s refs/heads/x %s\n' "$zero" "$code_sha" | (cd "$repo" && env PATH="$tmp/shim:$PATH" sh .githooks/pre-push origin url) >/dev/null 2>&1 || fail "pre-push failed on a branch delete"
[ ! -s "$SHIM_LOG" ] || fail "pre-push ran checks for a branch delete"

for f in "$root/.githooks"/*; do
	if grep -q 'acp setup' "$f"; then fail "$f must never run acp setup"; fi
done

echo "ok: hooks verified"
