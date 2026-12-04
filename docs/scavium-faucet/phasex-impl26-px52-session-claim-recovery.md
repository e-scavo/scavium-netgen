# PX5.2 - Web claim retry across reload - Corte6406

The embedded Web UI persists **only** the pending `Idempotency-Key`, request identity (lowercase address, token ID, wallet-proof mode) and a timestamp in browser `sessionStorage` **after the claim POST is about to start**. The record expires after 30 minutes. Successful 2xx or definitive 4xx responses clear it. A 5xx or transport failure is ambiguous, so an explicit user retry in the **same tab** and with the same identity reuses the key even after reloading the page. A different address/token/proof mode creates a fresh key; the browser never auto-resubmits.

Captcha tokens, wallet signatures, private keys, signed challenges and cookies are **not** persisted by this mechanism. A fresh captcha/proof may be needed on retry if the first request never committed; backend idempotency resolves committed claims first. If sessionStorage is blocked, the original in-memory retry behavior remains available but does not survive reload.

Tests: Node simulated browser reload after lost response, definitive result, changed address, expired record; historical Web retry and wallet flows remain PASS. Real browser/wallet and end-to-end production captcha/proof-IP checks are deferred; Flutter Web/Android is not present in this repository.
