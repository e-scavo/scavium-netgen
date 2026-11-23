# Impl26 iterations 1986-1987: direct unsigned exit integrity

## 1986 recipient
Both `ReleaseUnsentClaim` and `Fail` reject a sending reservation whose recipient is a SQLite BLOB, malformed EVM address or the zero address. Regression: `TestSendingExit1986RejectsCorruptRecipient` (three cases).

## 1987 token metadata
The same transaction-local validation rejects unknown token types, token type/contract BLOB storage, malformed ERC20 contract addresses and zero ERC20 contracts. The historical empty token type remains supported. Regression: `TestSendingExit1987RejectsCorruptTokenMetadata` (five cases).

## Executed verification
Go 1.23.2, offline dependencies, focused tests and StuckSending regressions PASS. No complete package, race, RPC or live blockchain acceptance claimed.

## Remaining
Journal signed transitions, multiprocess fencing, finality/reorg, X.7 authority, parity and 46 E2E certifications remain pending.
