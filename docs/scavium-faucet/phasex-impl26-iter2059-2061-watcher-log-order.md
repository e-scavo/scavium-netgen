# PhaseX impl26 — Iter2059–2061: receipt log ordering and transversal verification

## Iter2059 — production validation and first RPC read

The watcher now rejects duplicated or descending **populated** EVM log indices within a single receipt before confirmation-depth shortcuts. Zero indices remain accepted for historical RPC fixtures that omit placement metadata; the validation is intentionally conservative rather than assuming zero means a populated global index. Both successful and reverted receipt paths are covered by negative and positive tests. This does not certify EVM chain finality by itself.

## Iter2060 — independent second RPC observation

The same validation runs on the second receipt returned by the provider. Tests cover a valid initial receipt followed by duplicate or descending indices, for both success and revert. Full `internal/chain` suite with `-race`: PASS.

## Iter2061 — non-SQLite transversal suite

Ran `go test -count=1 -timeout=180s` over all `go list ./...` packages except `cmd/scavium-faucet/internal/store/sqlite`: PASS. SQLite historical 1210/1210 batch PASS belongs to iter2049 and was **not rerun** after this change. Full monolithic Go/race and real chain/wallet E2E remain outstanding.

## Release decision

Do not apply yet. This is a cumulative WIP patch from baseline 1955, with no change to formal 0/46 E2E acceptance. Functional completion estimate remains historical 82%, pending 18%.
