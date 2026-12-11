#!/usr/bin/env bash
# Impl26 6567: configurable signed admission; keep CAPTCHA by default.
# Local focal validation only. No remote RPC, transfers, live claims or deployment.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-180s}"
if [[ "$PASSES" != 1 && "$PASSES" != 2 ]]; then
  echo "FOCUSED_PASSES must be 1 or 2" >&2; exit 2
fi
if [[ ! "$GO_TEST_TIMEOUT" =~ ^[1-9][0-9]*(s|m|h)$ ]]; then
  echo "GO_TEST_TIMEOUT must be a positive duration such as 180s" >&2; exit 2
fi
export GOPROXY=off GOSUMDB=off
python3 scripts/impl26/verify_impl26_delivery_6567.py --check-cut-6567
mapfile -t GO_FILES < <(python3 - <<'PYFILES'
from scripts.impl26 import verify_impl26_delivery_6567 as v
for name in sorted(v.REQUIRED):
    if name.endswith('.go'):
        print(name)
PYFILES
)
if [[ ${#GO_FILES[@]} == 0 ]]; then echo "missing sealed Go source set" >&2; exit 1; fi
UNFORMATTED="$(gofmt -l "${GO_FILES[@]}")"
if [[ -n "$UNFORMATTED" ]]; then
  printf 'FAIL: Go source changed after SHA sealing:\n%s\n' "$UNFORMATTED" >&2; exit 1
fi
run_focus() {
  local package="$1" pattern="$2" found
  found="$(go test -list "$pattern" "$package")"
  if [[ ! "$found" =~ (^|$'\n')Test[A-Za-z0-9_] ]]; then
    echo "FAIL: empty focal selection for $package" >&2; return 1
  fi
  go test -count=1 -timeout="$GO_TEST_TIMEOUT" -run "$pattern" "$package"
}
for ((pass=1; pass<=PASSES; pass++)); do
  echo "==> pass $pass: config/default policy (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./cmd/scavium-faucet/internal/config '^TestIter6567|^TestFromEnvUsesDevelopmentDefaults$|^TestFromEnvOverridesValues$|^TestValidateRejectsCaptchaProviderWithoutSiteKeyOrSecret$'
  echo "==> pass $pass: service capability and prior CAPTCHA (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./cmd/scavium-faucet/internal/faucet '^TestIter6567|^TestPersistentReadService(DisabledCaptchaAllowsClaim|FailedCaptchaRejectsClaim|RecordsFailedCaptchaSignal|RejectsInvalidTokenBeforeCaptcha)$'
  echo "==> pass $pass: signed admission, non-owner ERC20, quotas and atomic recovery (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./cmd/scavium-faucet/internal/httpapi '^TestIter6567Admission'
  echo "==> pass $pass: challenge abuse limits and alias compatibility (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./cmd/scavium-faucet/internal/httpapi '^TestIter6567ChallengeLimit|^TestWalletChallengeEndpoint$|^TestWalletOriginPolicy$|^TestWalletChallenge5492|^TestWalletChallenge5493|^TestWalletInfra6560ChallengeCreationDiagnostics$|^TestWallet5535ZeroAddressCannotCreateSQLiteChallenge$'
  echo "==> pass $pass: legacy CAPTCHA, Web, proxy and idempotent retry (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./cmd/scavium-faucet/internal/httpapi '^TestClaimCaptchaTrustedProxyPipeline6431$|^TestPublicHTTPSProxyCaptchaClaimAndResume6443$|^TestClaim3720|^TestClaim3722|^TestClaim5552|^TestWebWallet6372|^TestCreateClaimPassesSecuritySignals$'
  echo "==> pass $pass: financial contracts 6564/6565/6566 (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./cmd/scavium-faucet/internal/httpapi '^TestIter6566|^TestIter6565SignedFundingCanonicalCreditAndDuplicate$|^TestIter6564OwnerPolicyProofAndRotation$|^TestIter6564PublicCampaignCompatibility$'
  echo "==> pass $pass: SQLite atomic proof and expiry (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./cmd/scavium-faucet/internal/store/sqlite '^TestClaim3669|^TestClaim3670|^TestConsumeWalletChallenge1021|^TestGetWalletChallenge1022|^TestIter6559OneChallengeOneWinnerAcrossSQLiteHandles$'
  echo "==> pass $pass: canonical financial regressions (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./cmd/scavium-faucet/internal/funding '^TestIter6565|^TestIter6562'
  echo "==> pass $pass: canonical RPC (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./cmd/scavium-faucet/internal/canonicalrpc '6565'
  echo "==> pass $pass: canonical architecture guard (timeout=$GO_TEST_TIMEOUT)"
  run_focus ./scripts/impl26/canonicalguard '^TestCanonicalGuard6565'
  go run ./scripts/impl26/canonicalguard --root . --timeout "$GO_TEST_TIMEOUT"
  echo "==> pass $pass: immutable SHA, history, tamper and real cross-filesystem copies"
  python3 -m unittest -q scripts.impl26.test_verify_impl26_delivery_6567
  python3 scripts/impl26/verify_impl26_delivery_6567.py --check-cut-6567
done
echo "==> final: compile Faucet without deployment"
BUILD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/scavium-6567-build.XXXXXX")"
trap 'rm -rf "$BUILD_DIR"' EXIT
go build -p 1 -buildvcs=false -o "$BUILD_DIR/scavium-faucet" ./cmd/scavium-faucet
bash -n scripts/check-impl26-functional-6567.sh
echo "PASS: Impl26 cut 6567 x$PASSES; signed admission, CAPTCHA default, atomic proof; no remote side effects"
