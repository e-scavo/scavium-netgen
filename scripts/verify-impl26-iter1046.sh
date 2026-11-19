#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=${GOPROXY:-off}
export GOSUMDB=${GOSUMDB:-off}
export GOTOOLCHAIN=${GOTOOLCHAIN:-local}
for pass in 1 2 3 4 5; do
  echo "=== Iter1046 recovery inventory / campaign snapshot pass $pass ==="
  go test -count=1 -timeout 120s -run 'TestInventoryAndCampaignReaders1046|TestDirectCampaignUpdate1046|TestCampaignPersistenceAndUsage|TestCampaignUpdatePersistence|TestAutoApprovedTokenCampaignCannotBeEnabledByCreateOrUpdate|TestCampaignWrites1042' ./cmd/scavium-faucet/internal/store/sqlite
done
