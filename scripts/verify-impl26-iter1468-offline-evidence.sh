#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
python3 scripts/verify-impl26-iter1462-contract-evidence-test.py
python3 scripts/verify-impl26-iter1465-crosspackage-evidence-test.py
python3 scripts/verify-impl26-iter1466-evidence-hardening-test.py
