# Impl26 iter1470 - Go subtest witness attestation

## Finding

The iter1469 witness validator rejected legitimate `go test -json` subtests (`TestParent/child`) as unselected tests. The iter1396 full acceptance stopped at the witness attestation stage, before its full and race suites.

## Correction

Allow descendants of explicitly selected root tests only. Every reported root and descendant must have exactly one RUN/PASS lifecycle. Nested descendants require an observed parent. Reject foreign roots, orphan descendants, missing lifecycle events, duplicates, skips and failures. The original package identity and package PASS checks remain mandatory.

## Local verification

- `python3 scripts/verify-impl26-iter1462-contract-evidence-test.py`: PASS, including one positive and five adversarial subtest scenarios.
- `bash scripts/verify-impl26-iter1468-offline-evidence.sh`: PASS.

## Remaining verification on developer host

Run `bash scripts/verify-impl26-iter1396-full-acceptance.sh` after applying this patch. It will run the full Go suite, race suite and process-boundary checks. No claim of full acceptance is made by this patch alone.
