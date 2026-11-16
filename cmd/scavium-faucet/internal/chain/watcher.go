package chain

import (
	"bytes"
	"context"
	"errors"

	"fmt"
	"log/slog"
	"math/big"

	"github.com/ethereum/go-ethereum"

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
	// safetyGuard checks live exclusive ownership before processing or persisting.
	safetyGuard            func(context.Context) error
	requireReceiptFence642 bool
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

// WithSafetyGuard612 installs a fail-closed live ownership check. It must be
// configured before Run; never change it while the watcher is running.
func (w *Watcher) WithSafetyGuard612(guard func(context.Context) error) *Watcher {
	w.safetyGuard = guard
	return w
}

func (w *Watcher) verifySafety612(ctx context.Context) error {
	if w.safetyGuard == nil {
		return nil
	}
	if err := w.safetyGuard(ctx); err != nil {
		return fmt.Errorf("watcher live ownership lost: %w", err)
	}
	return nil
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
	if err := w.verifySafety612(ctx); err != nil {
		return err
	}
	ticker := time.NewTicker(w.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := w.verifySafety612(ctx); err != nil {
				return err
			}
			if err := w.watchReceipts(ctx); err != nil {
				if ctx.Err() != nil {
					return nil // normal shutdown during a pending store/RPC operation
				}
				return err
			}
			if err := w.verifySafety612(ctx); err != nil {
				return err
			}
			if ctx.Err() != nil {
				return nil
			}
			if err := w.reconcileStuck(ctx); err != nil {
				if ctx.Err() != nil {
					return nil // normal shutdown during stuck-reservation inspection
				}
				return err
			}
		}
	}
}

// watchReceipts fetches receipts for pending transactions and confirms or fails them.
func (w *Watcher) watchReceipts(ctx context.Context) error {
	pending, err := w.client.ListPendingTransactions(ctx, w.cfg.BatchSize)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		if w.metrics != nil {
			w.metrics.IncWatcherRPCFailed()
		}
		w.log.Error("watcher: list pending transactions", "error", err)
		return fmt.Errorf("watcher pending store read failed: %w", err)
	}
	if err := w.verifySafety612(ctx); err != nil {
		return err
	}
	// A malformed or duplicated pending inventory is a durable consistency
	// failure, not an RPC "not found". Never finalize either record until
	// an operator reconciles the store and the signed attempt journal.
	seenClaims := make(map[string]struct{}, len(pending))
	seenHashes := make(map[common.Hash]string, len(pending))
	for _, pt := range pending {
		if pt.ClaimID == "" || pt.TxHash == (common.Hash{}) {
			return fmt.Errorf("watcher pending inventory has empty claim ID or transaction hash")
		}
		if _, exists := seenClaims[pt.ClaimID]; exists {
			return fmt.Errorf("watcher pending inventory repeats claim %q", pt.ClaimID)
		}
		seenClaims[pt.ClaimID] = struct{}{}
		if other, exists := seenHashes[pt.TxHash]; exists {
			return fmt.Errorf("watcher pending inventory reuses transaction hash %s for claims %q and %q", pt.TxHash.Hex(), other, pt.ClaimID)
		}
		seenHashes[pt.TxHash] = pt.ClaimID
	}
	if w.metrics != nil {
		w.metrics.IncWatcherPendingListed(len(pending))
	}
	if len(pending) == 0 {
		return nil
	}

	currentBlock, err := w.chain.BlockNumber(ctx)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		if w.metrics != nil {
			w.metrics.IncWatcherRPCFailed()
		}
		w.log.Error("watcher: get block number", "error", err)
		return fmt.Errorf("watcher block number RPC failed: %w", err)
	}

	for _, pt := range pending {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := w.verifySafety612(ctx); err != nil {
			return err
		}
		receipt, err := w.chain.TransactionReceipt(ctx, pt.TxHash)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			// Only a genuine not-found response means the transaction is
			// still pending. Transport errors and ambiguous RPC failures
			// must stop this cycle rather than be treated as absence.
			if errors.Is(err, ethereum.NotFound) {
				continue
			}
			if w.metrics != nil {
				w.metrics.IncWatcherRPCFailed()
			}
			return fmt.Errorf("watcher receipt RPC failed for claim %q: %w", pt.ClaimID, err)
		}

		// A nil receipt without ethereum.NotFound is an ambiguous RPC result,
		// not proof that the transaction is still pending.
		if receipt == nil {
			return fmt.Errorf("watcher receipt RPC returned nil without error for claim %q", pt.ClaimID)
		}
		// A reverted receipt is not final until the same confirmation depth as
		// a successful receipt. Never fail a claim on an unconfirmed fork.
		if receipt.BlockNumber == nil || receipt.BlockNumber.Sign() < 0 || !receipt.BlockNumber.IsUint64() {
			return fmt.Errorf("watcher receipt has invalid block number for claim %q", pt.ClaimID)
		}
		// An RPC response must identify the transaction requested, not merely
		// a canonical block. Otherwise a wrong receipt could finalize a payout.
		if receipt.TxHash != pt.TxHash || receipt.BlockHash == (common.Hash{}) {
			return fmt.Errorf("watcher receipt has mismatched transaction hash or empty block hash for claim %q", pt.ClaimID)
		}
		// Reject impossible receipt data before the confirmation-depth shortcut:
		// malformed RPC evidence must not hide indefinitely as an unmined tx.
		if err := validateReceiptEvidence676(receipt, pt.ClaimID); err != nil {
			return err
		}
		// Snapshot all mutable RPC receipt evidence before further calls. A provider
		// may reuse the same pointer (including nested logs and big.Int fields)
		// and mutate it during the second read. Comparing two aliases would
		// incorrectly certify changed evidence as stable.
		receipt = snapshotReceipt685(receipt)
		txBlock := receipt.BlockNumber.Uint64()
		if currentBlock < txBlock || currentBlock-txBlock < w.cfg.MinConfirmations {
			continue
		}
		// A receipt alone does not prove that its block belongs to the canonical
		// chain. Refuse terminal transitions if the RPC cannot prove the block.
		headerClient, ok := w.chain.(CanonicalHeaderClient)
		if !ok {
			return fmt.Errorf("watcher canonical header RPC unavailable for claim %q", pt.ClaimID)
		}
		header, headerErr := headerClient.HeaderByNumber(ctx, new(big.Int).SetUint64(txBlock))
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if headerErr != nil {
			if w.metrics != nil {
				w.metrics.IncWatcherRPCFailed()
			}
			return fmt.Errorf("watcher canonical header RPC failed for claim %q: %w", pt.ClaimID, headerErr)
		}
		if header == nil || header.Number == nil || header.Number.Sign() < 0 || !header.Number.IsUint64() {
			return fmt.Errorf("watcher canonical header RPC returned malformed header for claim %q", pt.ClaimID)
		}
		if header.Number.Uint64() != txBlock || header.Hash() != receipt.BlockHash {
			w.log.Error("watcher: receipt not verified on canonical chain", "claim_id", pt.ClaimID, "error", headerErr)
			continue
		}
		// Re-read both receipt and canonical header immediately before persisting a
		// terminal transition. An RPC reorg between the first inspection and the
		// state write must not silently finalize a now-orphaned receipt.
		freshReceipt, freshErr := w.chain.TransactionReceipt(ctx, pt.TxHash)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if freshErr == nil && freshReceipt == nil {
			return fmt.Errorf("watcher receipt recheck RPC returned nil without error for claim %q", pt.ClaimID)
		}
		if freshErr != nil && !errors.Is(freshErr, ethereum.NotFound) {
			if w.metrics != nil {
				w.metrics.IncWatcherRPCFailed()
			}
			return fmt.Errorf("watcher receipt recheck RPC failed for claim %q: %w", pt.ClaimID, freshErr)
		}
		if freshErr == nil {
			if freshReceipt.BlockNumber == nil || freshReceipt.BlockNumber.Sign() < 0 || !freshReceipt.BlockNumber.IsUint64() ||
				freshReceipt.TxHash != pt.TxHash || freshReceipt.BlockHash == (common.Hash{}) {
				return fmt.Errorf("watcher receipt recheck RPC returned malformed receipt for claim %q", pt.ClaimID)
			}
			if err := validateReceiptEvidence676(freshReceipt, pt.ClaimID); err != nil {
				return err
			}
		}
		if freshErr != nil || freshReceipt == nil || freshReceipt.BlockNumber == nil || !freshReceipt.BlockNumber.IsUint64() ||
			freshReceipt.BlockNumber.Uint64() != txBlock || freshReceipt.TxHash != pt.TxHash || freshReceipt.BlockHash != receipt.BlockHash ||
			freshReceipt.Status != receipt.Status || freshReceipt.GasUsed != receipt.GasUsed ||
			freshReceipt.TransactionIndex != receipt.TransactionIndex || freshReceipt.CumulativeGasUsed != receipt.CumulativeGasUsed ||
			!sameReceiptMetadata681(receipt, freshReceipt) || !sameReceiptLogs684(receipt, freshReceipt) {
			w.log.Warn("watcher: receipt changed during canonical inspection", "claim_id", pt.ClaimID, "error", freshErr)
			continue
		}
		freshHeader, freshHeaderErr := headerClient.HeaderByNumber(ctx, new(big.Int).SetUint64(txBlock))
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if freshHeaderErr != nil {
			if w.metrics != nil {
				w.metrics.IncWatcherRPCFailed()
			}
			return fmt.Errorf("watcher canonical header recheck RPC failed for claim %q: %w", pt.ClaimID, freshHeaderErr)
		}
		if freshHeader == nil || freshHeader.Number == nil || freshHeader.Number.Sign() < 0 || !freshHeader.Number.IsUint64() {
			return fmt.Errorf("watcher canonical header recheck RPC returned malformed header for claim %q", pt.ClaimID)
		}
		if freshHeader.Number.Uint64() != txBlock || freshHeader.Hash() != receipt.BlockHash {
			w.log.Warn("watcher: canonical block changed during inspection", "claim_id", pt.ClaimID, "error", freshHeaderErr)
			continue
		}
		// Revalidate the confirmation depth immediately before a terminal
		// transition. A reorganization can lower the canonical head while
		// receipts and headers are being inspected.
		freshHead, headErr := w.chain.BlockNumber(ctx)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if headErr != nil {
			if w.metrics != nil {
				w.metrics.IncWatcherRPCFailed()
			}
			return fmt.Errorf("watcher confirmation head recheck RPC failed for claim %q: %w", pt.ClaimID, headErr)
		}
		if freshHead < txBlock || freshHead-txBlock < w.cfg.MinConfirmations {
			w.log.Warn("watcher: confirmation depth changed during inspection", "claim_id", pt.ClaimID, "error", headErr)
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := w.verifySafety612(ctx); err != nil {
			w.log.Error("watcher: refusing terminal transition after ownership loss", "error", err)
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if receipt.Status == types.ReceiptStatusFailed {
			if err := w.failObserved642(ctx, pt.ClaimID, pt.TxHash, "transaction reverted on-chain"); err != nil {
				w.log.Error("watcher: fail reverted tx", "claim_id", pt.ClaimID, "tx_hash", pt.TxHash.Hex(), "error", err)
				return fmt.Errorf("watcher reverted transaction persistence failed for %s: %w", pt.ClaimID, err)
			} else {
				if w.metrics != nil {
					w.metrics.IncWatcherReverted()
				}
				w.log.Info("watcher: transaction reverted", "claim_id", pt.ClaimID, "tx_hash", pt.TxHash.Hex())
			}
			continue
		}
		if receipt.Status != types.ReceiptStatusSuccessful {
			return fmt.Errorf("watcher receipt has invalid status %d for claim %q", receipt.Status, pt.ClaimID)
		}

		if err := w.confirmObserved642(ctx, pt.ClaimID, pt.TxHash, txBlock, receipt.GasUsed); err != nil {
			w.log.Error("watcher: confirm transaction", "claim_id", pt.ClaimID,
				"tx_hash", pt.TxHash.Hex(), "error", err)
			return fmt.Errorf("watcher confirmed transaction persistence failed for %s: %w", pt.ClaimID, err)
		} else {
			if w.metrics != nil {
				w.metrics.IncWatcherConfirmed()
			}
			w.log.Info("watcher: transaction confirmed", "claim_id", pt.ClaimID,
				"tx_hash", pt.TxHash.Hex(), "block", txBlock)
		}
	}
	return nil
}

// snapshotReceipt685 isolates the first RPC observation from later provider
// mutations. Receipt contains nested pointers and slices, so a shallow copy
// cannot protect canonical comparison or terminal persistence.
func snapshotReceipt685(src *types.Receipt) *types.Receipt {
	if src == nil {
		return nil
	}
	out := *src
	if src.BlockNumber != nil {
		out.BlockNumber = new(big.Int).Set(src.BlockNumber)
	}
	if src.EffectiveGasPrice != nil {
		out.EffectiveGasPrice = new(big.Int).Set(src.EffectiveGasPrice)
	}
	if src.BlobGasPrice != nil {
		out.BlobGasPrice = new(big.Int).Set(src.BlobGasPrice)
	}
	if src.PostState != nil {
		out.PostState = append([]byte(nil), src.PostState...)
	}
	if src.Logs != nil {
		out.Logs = make([]*types.Log, len(src.Logs))
		for i, entry := range src.Logs {
			if entry == nil {
				continue
			}
			logCopy := *entry
			logCopy.Topics = append([]common.Hash(nil), entry.Topics...)
			logCopy.Data = append([]byte(nil), entry.Data...)
			out.Logs[i] = &logCopy
		}
	}
	return &out
}

// sameReceiptMetadata681 compares the remaining execution metadata that an RPC
// provider may change between canonical reads without changing the block hash.
// A changed execution type, gas price, contract creation address, or blob gas
// metadata or post-state is ambiguous evidence: retain the pending claim for reconciliation.
func sameReceiptMetadata681(a, b *types.Receipt) bool {
	if a == nil || b == nil || a.Type != b.Type || a.ContractAddress != b.ContractAddress ||
		a.BlobGasUsed != b.BlobGasUsed || !bytes.Equal(a.PostState, b.PostState) {
		return false
	}
	return sameOptionalBigInt681(a.EffectiveGasPrice, b.EffectiveGasPrice) &&
		sameOptionalBigInt681(a.BlobGasPrice, b.BlobGasPrice)
}

func sameOptionalBigInt681(a, b *big.Int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Cmp(b) == 0
}

// sameReceiptLogs684 rejects conflicting event evidence from repeated RPC reads.
// The log payload, placement and bloom must agree before a terminal write.
// Nil log entries are invalid evidence; nil and empty log lists are equivalent.
func sameReceiptLogs684(a, b *types.Receipt) bool {
	if a == nil || b == nil || a.Bloom != b.Bloom || len(a.Logs) != len(b.Logs) {
		return false
	}
	for i := range a.Logs {
		x, y := a.Logs[i], b.Logs[i]
		if x == nil || y == nil || x.Address != y.Address || x.BlockNumber != y.BlockNumber ||
			x.TxHash != y.TxHash || x.TxIndex != y.TxIndex || x.BlockHash != y.BlockHash ||
			x.Index != y.Index || x.Removed != y.Removed || len(x.Topics) != len(y.Topics) ||
			!bytes.Equal(x.Data, y.Data) {
			return false
		}
		for j := range x.Topics {
			if x.Topics[j] != y.Topics[j] {
				return false
			}
		}
	}
	return true
}

// validateReceiptEvidence676 rejects impossible EVM receipt values before any
// confirmation-depth shortcut and on both canonical verification reads.
// A valid reverted receipt is not treated differently from a successful one
// until its canonicality and confirmation depth have been established.
func validateReceiptEvidence676(r *types.Receipt, claimID string) error {
	if r == nil {
		return fmt.Errorf("watcher nil receipt for claim %q", claimID)
	}
	if r.Status != types.ReceiptStatusFailed && r.Status != types.ReceiptStatusSuccessful {
		return fmt.Errorf("watcher receipt has invalid status %d for claim %q", r.Status, claimID)
	}
	for i, event := range r.Logs {
		if event == nil || event.Removed {
			return fmt.Errorf("watcher receipt has nil or removed log %d for claim %q", i, claimID)
		}
	}
	return nil
}

// reconcileStuck is deliberately diagnostic-only. A sending reservation may
// represent an ambiguous RPC broadcast, including when the signed journal is
// absent. Automatic retries or terminal transitions can duplicate payouts.
// Operators must inspect the durable journal and chain before manual recovery.
func (w *Watcher) reconcileStuck(ctx context.Context) error {
	stuck, err := w.client.ListStuckSending(ctx, w.cfg.StuckTimeout, w.cfg.BatchSize)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		if w.metrics != nil {
			w.metrics.IncWatcherRPCFailed()
		}
		w.log.Error("watcher: list stuck sending", "error", err)
		return fmt.Errorf("watcher stuck store read failed: %w", err)
	}
	if err := w.verifySafety612(ctx); err != nil {
		return err
	}
	seenStuck := make(map[string]struct{}, len(stuck))
	for _, claim := range stuck {
		if claim.ID == "" {
			return fmt.Errorf("watcher stuck inventory has empty claim ID")
		}
		if _, exists := seenStuck[claim.ID]; exists {
			return fmt.Errorf("watcher stuck inventory repeats claim %q", claim.ID)
		}
		seenStuck[claim.ID] = struct{}{}
	}
	if w.metrics != nil {
		w.metrics.IncWatcherStuckFound(len(stuck))
	}
	for _, claim := range stuck {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := w.verifySafety612(ctx); err != nil {
			return err
		}
		w.log.Warn("watcher: sending reservation requires operator reconciliation; no automatic retry", "claim_id", claim.ID)
	}
	return nil
}

// Production SQLite supports the receipt-bound contract. Legacy test stores
// retain the old methods; the application must explicitly require the fence.
func (w *Watcher) confirmObserved642(ctx context.Context, id string, hash common.Hash, block, gas uint64) error {
	if store, ok := w.client.(domain.ReceiptBoundWatcherStore642); ok {
		return store.ConfirmObservedTransaction642(ctx, id, hash, block, gas)
	}
	if w.requireReceiptFence642 {
		return fmt.Errorf("watcher store lacks receipt-bound terminal transitions")
	}
	return w.client.ConfirmTransaction(ctx, id, block, gas)
}
func (w *Watcher) failObserved642(ctx context.Context, id string, hash common.Hash, reason string) error {
	if store, ok := w.client.(domain.ReceiptBoundWatcherStore642); ok {
		return store.FailObservedTransaction642(ctx, id, hash, reason)
	}
	if w.requireReceiptFence642 {
		return fmt.Errorf("watcher store lacks receipt-bound terminal transitions")
	}
	return w.client.FailTransaction(ctx, id, reason)
}

// RequireReceiptFence642 fails closed if a production store lacks the hash-bound API.
func (w *Watcher) RequireReceiptFence642() *Watcher { w.requireReceiptFence642 = true; return w }
