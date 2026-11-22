# Iter1900–1902 — Persistent read cancellation hardening


## Iter1900–1902 — Persistent read cancellation hardening

- Iter1900: nil claim-store AddressHistory fast path checks context before returning an empty successful response.
- Iter1901: persistent AddressHistory checks context for every claim converted in a potentially large history page, in addition to the final check.
- Iter1902: persistent GetClaim checks context after response materialization before returning success.
- Regression tests: TestParity1900PersistentNilHistoryCanceled and TestParity1902PersistentGetClaimCanceled.
- PASS complete internal/faucet package, including -race. No full ./... run; no contractual X.1–X.7 certification. Historical estimate 82%; NO APLICAR.
