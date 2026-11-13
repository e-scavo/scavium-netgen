#!/usr/bin/env bash
# Deterministic local acceptance gate. Does not enable any production feature.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
if ! command -v go >/dev/null 2>&1; then
  echo 'Go toolchain is required' >&2
  exit 1
fi
required='1.24'
installed="$(go version | sed -n 's/.* go\([0-9]*\.[0-9]*\).*/\1/p')"
if [ -z "$installed" ]; then
  echo 'Unable to identify Go version' >&2
  exit 1
fi
major="${installed%%.*}"
minor="${installed#*.}"
if [ "$major" -lt 1 ] || { [ "$major" -eq 1 ] && [ "$minor" -lt 24 ]; }; then
  echo "Go ${required}+ required; found ${installed}" >&2
  exit 1
fi
if [ -n "$(gofmt -l cmd/scavium-faucet -e)" ]; then
  echo 'gofmt check failed' >&2
  exit 1
fi
for script in scripts/*.sh; do bash -n "$script"; done
printf '%s\n' 'Running uncached repository tests...'
go test -count=1 ./...
printf '%s\n' 'Running uncached faucet race tests...'
go test -race -count=1 ./cmd/scavium-faucet/...
printf '%s\n' 'Local PhaseX.7 acceptance checks passed; live trusted-RPC and deployment smoke remain separate gates.'
