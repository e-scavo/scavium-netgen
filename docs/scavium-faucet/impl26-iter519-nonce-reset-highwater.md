# PhaseX implementation 26 — incremental 519: nonce high-water across Reset

## Findings and cumulative iterations

- **517:** A strict live `NonceManager.Reset` previously cleared `seeded`, allowing the next pending RPC read to replace the local `next` with a lower value. If the endpoint was lagging a previously submitted transaction, a nonce could be reused. Keep an explicit high-water mark for prior reservations across strict resets.
- **518:** Enabling strict pending mode after prior allocations must also preserve the local high-water mark. The pending RPC can advance it, never reduce it.
- **519:** Add regression tests for lagging RPC after Reset, mode transition, RPC failure after Reset, and external nonce advancement. Existing non-live compatibility mode can still re-seed after Reset.

## Safety and limitations

This protects only the lifetime of one `NonceManager` instance. A process restart loses its in-memory high-water mark. Durable signed transaction evidence, startup reconciliation and single authorized broadcaster remain mandatory. Pending nonce RPC does not provide a distributed lock against other writers. Avoid automatic rebroadcast, nonce release, or requeue on ambiguous submission.

## Validation

`gofmt` and ZIP CRC verification performed. Go test/build/race require Go >= 1.24 and are not certified by this increment.

## Integration

Cumulative ZIP relative to full repository iteration 421. Implementation number remains 26. Do not deploy before executing Go tests and end-to-end recovery validation.
