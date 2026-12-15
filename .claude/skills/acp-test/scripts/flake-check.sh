#!/usr/bin/env bash
set -euo pipefail
export PATH="$HOME/.local/go/bin:$PATH"
cd "$(git rev-parse --show-toplevel)"
if ! command -v tmux >/dev/null; then
  echo "tmux missing: e2e and PTY tests would skip, so this check proves less" >&2
fi
echo "== internal: shuffled, -race, count=3"
go test -race -count=3 -shuffle=on ./internal/...
echo "== cmd: -race, count=${CMD_COUNT:-3}"
go test -race -count="${CMD_COUNT:-3}" ./cmd/...
echo "flake check passed"
