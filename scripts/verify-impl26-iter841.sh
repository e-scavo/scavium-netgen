#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
if ! command -v go >/dev/null 2>&1; then
  echo 'ERROR: Go is not installed' >&2
  exit 1
fi
version="$(GOTOOLCHAIN=local go version | awk '{print $3}')"
if [[ ! "$version" =~ ^go1\.([0-9]+)(\.[0-9]+)?([a-z0-9.]*)?$ ]]; then
  echo "ERROR: unrecognized Go version: $version" >&2
  exit 1
fi
if (( ${BASH_REMATCH[1]} < 24 )); then
  echo "ERROR: Go >= 1.24 required; installed: $version" >&2
  exit 1
fi
pkg=./cmd/scavium-faucet/internal/store/sqlite
printf '\n=== Regression 817/818/820/446/648 and cumulative 828-841 ===\n'
go test -count=1 "$pkg" -run '^(TestFencedRecovery(817|818|828|829|830|831|832|838|839|840|841)|TestCancellationFaultCounter820|TestConfirmedPreflight446|TestWatcher648)' -timeout 900s
printf '\n=== Static analysis ===\n'
go vet ./...
printf '\n=== Full suite ===\n'
go test -count=1 ./... -timeout 900s
printf '\n=== Race suite ===\n'
go test -race -count=1 ./... -timeout 900s
printf '\nPASS: implementation 26 cumulative 841 automated checks\n'
