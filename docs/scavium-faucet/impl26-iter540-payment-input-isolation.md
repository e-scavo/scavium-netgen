# PhaseX implementation 26, incremental 540: payment input isolation

## Iteration 538

The live sender snapshots its configured minimum gas price before invoking any RPC callback. The existing value snapshot of the claim amount and gas price remains in place. A malicious or accidental RPC callback mutating a shared `*big.Int` must not change the gas floor applied to an already-started payment.

## Iteration 539

Dry-run returns an independently allocated amount, rather than a pointer alias to the input claim. Callers cannot mutate the returned transaction amount by changing the original claim.

## Iteration 540

Dry-run rejects nil or cancelled contexts, nil receivers and invalid amounts. Regression tests cover all three iterations. This change does not establish on-chain acceptance or restart recovery.

## Verification and deployment

Formatting and cumulative archive consistency can be checked locally. This environment has Go 1.23.2 while the repository requires Go >= 1.24, so Go tests/build/race remain **unexecuted** here. Do not deploy to production before Go 1.24+ tests, race checks and EVM integration acceptance.
