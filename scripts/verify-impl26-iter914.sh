#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter914 malformed fence identities, cancellation, ABA and RPC evidence matrix ==='
go test -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestFence914|TestRecovery914)' -timeout 900s
echo '=== Iter914 process-crash acceptance after lease stabilization ==='
go test -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery913CrashedOwnerRequiresExpiryBeforeCanonicalResolution$' -timeout 900s
echo '=== Iter914 race verification ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestFence914|TestRecovery914)' -timeout 900s
echo '=== Iter914 inherited acceptance ==='
bash scripts/verify-impl26-iter913.sh
echo '=== Iter914 complete ==='
