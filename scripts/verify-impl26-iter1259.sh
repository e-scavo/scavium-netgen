#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE="${GOMODCACHE:-${HOME}/.cache/scavium-go-mod}"
python3 scripts/attest-impl26-iter1252-race-shards.py /mnt/data/scavium-impl26-1252/shards /mnt/data/scavium-impl26-1252 2 3 4 5 6 7
python3 scripts/test-impl26-iter1255-race-resume.py
python3 scripts/test-impl26-iter1258-race-package.py
go test -run '^$' ./...
