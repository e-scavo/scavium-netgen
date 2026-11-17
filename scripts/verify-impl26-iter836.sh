#!/usr/bin/env bash
set -euo pipefail

# Execute after applying the cumulative 836 patch to implementation 26.
# This script does not connect to a live EVM chain or deploy anything.
cd "$(dirname "${BASH_SOURCE[0]}")/.."

if ! command -v go >/dev/null 2>&1; then
  echo 'ERROR: Go is not installed' >&2
  exit 1
fi
version="$(GOTOOLCHAIN=local go version | awk '{print $3}')"
case "$version" in
  go1.*) ;;
  *) echo "ERROR: unrecognized Go version: $version" >&2; exit 1 ;;
esac
minor="${version#go1.}"
minor="${minor%%.*}"
if [[ ! "$minor" =~ ^[0-9]+$ ]] || (( minor < 24 )); then
  echo "ERROR: Go >= 1.24 is required; installed: $version" >&2
  exit 1
fi

echo '=== Targeted fenced recovery regression (828-836) ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFencedRecovery(828|829|830|831|832)' -timeout 900s

echo '=== Full test suite ==='
go test -count=1 ./... -timeout 900s

echo '=== Full race suite ==='
go test -race -count=1 ./... -timeout 900s

echo 'PASS: implementation 26 / cumulative iteration 836 automated suites'
