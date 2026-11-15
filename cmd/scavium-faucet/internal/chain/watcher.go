package chain

import (
	"context"
	"fmt"
	"log/slog"
	"math/big"

	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

// WatcherConfig holds tunable parameters for the Watcher.
type WatcherConfig struct {
	// PollInterval controls how often the watcher looks for pending transactions.
	PollInterval time.Duration
	// MinConfirmations is the number of blocks that must follow the tx block before
	// a transaction is considered confirmed (0 = confirm as soon as receipt appears).
	MinConfirmations uint64
	// StuckTimeout is the duration after which a claim in 'sending' state is
	// reported as potentially stranded. The watcher never automatically retries it.
	StuckTimeout time.Duration
	// BatchSize is the maximum number of pending transactions processed per cycle.
	BatchSize int
}

// DefaultWatcherConfig returns a WatcherConfig with conservative production defaults.
func DefaultWatcherConfig() WatcherConfig {
	return WatcherConfig{
		PollInterval:     15 * time.Second,
		MinConfirmations: 1,
		StuckTimeout:     2 * time.Minute,
		BatchSize:        50,
	}
}

// Watcher polls for pending and stuck claims and drives them to terminal states.
// Call Run once; it blocks until ctx is cancelled.
type Watcher struct {
	client  domain.WatcherStore
	chain   ChainClient
	cfg     WatcherConfig
	log     *slog.Logger
	metrics *observability.RuntimeMetrics
}

// NewWatcher creates a Watcher.  If log is nil, slog.Default() is used.
func NewWatcher(store domain.WatcherStore, chain ChainClient, cfg WatcherConfig, log *slog.Logger) *Watcher {
	return NewWatcherWithMetrics(store, chain, cfg, log, nil)
}

// NewWatcherWithMetrics creates a Watcher with optional runtime metrics instrumentation.
func NewWatcherWithMetrics(store domain.WatcherStore, chain ChainClient, cfg WatcherConfig, log *slog.Logger, metrics *observability.RuntimeMetrics) *Watcher {
	if log == nil {
		log = slog.Default()
	}
	return &Watcher{client: store, chain: chain, cfg: cfg, log: log, metrics: metrics}
}

// Run blocks until ctx is cancelled. It calls watchReceipts and inspectStuck
// on every PollInterval tick and returns nil on clean shutdown.
func (w *Watcher) Run(ctx context.Context) error {
	if w.client == nil || w.chain == nil {
		return fmt.Errorf("watcher requires a store and chain client")
	}
	if w.cfg.PollInterval <= 0 || w.cfg.BatchSize <= 0 || w.cfg.StuckTimeout < 0 {
		return fmt.Errorf("watcher requires positive poll interval and batch size, and nonnegative stuck timeout")
	}
	if err := ctx.Err(); err != nil {
		return nil
	}
	ticker := time.NewTicker(w.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			w.watchReceipts(ctx)
			if ctx.Err() != nil {
				return nil
			}
			w.reconcileStuck(ctx)
		}
	}
}

// watchReceipts fetches receipts for pending transactions and confirms or fails them.
func (w *Watcher) watchReceipts(ctx context.Context) {
	pending, err := w.client.ListPendingTransactions(ctx, w.cfg.BatchSize)
	if err != nil {
		if w.metrics != nil {
			w.metrics.IncWatcherRPCFailed()
		}
		w.log.Error("watcher: list pending transactions", "error", err)
		return
	}
	if w.metrics != nil {
		w.metrics.IncWatcherPendingListed(len(pending))
	}
	if len(pending) == 0 {
		return
	}

	currentBlock, err := w.chain.BlockNumber(ctx)
	if err != nil {
		if w.metrics != nil {
			w.metrics.IncWatcherRPCFailed()
		}
		w.log.Error("watcher: get block number", "error", err)
		return
	}

	for _, pt := range pending {
		if ctx.Err() != nil {
			return
		}
		receipt, err := w.chain.TransactionReceipt(ctx, pt.TxHash)
		if err != nil {
			// Not yet mined — skip silently.
			continue
		}

		// A reverted receipt is not final until the same confirmation depth as
		// a successful receipt. Never fail a claim on an unconfirmed fork.
		if receipt == nil || receipt.BlockNumber == nil || receipt.BlockNumber.Sign() < 0 || !receipt.BlockNumber.IsUint64() {
			w.log.Error("watcher: invalid receipt block", "claim_id", pt.ClaimID)
			continue
		}
		// An RPC response must identify the transaction requested, not merely
		// a canonical block. Otherwise a wrong receipt could finalize a payout.
		if receipt.TxHash != pt.TxHash || receipt.BlockHash == (common.Hash{}) {
			w.log.Error("watcher: receipt transaction hash mismatch", "claim_id", pt.ClaimID)
			continue
		}
		txBlock := receipt.BlockNumber.Uint64()
		if currentBlock < txBlock || currentBlock-txBlock < w.cfg.MinConfirmations {
			continue
		}
		// A receipt alone does not prove that its block belongs to the canonical
		// chain. Refuse terminal transitions if the RPC cannot prove the block.
		headerClient, ok := w.chain.(CanonicalHeaderClient)
		if !ok {
			w.log.Error("watcher: canonical header RPC unavailable", "claim_id", pt.ClaimID)
			continue
		}
		header, headerErr := headerClient.HeaderByNumber(ctx, new(big.Int).SetUint64(txBlock))
		if headerErr != nil || header == nil || header.Number == nil || !header.Number.IsUint64() || header.Number.Uint64() != txBlock || header.Hash() != receipt.BlockHash {
			w.log.Error("watcher: receipt not verified on canonical chain", "claim_id", pt.ClaimID, "error", headerErr)
			continue
		}
		// Re-read both receipt and canonical header immediately before persisting a
		// terminal transition. An RPC reorg between the first inspection and the
		// state write must not silently finalize a now-orphaned receipt.
		freshReceipt, freshErr := w.chain.TransactionReceipt(ctx, pt.TxHash)
		if freshErr != nil || freshReceipt == nil || freshReceipt.BlockNumber == nil || !freshReceipt.BlockNumber.IsUint64() ||
			freshReceipt.BlockNumber.Uint64() != txBlock || freshReceipt.TxHash != pt.TxHash || freshReceipt.BlockHash != receipt.BlockHash ||
			freshReceipt.Status != receipt.Status || freshReceipt.GasUsed != receipt.GasUsed ||
			freshReceipt.TransactionIndex != receipt.TransactionIndex || freshReceipt.CumulativeGasUsed != receipt.CumulativeGasUsed {
			w.log.Warn("watcher: receipt changed during canonical inspection", "claim_id", pt.ClaimID, "error", freshErr)
			continue
		}
		freshHeader, freshHeaderErr := headerClient.HeaderByNumber(ctx, new(big.Int).SetUint64(txBlock))
		if freshHeaderErr != nil || freshHeader == nil || freshHeader.Number == nil || !freshHeader.Number.IsUint64() ||
			freshHeader.Number.Uint64() != txBlock || freshHeader.Hash() != receipt.BlockHash {
			w.log.Warn("watcher: canonical block changed during inspection", "claim_id", pt.ClaimID, "error", freshHeaderErr)
			continue
		}
		// Revalidate the confirmation depth immediately before a terminal
		// transition. A reorganization can lower the canonical head while
		// receipts and headers are being inspected.
		freshHead, headErr := w.chain.BlockNumber(ctx)
		if headErr != nil || freshHead < txBlock || freshHead-txBlock < w.cfg.MinConfirmations {
			w.log.Warn("watcher: confirmation depth changed during inspection", "claim_id", pt.ClaimID, "error", headErr)
			continue
		}
		if ctx.Err() != nil {
			return
		}
		if receipt.Status == types.ReceiptStatusFailed {
			if w.metrics != nil {
				w.metrics.IncWatcherReverted()
			}
			if err := w.client.FailTransaction(ctx, pt.ClaimID, "transaction reverted on-chain"); err != nil {
				w.log.Error("watcher: fail reverted tx", "claim_id", pt.ClaimID, "tx_hash", pt.TxHash.Hex(), "error", err)
			} else {
				w.log.Info("watcher: transaction reverted", "claim_id", pt.ClaimID, "tx_hash", pt.TxHash.Hex())
			}
			continue
		}
		if receipt.Status != types.ReceiptStatusSuccessful {
			w.log.Error("watcher: invalid receipt status", "claim_id", pt.ClaimID, "status", receipt.Status)
			continue
		}

		if err := w.client.ConfirmTransaction(ctx, pt.ClaimID, txBlock, receipt.GasUsed); err != nil {
			w.log.Error("watcher: confirm transaction", "claim_id", pt.ClaimID,
				"tx_hash", pt.TxHash.Hex(), "error", err)
		} else {
			if w.metrics != nil {
				w.metrics.IncWatcherConfirmed()
			}
			w.log.Info("watcher: transaction confirmed", "claim_id", pt.ClaimID,
				"tx_hash", pt.TxHash.Hex(), "block", txBlock)
		}
	}
}

// reconcileStuck is deliberately diagnostic-only. A sending reservation may
// represent an ambiguous RPC broadcast, including when the signed journal is
// absent. Automatic retries or terminal transitions can duplicate payouts.
// Operators must inspect the durable journal and chain before manual recovery.
func (w *Watcher) reconcileStuck(ctx context.Context) {
	stuck, err := w.client.ListStuckSending(ctx, w.cfg.StuckTimeout, w.cfg.BatchSize)
	if err != nil {
		if w.metrics != nil {
			w.metrics.IncWatcherRPCFailed()
		}
		w.log.Error("watcher: list stuck sending", "error", err)
		return
	}
	if w.metrics != nil {
		w.metrics.IncWatcherStuckFound(len(stuck))
	}
	for _, claim := range stuck {
		if ctx.Err() != nil {
			return
		}
		w.log.Warn("watcher: sending reservation requires operator reconciliation; no automatic retry", "claim_id", claim.ID)
	}
}
