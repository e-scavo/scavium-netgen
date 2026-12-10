#!/usr/bin/env bash
# Impl26 6565: published canonical hashes, deposit diagnostics and exact history.
# Adjust operator timeouts through the environment; never edit a sealed runner.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-180s}"
if [[ "$PASSES" != 1 && "$PASSES" != 2 ]]; then
  echo "FOCUSED_PASSES must be 1 or 2" >&2
  exit 2
fi
if [[ ! "$GO_TEST_TIMEOUT" =~ ^[1-9][0-9]*(s|m|h)$ ]]; then
  echo "GO_TEST_TIMEOUT must be a positive duration (e.g. 180s, 4m)" >&2
  exit 2
fi
export GOPROXY=off
export GOSUMDB=off

# Resolve checked-in, reviewed regression names without selecting a whole
# package suite. New cut-specific tests are selected alongside them below.
canonical_pattern() {
  python3 - "$1" <<'PYCODE'
import json
from pathlib import Path
import re
import sys
spec = json.loads(Path('scripts/impl26/focused_canonical_6565.json').read_text())
names = spec[sys.argv[1]]['tests']
if not names or len(names) != len(set(names)) or not all(re.fullmatch(r'Test[A-Za-z0-9_]+', n) for n in names):
    raise SystemExit('invalid or empty focal regression set')
print('^(' + '|'.join(re.escape(n) for n in names) + ')$')
PYCODE
}

run_focus() {
  local package="$1" pattern="$2" selected
  # go test reports success for an empty -run selection. Explicitly reject it
  # so renaming tests or changing selectors cannot create a false green run.
  selected="$(go test -list "$pattern" "$package")"
  if [[ ! "$selected" =~ (^|$'\n')Test[A-Za-z0-9_] ]]; then
    printf 'FAIL: no matching tests for %s / %s\n' "$package" "$pattern" >&2
    return 1
  fi
  python3 - "$package" "$selected" <<'PYCODE'
import json
from pathlib import Path
import sys
spec = json.loads(Path('scripts/impl26/focused_canonical_6565.json').read_text())
required = set(spec.get(sys.argv[1], {}).get('tests', []))
available = set(sys.argv[2].splitlines())
missing = sorted(required - available)
if missing:
    raise SystemExit('FAIL: declared focal tests missing from selection: ' + ', '.join(missing))
PYCODE
  go test -count=1 -timeout="$GO_TEST_TIMEOUT" -run "$pattern" "$package"
}

# Integrity is checked before any new test or guard is executed. The manifest
# fixes a closed set of current files; this never rewrites formats or hashes.
python3 scripts/impl26/verify_impl26_delivery_6565.py --check-cut-6565
mapfile -t GO_FILES < <(python3 - <<'PY'
from scripts.impl26 import verify_impl26_delivery_6565 as delivery
for name in sorted(delivery.REQUIRED):
    if name.endswith('.go'):
        print(name)
PY
)
if [[ ${#GO_FILES[@]} == 0 ]]; then
  echo "FAIL: no sealed Go source set" >&2
  exit 1
fi
# A missing/failing formatter must stop the runner, even inside a conditional.
UNFORMATTED="$(gofmt -l "${GO_FILES[@]}")"
if [[ -n "$UNFORMATTED" ]]; then
  echo "FAIL: Go formatting changed after SHA seal" >&2
  printf '%s\n' "$UNFORMATTED" >&2
  exit 1
fi

CANONICAL_RPC_PATTERN="$(canonical_pattern ./cmd/scavium-faucet/internal/canonicalrpc)"
CHAIN_PATTERN="$(canonical_pattern ./cmd/scavium-faucet/internal/chain)"
APP_PATTERN="$(canonical_pattern ./cmd/scavium-faucet/internal/app)"
SQLITE_PATTERN="$(canonical_pattern ./cmd/scavium-faucet/internal/store/sqlite)"

for ((pass=1; pass<=PASSES; pass++)); do
  echo "==> pass $pass: canonicality architecture guard (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./scripts/impl26/canonicalguard 'TestCanonicalGuard6565'
  go run ./scripts/impl26/canonicalguard --root . --timeout "$GO_TEST_TIMEOUT"
  run_focus ./scripts/impl26/qbftproof \
    'VerifiedQuorumWithNonZeroRoundAndDualRPC|WrongRPCHashFails|HeaderTamperedFails|TooFewSignaturesFails'

  echo "==> pass $pass: deposit canonicality ERC20/SCV and RPC failures"
  run_focus ./cmd/scavium-faucet/internal/canonicalrpc \
    "$CANONICAL_RPC_PATTERN|6565"
  run_focus ./cmd/scavium-faucet/internal/funding 'TestIter6565|TestIter6562'
  run_focus ./cmd/scavium-faucet/internal/chain \
    "$CHAIN_PATTERN|^TestIter6562|6565"
  run_focus ./cmd/scavium-faucet/internal/app \
    "$APP_PATTERN|6565"

  echo "==> pass $pass: signed HTTP diagnostics, permissions and Wallet 6564 contract"
  run_focus ./cmd/scavium-faucet/internal/httpapi \
    'TestIter6565|TestIter6564|TestIter6563FundingProof|TestIter6563ForeignOwnerCannotReadFundingNoMutation|TestIter6562OwnerSignedFundingHTTPAndNoDisclosure'
  run_focus ./cmd/scavium-faucet/internal/store/sqlite \
    "$SQLITE_PATTERN|^TestIter6562|6565"

  echo "==> pass $pass: maintenance canonicality regression"
  run_focus ./cmd/scavium-faucet/maintenance/recovery-inspect \
    'PublishedCanonical6565|Detached6455|Detached6458|DetachedJournal|RecoveryOnChain641[789]'
  run_focus ./cmd/scavium-faucet/recover \
    'RecoveryPublishedGenesis6565|Recovery5270|Recovery5274|Recovery5282'

  echo "==> pass $pass: strict SHA/history, tamper and actual cross-filesystem copies"
  python3 -m unittest -q \
    scripts.impl26.test_verify_impl26_delivery_6564 \
    scripts.impl26.test_verify_impl26_delivery_6564_1 \
    scripts.impl26.test_verify_impl26_delivery_6565
  python3 scripts/impl26/verify_impl26_delivery_6565.py --check-cut-6565
  python3 scripts/impl26/verify_impl26_delivery_6564_1.py --check-cut-6564-1
done
echo "==> final: compile Faucet executable without deploying"
BUILD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/scavium-6565-build.XXXXXX")"
trap 'rm -rf "$BUILD_DIR"' EXIT
go build -buildvcs=false -trimpath -o "$BUILD_DIR/scavium-faucet" ./cmd/scavium-faucet
bash -n scripts/check-impl26-functional-6565.sh
echo "PASS: Impl26 cut 6565 x$PASSES; published canonicality, strict history; offline, no transfers"
