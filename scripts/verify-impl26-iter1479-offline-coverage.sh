#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
python3 scripts/verify-impl26-iter1474-witness-coverage-test.py
python3 scripts/verify-impl26-iter1479-witness-extension-test.py
bash scripts/verify-impl26-iter1468-offline-evidence.sh
