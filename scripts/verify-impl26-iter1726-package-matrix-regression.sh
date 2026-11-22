#!/usr/bin/env bash
# Iter1726: isolated fake-Go tests for the resumable acceptance protocol.
set -euo pipefail
repo="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/bin" "$tmp/repo/scripts"
cp "$repo/scripts/verify-impl26-iter1722-package-matrix.sh" "$tmp/repo/scripts/"
printf 'package example\n' > "$tmp/repo/example.go"
cat > "$tmp/bin/go" <<'FAKE'
#!/usr/bin/env bash
case "$1" in
  list) printf 'example/pkg\n';;
  version) echo 'go version go1.23.2 linux/amd64';;
  env) printf 'test-env\n';;
  test)
    if [[ -n "${FAKE_GO_MUTATE:-}" ]]; then
      printf '\n// mutation\n' >> example.go
    fi
    echo 'ok example/pkg';;
  *) exit 2;;
esac
FAKE
chmod +x "$tmp/bin/go"
export PATH="$tmp/bin:$PATH" GOMODCACHE="$tmp/cache" GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
export SCAVIUM_VERIFY_LOG_DIR="$tmp/logs"
cd "$tmp/repo"
bash scripts/verify-impl26-iter1722-package-matrix.sh normal > "$tmp/first"
grep -q 'PASS: all 1 packages' "$tmp/first"
bash scripts/verify-impl26-iter1722-package-matrix.sh normal > "$tmp/second"
grep -q 'SKIP verified example/pkg' "$tmp/second"
# Iter1742: acceptance must not reuse PASS after changing Python contract
# checks or YAML API schemas; neither was fingerprinted in iter1722.
printf 'print("v1")\n' > scripts/contract.py
bash scripts/verify-impl26-iter1722-package-matrix.sh normal > "$tmp/python"
if grep -q 'SKIP verified' "$tmp/python"; then
  echo 'FAIL: Python source addition reused stale PASS' >&2; exit 1
fi
printf 'openapi: 3.0.0\n' > schema.yaml
bash scripts/verify-impl26-iter1722-package-matrix.sh normal > "$tmp/yaml"
if grep -q 'SKIP verified' "$tmp/yaml"; then
  echo 'FAIL: YAML schema addition reused stale PASS' >&2; exit 1
fi
if FAKE_GO_MUTATE=1 bash scripts/verify-impl26-iter1722-package-matrix.sh race > "$tmp/third" 2>&1; then
  echo 'FAIL: accepted source mutation during test' >&2; exit 1
fi
grep -q 'changed while testing' "$tmp/third"
[[ ! -f "$tmp/logs/race/acceptance.pass" ]]
# Same output path cannot be used by two independent verifiers.
exec 9>"$tmp/logs/acceptance.lock"
flock -n 9
if bash scripts/verify-impl26-iter1722-package-matrix.sh normal > "$tmp/fourth" 2>&1; then
  echo 'FAIL: accepted concurrent verifier' >&2; exit 1
fi
grep -q 'already running' "$tmp/fourth"
echo 'PASS: resume, mutation rejection, concurrent verifier rejection'
