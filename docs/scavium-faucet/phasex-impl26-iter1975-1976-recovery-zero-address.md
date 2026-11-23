# Iter1975–1976: zero-address payout recovery fences

The SQLite unsigned `sending` inventory now fails closed for zero ERC20 contracts and zero recipients, including reservations outside the requested page. Both invariants already exist at the sender trust boundary; inventory must not return partial recovery results when corrupt durable payout evidence exists.

Verification: `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run TestStuckSending` PASS. Full Go and race suites, RPC, Wallet and live-chain certification not executed here.
