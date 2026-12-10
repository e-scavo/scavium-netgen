package app

import "scavium-netgen/cmd/scavium-faucet/internal/chain"

// strictStartupBroadcastReader2770 combines the mandatory production ChainID
// interface with canonical header lookup. No fallback to the legacy reader is
// permitted when startup is recovering a crashed live RPC transmission.
type strictStartupBroadcastReader2770 struct {
	chain.ChainClient
	chain.CanonicalHeaderClient
}
