# Impl26 / Iter1027 — delegated EVM code and PUSH0 proxy fail-closed

## Productive change

The operator-trusted ERC20 authority verifier now routes EIP-7702 delegation designators (`ef0100`) and PUSH0-based minimal proxy runtimes (`365f5f375f5f365f73` + implementation address) to manual review. These mechanisms are not supported by the opt-in automatic owner/role policy. The existing EIP-1967 slot inspection and classic EIP-1167 detection remain intact. The checks are applied before metadata, owner and role reads.

## Regression

`TestAuthority1027RejectsDelegatedAndPush0ProxyBytecode` checks both mechanisms (including embedded PUSH0 pattern) through owner, configured-role, and combined policy entrypoints. Positive authority evidence is forbidden.

## Executed checks

- `go test -count=5 ./cmd/scavium-faucet/internal/chain` PASS.
- `go test -race -count=1 ./cmd/scavium-faucet/internal/chain` PASS.
- `go test ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi` PASS.
- SQLite full package attempted; exceeded execution window, **not certified**.
- Global test and global race not certified. No live EVM testing performed.

## Limitations

These bytecode patterns are conservative guards, not comprehensive proxy classification. Unknown proxy/governance schemes still require manual review and independent on-chain acceptance. The full X.1–X.7 acceptance matrix remains open.
