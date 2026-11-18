# SCAVIUM Faucet — PhaseX implementation 26 — iteration 936

## Scope

Cumulative delivery relative to **last confirmed applied full ZIP: iteration 930**. Includes all changed files from iterations 931–936. Implementation number remains 26. No go.mod or dependency changes.

## Production defect fixed

Manual review authorization previously compared `requests.status` by its Go-decoded value only. SQLite can store the byte sequence `sending` as BLOB while a Go string scan still reads `sending`. Such physically corrupt state must not authorize a durable manual review. `MarkSendingForManualReview` now requires `typeof(r.status)='text'` in the same fenced write transaction as the review insertion.

Manual review inventory previously allowed a missing request to be presented as a historical record with `EvidenceCurrent=false`, and did not check the physical storage class of the payout status. `ListManualReviews` now rejects a missing request and non-TEXT status in the same read snapshot. This is an operator-evidence integrity change, **not** a payout state transition.

## Adversarial regression

- BLOB status with the bytes `sending`: review authorization fails and inserts no review.
- BLOB status after an existing review: inventory fails closed.
- Orphaned request after an out-of-band foreign-key-disabled delete: inventory fails closed.
- Existing ordinary review inventory and authorization regression cases remain in the focused suite.

## Environment and verification

Go 1.23.2; local offline module proxy restored from `scavium-go123-dependencies-impl26-v2.zip`, followed by `GOPROXY=off`, `GOTOOLCHAIN=local`. `go mod verify` PASS. Focused regressions with five repetitions PASS. Full vet/race attempted but exceeded the available execution window; neither may be reported as PASS. The supplied script performs full local acceptance including multiprocess recovery and the complete suite.

## Outstanding acceptance

Cross-process fencing, crash points between signing and RPC submission, ambiguous RPC responses, chain reorg/finality, X.1–X.7 end-to-end acceptance, full suite and race. No closure claim for X.5 or PhaseX. Do not incorporate the dependency archive into this incremental.
