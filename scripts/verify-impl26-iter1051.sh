#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Preserve the operator's Go module cache; never force assistant-specific paths.
for script in scripts/verify-impl26-iter1043.sh scripts/verify-impl26-iter1044.sh; do
  bash -n "$script"
  if grep -Fq '/mnt/data' "$script"; then
    echo "nonportable assistant sandbox path: $script" >&2
    exit 1
  fi
done
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
bash scripts/verify-impl26-iter1043.sh
bash scripts/verify-impl26-iter1044.sh
