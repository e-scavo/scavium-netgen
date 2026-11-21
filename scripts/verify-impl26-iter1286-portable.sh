#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
: "${GOCACHE:=${HOME}/.cache/go-build}"
export GOMODCACHE GOCACHE
export GOPROXY="${GOPROXY:-off}" GOSUMDB="${GOSUMDB:-off}" GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
mkdir -p "$GOMODCACHE" "$GOCACHE"
case "$(go env GOVERSION)" in go1.23.*) ;; *) echo 'ERROR: requires Go 1.23.x' >&2; exit 2;; esac
printf 'Go=%s\nGOMODCACHE=%s\n' "$(go version)" "$GOMODCACHE"
# Standalone checks, deliberately not invoking historical attestors without their evidence.
for script in scripts/verify-impl26-iter1204.sh scripts/verify-impl26-iter1209.sh; do
  echo "=== $script ==="
  bash "$script"
done
printf '%s\n' 'PASS: portable focused critical-write checks'
