# SCAVIUM Faucet PhaseX — implementation 26, cumulative 1635–1639

Base: user-supplied full 1619 repository ZIP with prompts, overlaid with cumulative differential 1620–1634. **Do not apply yet**. Next iteration 1640.

## Actual iterations

- **1635 — cross-backend regression:** `TestParity1635AddressCooldownAcrossBackends` creates claims in both SQLite and in-memory backends and compares cooldown eligibility, reason, remaining seconds and next eligible time after a controlled clock advance. PASS. This is a narrow runtime parity check, not full database parity.
- **1636 — PX6.3 individual witness:** linked that independently executed regression to the PhaseX contract-evidence verifier. Full verifier PASS: 39/46 individually mapped offline witnesses, 0 fully certified.
- **1637 — trusted RPC deadline regression:** `TestAuthority1637DeadlineDuringTrustedChainIDFailsClosed` blocks a cooperative trusted ChainID RPC until its caller's deadline and asserts deadline error and no authority evidence. PASS. This does not prove timeout enforcement against non-cooperative transports or live nodes.
- **1638 — PX7.17 individual witness:** linked the deadline regression to the contract-evidence verifier. Full verifier PASS: **40/46** individual offline witnesses, **0/46** fully certified. The witness covers only one cooperative RPC deadline path.
- **1639 — focused integration regression and packaging:** full normal test runs for faucet, chain, config and httpapi PASS; cumulative differential inventory and ZIP CRC checked. Combined race invocation INTERRUPTED by external timeout, not PASS. Global suites, full 1576 acceptance and live EVM/Wallet NOT EXECUTED.

## Remaining six without individual offline witnesses

PX1.1, PX1.2, PX1.3, PX2.3, PX6.1 and PX7.7. Missing witness is not proof of missing implementation. In particular, documentation-only PX1.* must not be misrepresented as production tests. PX7.7 needs explicit fail-closed unsupported EIP-1271/deployer evidence.

## Risks and follow-up

Continue inspecting SQLite/in-memory transaction parity, cross-process fencing, restart and cancellation, finality/reorg and authority RPC transport behavior. Changes to production only for reproducible defects. Run interrupted race and full acceptance before recommending application. No changes to production runtime in 1635–1639. No Git/deploy/funds; preserve Go 1.23.2. Historical estimate 82% implemented / 18% pending is not certified and is unchanged.
