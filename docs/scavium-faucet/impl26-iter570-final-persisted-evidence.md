# Implementation 26, cumulative iteration 570 — final persisted evidence

- **568:** Compare gas used across both receipt observations; divergent execution evidence fails closed.
- **569:** Validate configured chain ID again after the second receipt, preventing acceptance if RPC changes networks mid-inspection.
- **570:** Recheck the canonical block header after the second receipt, preventing acceptance of a receipt from a chain that reorgs between the earlier header check and receipt re-read. Add regression tests for stable evidence, changed gas, network change, and reorg.

The inspection is read-only. No automatic rebroadcast, requeue, or nonce reuse is permitted. These repeated RPC observations are not atomic and do not replace durable recovery or a distributed single-sender lease. Full tests require Go >= 1.24; the current runtime provides Go 1.23.2.
