#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter904 full project race acceptance (not yet run in packaging environment) ==='
go test -race -count=1 ./... -timeout 900s
echo '=== Iter904 cumulative chain through iter903 and earlier ==='
bash scripts/verify-impl26-iter903.sh
echo '=== Iter904 full chained verification completed ==='
