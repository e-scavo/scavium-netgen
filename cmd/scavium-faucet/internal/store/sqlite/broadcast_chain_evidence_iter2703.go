package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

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
	// Iter3859: when the RPC exposes network identity, bind the diagnostic
	// receipt evidence to the same chain as the signed journal. A receipt
	// from a failover node on another network is not usable recovery proof.
	chainRPC, hasChainID := rpc.(interface {
		ChainID(context.Context) (*big.Int, error)
	})
	checkChain := func() error {
		if !hasChainID {
			return nil
		} // legacy read-only fixtures
		observed, chainErr := chainRPC.ChainID(ctx)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if chainErr != nil {
			return fmt.Errorf("read broadcast recovery RPC chain identity: %w", chainErr)
		}
		if observed == nil || observed.Cmp(big.NewInt(ev.JournalChainID)) != 0 {
			return errors.New("broadcast recovery RPC chain identity mismatch")
		}
		return nil
	}
	if !ev.JournalPending || !ev.ClaimSending || !ev.JournalVerified {
		return out, errors.New("broadcast recovery journal is not verified and pending")
	}
	if err := checkChain(); err != nil {
		return out, err
	}
	receipt, err := rpc.TransactionReceipt(ctx, ev.Hash)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return BroadcastChainEvidence2703{}, ctxErr
	}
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
	if ctxErr := ctx.Err(); ctxErr != nil {
		return BroadcastChainEvidence2703{}, ctxErr
	}
	if err != nil {
		return out, fmt.Errorf("broadcast recovery head unavailable: %w", err)
	}
	if !receipt.BlockNumber.IsUint64() || receipt.BlockNumber.Uint64() > head {
		return out, errors.New("broadcast recovery receipt beyond head")
	}
	header, err := rpc.HeaderByNumber(ctx, receipt.BlockNumber)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return BroadcastChainEvidence2703{}, ctxErr
	}
	if err != nil {
		return out, fmt.Errorf("broadcast recovery canonical header unavailable: %w", err)
	}
	canonicalOK, canonicalErr := chain.MatchCanonicalHeader6488_18(ctx, rpc, header, receipt.BlockNumber, receipt.BlockHash)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return BroadcastChainEvidence2703{}, ctxErr
	}
	if canonicalErr != nil {
		return out, fmt.Errorf("broadcast recovery published block verification: %w", canonicalErr)
	}
	if !canonicalOK {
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
	// Iter3865: finality is not stable if the canonical block or receipt
	// changes while the head and network identity are being inspected.
	// Repeat both observations before returning a positive finality report.
	if out.FinalitySatisfied {
		second, secondErr := rpc.TransactionReceipt(ctx, ev.Hash)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return BroadcastChainEvidence2703{}, ctxErr
		}
		if secondErr != nil {
			return BroadcastChainEvidence2703{}, fmt.Errorf("recheck broadcast recovery receipt: %w", secondErr)
		}
		if second == nil || second.TxHash != receipt.TxHash || second.BlockNumber == nil || second.BlockNumber.Cmp(receipt.BlockNumber) != 0 || second.BlockHash != receipt.BlockHash || second.Status != receipt.Status || second.GasUsed != receipt.GasUsed || second.TransactionIndex != receipt.TransactionIndex {
			return BroadcastChainEvidence2703{}, errors.New("broadcast recovery receipt changed during finality inspection")
		}
		finalHeader, headerErr := rpc.HeaderByNumber(ctx, receipt.BlockNumber)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return BroadcastChainEvidence2703{}, ctxErr
		}
		if headerErr != nil {
			return BroadcastChainEvidence2703{}, fmt.Errorf("recheck broadcast recovery canonical header: %w", headerErr)
		}
		finalOK, finalErr := chain.MatchCanonicalHeader6488_18(ctx, rpc, finalHeader, receipt.BlockNumber, receipt.BlockHash)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return BroadcastChainEvidence2703{}, ctxErr
		}
		if finalErr != nil {
			return BroadcastChainEvidence2703{}, fmt.Errorf("broadcast recovery final published block verification: %w", finalErr)
		}
		if !finalOK {
			return BroadcastChainEvidence2703{}, errors.New("broadcast recovery canonical header changed during finality inspection")
		}
		// Iter3868: a head rollback during the inspection can invalidate
		// the confirmation depth even when the receipt block remains canonical.
		finalHead, headErr := rpc.BlockNumber(ctx)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return BroadcastChainEvidence2703{}, ctxErr
		}
		if headErr != nil {
			return BroadcastChainEvidence2703{}, fmt.Errorf("recheck broadcast recovery head: %w", headErr)
		}
		if finalHead < receipt.BlockNumber.Uint64() || finalHead < head {
			return BroadcastChainEvidence2703{}, errors.New("broadcast recovery head changed during finality inspection")
		}
	}
	if err := checkChain(); err != nil {
		return BroadcastChainEvidence2703{}, err
	}
	return out, nil
}
