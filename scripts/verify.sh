#!/bin/sh
set -u

table() {
	if [ -n "${VERIFY_TABLE:-}" ]; then
		cat "$VERIFY_TABLE"
		return
	fi
	cat <<'EOF'
fmt|fast|make -s fmt
vet|fast|go vet ./... && GOOS=darwin GOARCH=amd64 go vet ./... && GOOS=darwin GOARCH=arm64 go vet ./...
check-generated|fast|make -s check-generated
tidy|all|go mod tidy -diff
build|fast|make -s build
vuln|all|go tool govulncheck ./...
unit|fast|go test -count=1 $(make -s test-pkgs)
race|all|mkdir -p bin && go test -race -count=1 -shuffle=on -covermode=atomic -coverprofile=bin/cover.out $(make -s test-pkgs)
cover|all|sh scripts/cover-check.sh bin/cover.out
cmd-race|all|go test -race -count=3 ./cmd/...
scripts|all|make -s test-scripts
no-python|all|sh scripts/no-python.sh
goreleaser-check|all|command -v goreleaser >/dev/null 2>&1 && goreleaser check
goreleaser-snapshot|all|command -v goreleaser >/dev/null 2>&1 && goreleaser build --snapshot --clean
setup-dry-run|all|make -s setup DRY_RUN=1 ACP_INSTALL_HOME="$(mktemp -d)"
EOF
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
table >"$tmp/table"

mode=${1:-all}
case "$mode" in
list)
	while IFS='|' read -r name tier _; do
		printf '%s (%s)\n' "$name" "$tier"
	done <"$tmp/table"
	exit 0
	;;
all | fast) ;;
*)
	mode=named
	for want in "$@"; do
		grep -q "^$want|" "$tmp/table" || {
			echo "verify: unknown stage $want" >&2
			exit 2
		}
	done
	;;
esac

named() {
	for w in "$@"; do
		[ "$w" = "$stage" ] && return 0
	done
	return 1
}

: >"$tmp/summary"
failed=""
while IFS='|' read -r stage tier cmd; do
	case "$mode" in
	fast) [ "$tier" = fast ] || continue ;;
	named) named "$@" || continue ;;
	all) [ "$stage" != unit ] || continue ;;
	esac
	echo "==> $stage"
	start=$(date +%s)
	if sh -c "$cmd" </dev/null; then
		status=PASS
	else
		status=FAIL
	fi
	secs=$(($(date +%s) - start))
	printf '%s %s %ss\n' "$status" "$stage" "$secs" >>"$tmp/summary"
	if [ "$status" = FAIL ]; then
		failed=$stage
		break
	fi
done <"$tmp/table"

echo
echo "verify summary"
while read -r status stage secs; do
	printf '  %s %-22s %s\n' "$status" "$stage" "$secs"
done <"$tmp/summary"
if [ -n "$failed" ]; then
	echo "FAIL (stopped at $failed)"
	exit 1
fi
echo "PASS"
