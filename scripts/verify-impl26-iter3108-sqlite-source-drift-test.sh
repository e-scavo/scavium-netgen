#!/usr/bin/env bash
# Impl26/3108: adversarial, isolated regression of the SQLite batch evidence
# contract. No real SQLite data or production files are modified.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/repo/scripts" "$tmp/repo/cmd/scavium-faucet/internal/store/sqlite" "$tmp/bin"
cp "$root/scripts/verify-impl26-sqlite-batches-iter2015.sh" "$tmp/repo/scripts/"
printf 'module fixture\n' > "$tmp/repo/go.mod"
printf 'fixture\n' > "$tmp/repo/go.sum"
printf 'package sqlite\n' > "$tmp/repo/cmd/scavium-faucet/internal/store/sqlite/fixture.go"
cat > "$tmp/bin/go" <<'GO'
#!/usr/bin/env bash
set -euo pipefail
if [[ "${1:-}" == version ]]; then echo 'go version go1.23.2 linux/amd64'; exit 0; fi
if [[ "$*" == *" -list "* ]]; then printf 'TestSourceDrift\nok fixture\n'; exit 0; fi
if [[ "${1:-}" == test ]]; then
  if [[ "${DRIFT:-0}" == 1 ]]; then
    printf '// concurrent source change\n' >> cmd/scavium-faucet/internal/store/sqlite/fixture.go
  fi
  echo 'ok fixture'
  exit 0
fi
echo "unexpected fake Go args: $*" >&2
exit 2
GO
chmod +x "$tmp/bin/go"
runner="$tmp/repo/scripts/verify-impl26-sqlite-batches-iter2015.sh"
export PATH="$tmp/bin:$PATH" BATCH_SIZE=1 START_INDEX=1 END_INDEX=1 TEST_TIMEOUT=30s BATCH_LOG_DIR="$tmp/evidence" BATCH_RESUME=1
if DRIFT=1 bash "$runner" > "$tmp/drift.out" 2>&1; then
  echo 'FAIL: concurrent source edit was accepted' >&2; exit 1
fi
grep -q 'source changed during execution' "$tmp/drift.out"
[[ ! -e "$tmp/evidence/1-1.pass" ]]
DRIFT=0 bash "$runner" > "$tmp/pass.out" 2>&1
grep -q 'PASS batch 1-1' "$tmp/pass.out"
[[ -f "$tmp/evidence/1-1.pass" ]]
DRIFT=0 bash "$runner" > "$tmp/resume.out" 2>&1
grep -q 'SKIP verified batch 1-1' "$tmp/resume.out"
echo 'PASS iter3108: drift revoked, clean rerun passed, verified resume skipped'
