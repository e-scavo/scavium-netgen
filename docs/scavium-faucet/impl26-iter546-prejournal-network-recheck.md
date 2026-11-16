# PhaseX implementation 26 — cumulative incremental 546

## Internal passes 544–546

- **544:** revalidate the configured EVM chain ID after signing and before durable signed-attempt preparation. The original preflight before gas/balance/nonce reservation remains in place.
- **545:** add a regression fixture that changes the RPC network during the signer callback; assert no journal write and no network broadcast, and verify that the pre-broadcast nonce reservation is safely reusable after the network is restored.
- **546:** add the stable-network regression and consolidate the cumulative audit.

## Safety rationale

A provider behind an RPC proxy can change its backend after initial preflight. A signature bound to the configured chain must not be persisted as a live payout while the endpoint already reports another chain. This additional check is performed *before* journal preparation. On a definite validation error, no signed evidence has been prepared and no submission has been attempted, so releasing the latest local reservation is safe. This check cannot guarantee the endpoint will not change again after validation; canonical receipt reconciliation and startup preflight remain required.

## Verification limitations

Go formatting and cumulative ZIP CRC/previous-patch preservation can be verified locally. The available Go 1.23.2 toolchain cannot run the project, whose go.mod requires Go >=1.24.0. The new tests are not certified until run on the required toolchain, including race tests and EVM integration.

## Operational instruction

Do not apply to a production sender before the Go 1.24+ test/build/race suite and live EVM acceptance checks pass. No change to implementation number 26, no git operations, and no automatic rebroadcast of uncertain transactions.
