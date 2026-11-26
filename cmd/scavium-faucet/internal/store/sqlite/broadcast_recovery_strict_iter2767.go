package sqlite

import (
	"context"
	"errors"
	"math/big"
)

// VerifiedBroadcastChainReader2767 is the production-grade recovery contract:
// the RPC endpoint must identify its live network, not merely provide receipts.
// The older minimal reader remains available for offline legacy fixtures.
type VerifiedBroadcastChainReader2767 interface {
	BroadcastRecoveryChainReader
	ChainID(context.Context) (*big.Int, error)
}

// ReleaseVerifiedBroadcastBarrierStrict2767 refuses recovery from an adapter
// that cannot prove its network identity. This only releases the stranded RPC
// barrier after canonical receipt verification; it never ACKs or rebroadcasts.
func (s *Store) ReleaseVerifiedBroadcastBarrierStrict2767(ctx context.Context, rpc VerifiedBroadcastChainReader2767, minConfirmations uint64) error {
	if rpc == nil {
		return errors.New("strict broadcast recovery requires chain identity")
	}
	return s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, minConfirmations)
}
