# Implementation 26, incremental 902: legacy regression compatibility

Base: user-supplied full project with incremental 901 applied. Package only changed files against that base.

The full suite on the user's Go 1.24+ environment identified eight failing historical test groups in `stranded_reservations_iter114_test.go`. These tests predate the strict journal identity, nonce-history and timestamp guards. The test fixtures and assertions have been updated to preserve the intended distinct checks without weakening production validation:

- Iter114: unique nonce for resolved and unresolved attempts so multiple sending reservation invariant is reached.
- Iter121: expect the current fail-closed malformed resolution timestamp diagnostic.
- Iter125: distinct nonces so case-insensitive transaction hash collision is isolated from the nonce collision gate.
- Iter127: expect malformed historical identity for blank claim ID.
- Iter130: expect the earlier resolution timestamp guard for corrupt historical chronology.
- Iter185: use valid 20-byte hex sender in timestamp storage-class tests.
- Iter187: use valid sender in positive resolved text journal test.
- Iter209: expect the shared historical identity guard for BLOB-typed fields.

The chained verifier `verify-impl26-iter902.sh` runs the focused tests then delegates to `verify-impl26-iter901.sh`, preserving the complete historical verification chain.

Validation: gofmt and shell syntax performed. Go tests cannot run in this environment (Go 1.23.2, module requires Go >= 1.24; network resolution unavailable). Functional acceptance remains pending. No production files were changed.
