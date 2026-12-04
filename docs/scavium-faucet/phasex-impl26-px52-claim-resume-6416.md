# PX5.2 - Resume last accepted Web claim (Corte6416)

The embedded public UI has a **Resume Last Claim** action. After the server
returns a successful claim response, the browser stores **only** the opaque
claim ID and a timestamp in **per-tab sessionStorage** for up to 24 hours.
After reload the action is visible if the handle is valid; the user must
explicitly click to GET `/api/v1/claim/{id}` and resume status polling.
It does NOT submit a second claim, auto-fetch status, or persist addresses,
wallet signatures, wallet challenges, captcha secrets/tokens or keys.

A terminal claim clears the stored handle; a 404 also clears it. Records with
invalid IDs or expired timestamps are ignored. Browsers blocking sessionStorage
keep the normal in-memory polling flow while open. The 24-hour limit is a
browser UI retention bound, not a server authorization or evidence TTL.

Validation: Node RED for absent UI -> GREEN with reload, resume without POST,
terminal cleanup, malformed ID, expiry; historical wallet and claim retry
scripts PASS. Real browser/wallet testing remains deferred.
