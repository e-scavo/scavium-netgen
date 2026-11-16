# Implementation 26 — iterations 469–471: background failure supervision

- 469: app no longer discards terminal worker/watcher failures. A failed or unexpectedly returned background component reports its first error on a buffered channel and cancels the application context. Shutdown cancellation is not treated as failure.
- 470: the HTTP entrypoint observes background errors, gracefully shuts down its HTTP listener, closes application resources, and exits with failure. This prevents a failed payout worker from leaving an apparently running server.
- 471: regression tests cover error propagation, unexpected nil exit, cancellation of sibling components, and clean shutdown.

## Verification

`gofmt` applied. Go tests are **not executed successfully** in this environment: installed Go 1.23.2 is older than go.mod's required Go 1.24.0. No runtime certification is claimed. This does not enable the opt-in canonical recovery preflight, nor alter nonce or ambiguous broadcast handling.

## Remaining P0

Enable and validate fenced preflight at the live payout startup/worker boundary, verify restart and real RPC behavior, run full/race test suites and EVM integration before production deployment.
