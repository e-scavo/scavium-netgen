# PhaseX / Implementation 26 / Iteration 906 — incremental acceptance extension

## Scope and provenance

Base: full user-provided iteration 904 ZIP, plus the iteration 905 differential. This is a differential against **904+905**, not a replay of the complete repository. The iteration 905 archive had repo-relative paths while the full 904 ZIP had an enclosing `scavium-netgen/` directory; this cut applies the former at the correct repository root.

## Added and strengthened tests

- `TestRecovery905RestartedUnknownReorgAndCanonicalResolution`: adds explicit post-preflight fence acquisition/release checks for each uncertain, orphaned and canonical scenario. This prevents a green recovery test from masking a leaked reconciliation lease.
- `TestRecovery906InsufficientDepthSurvivesPhysicalRestart`: checks the same signed attempt at one, two and three confirmations, with a physical SQLite reopen between stages. One and two confirmations must fail closed and preserve the sending reservation; three confirmations must yield exactly one durable proof. No stage may broadcast.
- `verify-impl26-iter906.sh` runs both targeted suites normally and with three race repetitions, then invokes the entire 905 -> 904 -> historical verifier chain.

## Evidence / limitations

- `gofmt`, Bash syntax and archive CRC checked in the packaging environment.
- Go tests **not run here**: local Go is 1.23.2, module requires 1.24.0. The user's previous 904 race and chained verifiers were reported PASS; the new 905/906 Go tests remain unverified until run on a Go 1.24+ host.
- The RPC in these tests is a controlled fake, not an actual EVM node. This does **not** constitute chain E2E acceptance.

## Remaining P0 acceptance

Real isolated devnet: crash after durable signed journal but before RPC submission; uncertain broadcast outcome; canonical receipt reorg; actual node finality behavior; competing independent OS processes and fence expiry; fault-injected rollback; explicit absence of duplicate payout. No production deployment or real funds.

## Apply recommendation

Apply this differential only on a development checkout already updated with 905. Run `bash scripts/verify-impl26-iter906.sh` and retain the full output. Do not mark production accepted based solely on these tests.
