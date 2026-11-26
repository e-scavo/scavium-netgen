package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// BroadcastRecoveryChainReader deliberately requires only read-only chain RPCs.
// A missing receipt does NOT prove that a submitted transaction was rejected.
type BroadcastRecoveryChainReader interface {
	TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error)
	HeaderByNumber(context.Context, *big.Int) (*types.Header, error)
	BlockNumber(context.Context) (uint64, error)
}

type BroadcastChainEvidence2703 struct {
	BroadcastRecoveryEvidence
	ReceiptFound       bool
	ReceiptBlockHash   common.Hash
	ReceiptBlockNumber uint64
	ReceiptGasUsed     uint64
	ReceiptTxIndex     uint
	Canonical          bool
	Successful         bool
	Confirmations      uint64
	FinalitySatisfied  bool
}

// InspectBroadcastChainEvidence2703 is diagnostic only. It never removes an
// in-flight barrier, rebroadcasts, or acknowledges a payout. Even a canonical
// receipt can be invalidated by a future reorg; operators must use the normal
// fenced recovery path to complete a claim.
func (s *Store) InspectBroadcastChainEvidence2703(ctx context.Context, rpc BroadcastRecoveryChainReader, minConfirmations uint64) (BroadcastChainEvidence2703, error) {
	var out BroadcastChainEvidence2703
	if ctx == nil || rpc == nil || minConfirmations == 0 {
		return out, errors.New("invalid broadcast chain inspection")
	}
	ev, err := s.InspectBroadcastRecovery(ctx)
	if err != nil {
		return out, err
	}
	out.BroadcastRecoveryEvidence = ev
	if !ev.JournalPending || !ev.ClaimSending || !ev.JournalVerified {
		return out, errors.New("broadcast recovery journal is not verified and pending")
	}
	receipt, err := rpc.TransactionReceipt(ctx, ev.Hash)
	if err != nil {
		return out, fmt.Errorf("broadcast recovery receipt unavailable: %w", err)
	}
	if receipt == nil {
		return out, nil
	}
	if receipt.TxHash != ev.Hash || receipt.BlockNumber == nil || receipt.BlockNumber.Sign() <= 0 || receipt.BlockHash == (common.Hash{}) {
		return out, errors.New("invalid broadcast recovery receipt identity")
	}
	out.ReceiptFound = true
	out.Successful = receipt.Status == types.ReceiptStatusSuccessful
	head, err := rpc.BlockNumber(ctx)
	if err != nil {
		return out, fmt.Errorf("broadcast recovery head unavailable: %w", err)
	}
	if !receipt.BlockNumber.IsUint64() || receipt.BlockNumber.Uint64() > head {
		return out, errors.New("broadcast recovery receipt beyond head")
	}
	header, err := rpc.HeaderByNumber(ctx, receipt.BlockNumber)
	if err != nil {
		return out, fmt.Errorf("broadcast recovery canonical header unavailable: %w", err)
	}
	if header == nil || header.Number == nil || header.Number.Cmp(receipt.BlockNumber) != 0 || header.Hash() != receipt.BlockHash {
		return out, nil
	}
	// Iter2738: bind the observed canonical inclusion to the second read
	// performed before releasing the durable RPC barrier.
	out.ReceiptBlockHash = receipt.BlockHash
	out.ReceiptBlockNumber = receipt.BlockNumber.Uint64()
	// Iter2740: bind receipt position and execution gas to the same canonical
	// observation. A contradictory second RPC result is not safe recovery proof.
	out.ReceiptGasUsed = receipt.GasUsed
	out.ReceiptTxIndex = receipt.TransactionIndex
	out.Canonical = true
	// Iter2760: subtraction is safe after the head check, but adding one
	// overflows at MaxUint64 when the receipt was mined in block 1.
	// Saturate rather than turning maximal finality into zero confirmations.
	depth := head - receipt.BlockNumber.Uint64()
	if depth == math.MaxUint64 {
		out.Confirmations = math.MaxUint64
	} else {
		out.Confirmations = depth + 1
	}
	out.FinalitySatisfied = out.Successful && out.Confirmations >= minConfirmations
	return out, nil
}
