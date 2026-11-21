# Impl26 iter1469 — Go JSON package start compatibility

## Root cause

The iter1466–1468 witness validator rejected the standard Go `test2json` package-level `start` event, yielding `FAIL witness attestation: unexpected or failing action` in the user's iter1396 acceptance. This is a verifier regression, not evidence of a product-code failure.

## Correction

Allow a single initial package-level `start` preceding the existing package `run`/`pass` or `pass` lifecycle; reject duplicate/late `start`, test-level `start`, unexpected tests, spoofed packages and failing/skipped actions. No product code changed.

## Evidence and limitations

Offline adversarial scripts 1462, 1465, 1466 and wrapper 1468 pass. Full Go witness generation and acceptance 1396 remain to be rerun in the user's dependency-ready environment. Historical progress 82%; final certifications 0/46.
