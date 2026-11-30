#!/bin/sh
# Implementacion 26, iter4916: bounded, opt-in, cross-layer authority/recovery
# verification. This deliberately does NOT execute general SQLite or race suites.
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"
: "${GOTOOLCHAIN:=local}"
: "${GOSUMDB:=off}"
export GOTOOLCHAIN GOSUMDB
COUNT=${1:-1}
case "$COUNT" in 1|2|3|4|5) ;; *) echo 'usage: verify-impl26-authority-recovery-focal.sh [1..5]' >&2; exit 2 ;; esac
# Iter4966: include RPC canonical persistence postflight and durable replay.
# Iter4961: include forced COMMIT+ROLLBACK failure connection eviction.
# Iter4919: multiprocess token replay regression 4343 is restored after
# fixing the pre-activation timestamp comparison.
# Iter4934: token/campaign revocation-restoration and contradictory campaign
# approval are included in the cross-layer focal authority matrix.
# Iter4930: registration revocation and conflicting approvals now guard durable
# token/campaign replays, alongside the prior authority recovery scenarios.
# Iter4925: include policy-change, schedule-change, timestamp-only replay,
# revocation, and durable receipt guards in the same focal authority matrix.
# Tests deliberately span HTTP routing/permissions, independently spawned
# processes, transaction rollback, and durable SQLite authority receipts.
go test ./cmd/scavium-faucet/internal/httpapi -run 'TestCampaign(4881|4885|4889|4892|4895|4898|4902|4903|4905)' -count="$COUNT"
go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAuthority(4963|4964|4965|4958|4936|4939|4932|4933|4909|4910|4912|4923|4924|4927|4929|4332|4333|4334|4335|4338|4340|4343|4344|4346|4347|4352|4355|4356|4358|4360|4361)' -count="$COUNT"
go test ./cmd/scavium-faucet/internal/admin -run 'Test.*(4863|4868|4870|4871|4872)' -count="$COUNT"
go vet ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/admin
