# Impl26 iterations 1971–1974 — unsigned recovery identity integrity

Baseline: full 1955 + cumulative differential 1956–1970.

- 1971: inspection only; existing `scanClaim` rejects malformed EVM recipient addresses; proposed duplicate guard removed.
- 1972: require SQLite TEXT for `requests.address` across every unsigned sending reservation.
- 1973: require SQLite TEXT for `requests.token_address` across every unsigned sending reservation.
- 1974: reject invalid ERC20 contract addresses before conversion to `common.Address` can erase malformed input.

Each productive iteration has a repair-and-retry regression. The inventory is inspected before applying recovery cutoff or pagination; corrupt records outside the page therefore fail closed.

## Local evidence

- PASS: `TestStuckSending1969RejectsUnknownTokenTypeOutsidePage`
- PASS: `TestStuckSending1970RejectsBlobTokenTypeOutsidePage`
- PASS: `TestStuckSending1972RejectsBlobRecipientOutsidePage`
- PASS: `TestStuckSending1973RejectsBlobTokenAddressOutsidePage`
- PASS: `TestStuckSending1974RejectsMalformedERC20ContractOutsidePage`
- PASS: complete `TestStuckSending` subset in SQLite store package.
- PASS: domain, abuse and captcha package suites.
- INCONCLUSIVE: focused `-race` attempt exceeded available execution time during build.
- PENDING: full SQLite package suite, full repository suite, full race, PhaseX acceptance and live RPC/Wallet.

These tests use Go 1.23.2, the project's offline dependencies, and local SQLite only. Do not deploy or apply this WIP differential as a general release.
