#!/usr/bin/env bash
# Iter2089: full SQLite regression in small independent batches.
# A single large batch can exceed external execution limits even when
# individual tests pass; preserve fail-fast behavior and exit status.
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/impl26-offline-env.sh
BATCH_SIZE="${BATCH_SIZE:-50}" TEST_TIMEOUT="${TEST_TIMEOUT:-180s}" \
  bash scripts/verify-impl26-sqlite-batches-iter2015.sh
