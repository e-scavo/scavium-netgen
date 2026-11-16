# SCAVIUM Faucet - PhaseX implementation 26 - incremental 748-750

## Scope and iterative work

- **748**: After `ethereum.NotFound`, revalidate Chain ID before publishing an unresolved result. A missing receipt is not proof of non-broadcast, nor does it authorize retries.
- **749**: Bind receipt `Type` to the signed transaction `Type` on both first and second receipt observations, before accepting any evidence. Reject RPC receipts with mismatched EVM transaction types.
- **750**: Add regression tests for stable and changing RPC network identity during NotFound, and matching/mismatching receipt types; update audit and cumulative partial ZIP.

## Operational safety

No automatic resend, nonce reuse, or journal mutation is introduced. This change is fail-closed. Production rollout still requires the operator's Go >=1.24 test suite and EVM acceptance checks after the agreed application point.

## Validation boundary

Static formatting and ZIP integrity can be checked in the artifact environment. Go tests, race, build and end-to-end execution are **not claimed to pass** here: the available Go binary is 1.23.2 while go.mod requires >=1.24.
