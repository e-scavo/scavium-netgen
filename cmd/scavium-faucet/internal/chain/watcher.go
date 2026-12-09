package chain

import (
	"bytes"
	"context"
	"errors"

	"fmt"
	"log/slog"
	"math"
	"math/big"
	"sync/atomic"

	"github.com/ethereum/go-ethereum"

	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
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
	// Iter6488.19: bound sequential transient SQLite terminal deferrals.
	terminalBusyCount6488_19 atomic.Uint32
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
	// Iter2144: configuration helpers may be reached through optional watcher
	// wiring during startup. Never panic on a nil receiver; preserve nil so
	// the subsequent Run/terminal preflight fails closed without chain access.
	if w == nil {
		return nil
	}
	w.safetyGuard = guard
	return w
}

func (w *Watcher) verifySafety612(ctx context.Context) error {
	// Iter2128: direct ownership checks must not dereference an absent watcher.
	if w == nil {
		return errors.New("watcher ownership check requires an instance")
	}
	if ctx == nil {
		return errors.New("watcher ownership check requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if w.safetyGuard == nil {
		return nil
	}
	if err := w.safetyGuard(ctx); err != nil {
		return fmt.Errorf("watcher live ownership lost: %w", err)
	}
	// Iter2121: guards may return nil after a concurrent cancellation.
	// Never interpret that response as continuing ownership.
	return ctx.Err()
}

// Run blocks until ctx is cancelled. It calls watchReceipts and inspectStuck
// on every PollInterval tick and returns nil on clean shutdown.
func (w *Watcher) Run(ctx context.Context) error {
	// Iter2127: direct calls on a nil watcher must fail closed before
	// accessing configuration, stores or chain clients.
	if w == nil {
		return errors.New("watcher instance is nil")
	}
	// Iter2118: a missing execution context is never valid ownership evidence.
	// Fail closed before store/RPC access instead of panicking on ctx.Err().
	if ctx == nil {
		return errors.New("watcher requires non-nil context")
	}

	if nilSenderDependency499(w.client) || nilSenderDependency499(w.chain) {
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
	if err := w.requireReceiptStore2074(); err != nil {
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
	// Iter2127: direct calls on a nil watcher must fail closed before
	// accessing configuration, stores or chain clients.
	if w == nil {
		return errors.New("watcher instance is nil")
	}
	// Iter2122: direct invocations must reject absent or typed-nil dependencies.
	if nilSenderDependency499(w.client) || nilSenderDependency499(w.chain) {
		return errors.New("watcher requires a store and chain client")
	}

	// Iter2118: a missing execution context is never valid ownership evidence.
	// Fail closed before store/RPC access instead of panicking on ctx.Err().
	if ctx == nil {
		return errors.New("watcher requires non-nil context")
	}

	// Iter2138: direct polling entrypoints are used by recovery tooling and
	// tests outside Run. Reject an invalid batch bound before any inventory
	// access: an implementation-specific interpretation of zero/negative
	// limits must never silently widen the set of claims being processed.
	if w.cfg.BatchSize <= 0 {
		return errors.New("watcher receipt polling requires positive batch size")
	}

	// Iter2074: a production watcher requiring receipt-bound writes must reject
	// a legacy store before reading RPC or processing any pending inventory.
	// Deferring this check until a terminal receipt leaves an invalid deployment
	// apparently healthy for hours, and may perform unnecessary RPC work.
	if err := w.requireReceiptStore2074(); err != nil {
		return err
	}
	// Iter2077: direct polling must verify live ownership before the first
	// store read. A revoked lease must not permit even diagnostic inventory
	// access, and a nil/cancelled context must fail before touching the store.
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := w.verifySafety612(ctx); err != nil {
		return err
	}
	pending, err := w.client.ListPendingTransactions(ctx, w.cfg.BatchSize)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	// Iter2094: an inventory read may revoke the lease and return a store
	// error. Report lost ownership first, for both successful and failed
	// reads; a generic store error must not mask the fencing failure.
	if guardErr := w.verifySafety612(ctx); guardErr != nil {
		return guardErr
	}
	if err != nil {
		if w.metrics != nil {
			w.metrics.IncWatcherRPCFailed()
		}
		w.log.Error("watcher: list pending transactions", "error", err)
		return fmt.Errorf("watcher pending store read failed: %w", err)
	}
	// Iter2142: the WatcherStore contract bounds this inventory by BatchSize.
	// A buggy or adversarial adapter returning additional claims must not
	// silently widen a single authority-sensitive polling cycle. Reject the
	// entire batch before any chain RPC or terminal persistence.
	if len(pending) > w.cfg.BatchSize {
		return fmt.Errorf("watcher pending inventory exceeds configured batch size: got %d, limit %d", len(pending), w.cfg.BatchSize)
	}
	if err := w.verifySafety612(ctx); err != nil {
		return err
	}
	if len(pending) == 0 {
		w.terminalBusyCount6488_19.Store(0)
	}
	// A malformed or duplicated pending inventory is a durable consistency
	// failure, not an RPC "not found". Never finalize either record until
	// an operator reconciles the store and the signed attempt journal.
	seenClaims := make(map[string]struct{}, len(pending))
	seenHashes := make(map[common.Hash]string, len(pending))
	for _, pt := range pending {
		// Iter2131: validating a large, already-fetched inventory is still
		// ownership-sensitive work. A revoked lease or cancelled request
		// must stop validation before any subsequent chain RPC.
		if err := w.verifySafety612(ctx); err != nil {
			return err
		}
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
	// Iter2099: the initial head RPC can revoke ownership and fail in the
	// same call. Never mask a lost lease behind a transport error or let a
	// successful but stale head be used to authorize later receipt checks.
	if guardErr := w.verifySafety612(ctx); guardErr != nil {
		return guardErr
	}
	if err != nil {
		if w.metrics != nil {
			w.metrics.IncWatcherRPCFailed()
		}
		w.log.Error("watcher: get block number", "error", err)
		return fmt.Errorf("watcher block number RPC failed: %w", err)
	}

	// Iter2081: a slow head RPC can outlive the exclusive lease. Recheck
	// ownership before beginning any per-claim receipt RPC; the check at
	// the start of the next iteration alone is insufficient for an empty
	// or malformed inventory and does not fence the first receipt promptly.
	if err := w.verifySafety612(ctx); err != nil {
		return err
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
		// Iter2090: a NotFound response is not permission to silently complete
		// this poll after the lease was revoked during the RPC. Fence every
		// outcome, including NotFound, transport failure and nil receipts.
		if err := w.verifySafety612(ctx); err != nil {
			return err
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
		// Iter2082: the receipt RPC may block while another process takes
		// ownership. Do not continue with canonical-header RPC or any other
		// processing once the live guard reports a revoked lease.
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
		// Iter2085: a canonical-header RPC may outlive the lease. Fence before issuing the second receipt RPC.
		if err := w.verifySafety612(ctx); err != nil {
			return err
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
		canonicalMatch, canonicalErr := MatchCanonicalHeader6488_18(ctx, headerClient, header, receipt.BlockNumber, receipt.BlockHash)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err := w.verifySafety612(ctx); err != nil {
			return err
		}
		if canonicalErr != nil {
			return fmt.Errorf("watcher published canonical block verification for claim %q: %w", pt.ClaimID, canonicalErr)
		}
		if !canonicalMatch {
			w.log.Warn("watcher: receipt not verified on canonical chain", "claim_id", pt.ClaimID,
				"receipt_block_hash", receipt.BlockHash.Hex(), "computed_header_hash", header.Hash().Hex())
			continue
		}
		// Re-read both receipt and canonical header immediately before persisting a
		// terminal transition. An RPC reorg between the first inspection and the
		// state write must not silently finalize a now-orphaned receipt.
		freshReceipt, freshErr := w.chain.TransactionReceipt(ctx, pt.TxHash)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		// Iter2086: revalidate ownership after the second receipt before querying the header again.
		if err := w.verifySafety612(ctx); err != nil {
			return err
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
			// Iter2148: if a recheck changes the bloom, retain the claim
			// pending rather than treating a malformed replacement as a
			// terminal error. The two observations are already inconsistent;
			// neither may authorize a write. A stable but forged bloom still
			// fails the evidence validator on the first read.
			if freshReceipt.Bloom != receipt.Bloom {
				w.log.Warn("watcher: receipt bloom changed during canonical inspection", "claim_id", pt.ClaimID)
				continue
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
		// Iter2087: a second canonical-header RPC may outlive the lease. Fence before querying the head.
		if err := w.verifySafety612(ctx); err != nil {
			return err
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
		freshCanonicalMatch, freshCanonicalErr := MatchCanonicalHeader6488_18(ctx, headerClient, freshHeader, receipt.BlockNumber, receipt.BlockHash)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err := w.verifySafety612(ctx); err != nil {
			return err
		}
		if freshCanonicalErr != nil {
			return fmt.Errorf("watcher final published block verification for claim %q: %w", pt.ClaimID, freshCanonicalErr)
		}
		if !freshCanonicalMatch {
			w.log.Warn("watcher: canonical block changed during inspection", "claim_id", pt.ClaimID,
				"receipt_block_hash", receipt.BlockHash.Hex(), "computed_header_hash", freshHeader.Hash().Hex())
			continue
		}
		// Revalidate the confirmation depth immediately before a terminal
		// transition. A reorganization can lower the canonical head while
		// receipts and headers are being inspected.
		freshHead, headErr := w.chain.BlockNumber(ctx)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		// Iter2091: a revoked lease must be reported even when the head
		// recheck indicates a reorg or its RPC returns an error. Otherwise
		// the watcher may report a healthy cycle after losing authority.
		if err := w.verifySafety612(ctx); err != nil {
			return err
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
		// The watcher has independently rechecked the canonical receipt and
		// confirmation depth. Pass fee evidence to the same SQLite transaction
		// that finalizes the claim so a crash cannot lose the gas debit.
		feeCtx6562 := funding.WithReceiptGas(ctx, receipt.EffectiveGasPrice, receipt.GasUsed)
		if receipt.Status == types.ReceiptStatusFailed {
			if err := w.failObserved642(feeCtx6562, pt.ClaimID, pt.TxHash, "transaction reverted on-chain"); err != nil {
				if deferred, safetyErr := w.deferBusyTerminal6488_19(ctx, pt.ClaimID, err); safetyErr != nil {
					return safetyErr
				} else if deferred {
					// Re-fetch receipt and canonical block before retrying on next poll.
					return nil
				}
				w.log.Error("watcher: fail reverted tx", "claim_id", pt.ClaimID, "tx_hash", pt.TxHash.Hex(), "error", err)
				return fmt.Errorf("watcher reverted transaction persistence failed for %s: %w", pt.ClaimID, err)
			} else {
				w.terminalBusyCount6488_19.Store(0)
				if w.metrics != nil {
					w.metrics.IncWatcherReverted()
				}
				w.log.Info("watcher: transaction reverted", "claim_id", pt.ClaimID, "tx_hash", pt.TxHash.Hex())
			}
			continue
		}
		// 6562: wallet-financed ERC20 payouts must prove the contract emitted
		// an exact Transfer FROM the signed Faucet sender TO the recipient.
		// Legacy configured tokens retain their existing reconciliation contract.
		if receipt.Status == types.ReceiptStatusSuccessful {
			fundedStore, supported := w.client.(interface {
				FundingClaimReserved6562(context.Context, string) (bool, error)
			})
			if supported {
				funded, fundErr := fundedStore.FundingClaimReserved6562(ctx, pt.ClaimID)
				if fundErr != nil {
					return fmt.Errorf("read funded claim identity: %w", fundErr)
				}
				if funded {
					getter, ok := w.client.(interface {
						GetClaim(context.Context, string) (domain.Claim, error)
					})
					reader, okRPC := w.chain.(interface {
						TransactionByHash(context.Context, common.Hash) (*types.Transaction, bool, error)
					})
					if !ok || !okRPC {
						return fmt.Errorf("funded claim receipt requires claim and signed transaction readers")
					}
					claim, getErr := getter.GetClaim(ctx, pt.ClaimID)
					if getErr != nil {
						return fmt.Errorf("load funded claim identity: %w", getErr)
					}
					if claim.TokenType != domain.TokenTypeERC20 {
						return fmt.Errorf("funded claim changed token type")
					}
					transaction, pending, txErr := reader.TransactionByHash(ctx, pt.TxHash)
					if txErr != nil || pending || transaction == nil || transaction.Hash() != pt.TxHash {
						return fmt.Errorf("funded claim transaction unavailable or inconsistent")
					}
					cid, cidErr := w.chain.ChainID(ctx)
					if cidErr != nil || cid == nil || cid.Sign() <= 0 {
						return fmt.Errorf("funded claim chain ID unavailable")
					}
					from, signerErr := types.Sender(types.LatestSignerForChainID(cid), transaction)
					if signerErr != nil {
						return fmt.Errorf("funded claim signed sender unavailable")
					}
					if !VerifiedERC20Transfer6562(claim, receipt, from) {
						if err := w.failObserved642(feeCtx6562, pt.ClaimID, pt.TxHash, "missing or inconsistent funded ERC20 Transfer event"); err != nil {
							return fmt.Errorf("record funded ERC20 transfer failure: %w", err)
						}
						continue
					}
				}
			}
		}
		if receipt.Status != types.ReceiptStatusSuccessful {
			return fmt.Errorf("watcher receipt has invalid status %d for claim %q", receipt.Status, pt.ClaimID)
		}

		if err := w.confirmObserved642(feeCtx6562, pt.ClaimID, pt.TxHash, txBlock, receipt.GasUsed); err != nil {
			if deferred, safetyErr := w.deferBusyTerminal6488_19(ctx, pt.ClaimID, err); safetyErr != nil {
				return safetyErr
			} else if deferred {
				// Never retry a stale canonical snapshot after a writer conflict.
				return nil
			}
			w.log.Error("watcher: confirm transaction", "claim_id", pt.ClaimID,
				"tx_hash", pt.TxHash.Hex(), "error", err)
			return fmt.Errorf("watcher confirmed transaction persistence failed for %s: %w", pt.ClaimID, err)
		} else {
			w.terminalBusyCount6488_19.Store(0)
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
	// Iter2050: the observed SQLite terminal writer persists these EVM
	// uint64 values in signed INTEGER columns. Fail closed at the RPC boundary
	// for both successful and reverted receipts; otherwise an out-of-range
	// receipt could be mistaken for pending when depth is not yet sufficient.
	if r.BlockNumber != nil && r.BlockNumber.Sign() >= 0 && r.BlockNumber.IsUint64() && r.BlockNumber.Uint64() > math.MaxInt64 {
		return fmt.Errorf("watcher receipt block number exceeds SQLite signed integer range for claim %q", claimID)
	}
	if r.GasUsed > math.MaxInt64 {
		return fmt.Errorf("watcher receipt gas used exceeds SQLite signed integer range for claim %q", claimID)
	}
	// Iter2053: cumulative gas is monotonically allocated within a block.
	// A receipt whose per-transaction gas exceeds its cumulative total is
	// internally contradictory RPC evidence, regardless of confirmation depth.
	// Some legacy RPC fixtures omit cumulative gas (zero); only compare when
	// the provider actually supplies a nonzero cumulative value.
	if r.CumulativeGasUsed != 0 && r.GasUsed > r.CumulativeGasUsed {
		return fmt.Errorf("watcher receipt gas used exceeds cumulative gas for claim %q", claimID)
	}
	// Iter2064: execution gas prices are nonnegative EVM quantities. A
	// negative big.Int is impossible on-chain but can be supplied by a broken
	// or adversarial RPC adapter. Check both canonical reads before a terminal
	// transition, including receipts below the required confirmation depth.
	if (r.EffectiveGasPrice != nil && r.EffectiveGasPrice.Sign() < 0) ||
		(r.BlobGasPrice != nil && r.BlobGasPrice.Sign() < 0) {
		return fmt.Errorf("watcher receipt has negative gas price for claim %q", claimID)
	}
	// Iter2067: RPC adapters expose gas prices as arbitrary-precision signed
	// big.Int values, but Ethereum quantities are bounded to uint256. A
	// nonnegative value with more than 256 bits cannot be valid on-chain.
	// Enforce this on both independent receipt observations before finality.
	if (r.EffectiveGasPrice != nil && r.EffectiveGasPrice.BitLen() > 256) ||
		(r.BlobGasPrice != nil && r.BlobGasPrice.BitLen() > 256) {
		return fmt.Errorf("watcher receipt gas price exceeds EVM uint256 range for claim %q", claimID)
	}
	// Iter2059: populated EVM log indices identify a unique position in the
	// canonical block and must increase within a single receipt. Providers and
	// historical fixtures may omit the index (zero); do not infer an index
	// from those absent values, but never accept two contradictory populated
	// indices or a backwards sequence. This check precedes depth shortcuts.
	var previousPopulatedLogIndex uint
	var havePopulatedLogIndex bool
	for i, event := range r.Logs {
		if event == nil || event.Removed {
			return fmt.Errorf("watcher receipt has nil or removed log %d for claim %q", i, claimID)
		}
		// Iter2146: an EVM LOG0..LOG4 opcode can emit at most four indexed
		// topics. A fifth topic is impossible protocol evidence, even when
		// the transaction hash and canonical header otherwise agree. Reject
		// it before the confirmation-depth shortcut and on both RPC reads;
		// never authorize a terminal payout from a malformed log payload.
		if len(event.Topics) > 4 {
			return fmt.Errorf("watcher receipt log %d exceeds EVM topic limit for claim %q", i, claimID)
		}
		// Iter2137: a zero index following an explicitly populated index
		// cannot be a valid canonical log position. Historically zero was
		// accepted as omitted metadata for old RPC fixtures; that leniency
		// remains for all-zero lists and for a first log at index zero,
		// but must not hide a backwards transition in a mixed list.
		if event.Index == 0 && havePopulatedLogIndex {
			return fmt.Errorf("watcher receipt log indices are not strictly increasing for claim %q", claimID)
		}
		if event.Index != 0 {
			if havePopulatedLogIndex && event.Index <= previousPopulatedLogIndex {
				return fmt.Errorf("watcher receipt log indices are not strictly increasing for claim %q", claimID)
			}
			previousPopulatedLogIndex = event.Index
			havePopulatedLogIndex = true
		}
		// Iter2055: an RPC log that explicitly identifies another transaction
		// or block cannot be evidence for this receipt. Legacy fixtures may
		// omit placement metadata (zero values); validate populated fields.
		if (event.TxHash != (common.Hash{}) && event.TxHash != r.TxHash) ||
			(event.BlockHash != (common.Hash{}) && event.BlockHash != r.BlockHash) ||
			(event.BlockNumber != 0 && r.BlockNumber != nil && r.BlockNumber.IsUint64() && event.BlockNumber != r.BlockNumber.Uint64()) ||
			(event.TxIndex != 0 && event.TxIndex != r.TransactionIndex) {
			return fmt.Errorf("watcher receipt log %d contradicts receipt placement for claim %q", i, claimID)
		}
	}
	// Iter2147: a populated receipt bloom is a deterministic commitment to
	// the addresses and topics of its logs. A provider can return identical,
	// noncanonical bloom metadata in both receipt reads; comparing the reads
	// alone cannot detect this contradiction. Legacy fixtures omit the bloom
	// entirely, so preserve that compatibility only for an all-zero bloom.
	if r.Bloom != (types.Bloom{}) && r.Bloom != types.CreateBloom(r) {
		return fmt.Errorf("watcher receipt bloom contradicts logs for claim %q", claimID)
	}
	return nil
}

// reconcileStuck is deliberately diagnostic-only. A sending reservation may
// represent an ambiguous RPC broadcast, including when the signed journal is
// absent. Automatic retries or terminal transitions can duplicate payouts.
// Operators must inspect the durable journal and chain before manual recovery.
func (w *Watcher) reconcileStuck(ctx context.Context) error {
	// Iter2127: direct calls on a nil watcher must fail closed before
	// accessing configuration, stores or chain clients.
	if w == nil {
		return errors.New("watcher instance is nil")
	}
	// Iter2122: direct invocations must reject absent or typed-nil dependencies.
	if nilSenderDependency499(w.client) || nilSenderDependency499(w.chain) {
		return errors.New("watcher requires a store and chain client")
	}

	// Iter2118: a missing execution context is never valid ownership evidence.
	// Fail closed before store/RPC access instead of panicking on ctx.Err().
	if ctx == nil {
		return errors.New("watcher requires non-nil context")
	}

	// Iter2139: reconcileStuck may be invoked directly, bypassing Run's
	// configuration preflight. A negative timeout or nonpositive batch size
	// must not be interpreted by the store as an unbounded recovery query.
	if w.cfg.BatchSize <= 0 || w.cfg.StuckTimeout < 0 {
		return errors.New("watcher stuck inspection requires positive batch size and nonnegative timeout")
	}

	// Iter2078: diagnostic-only recovery still requires live ownership before
	// reading durable reservations. Never query after lease revocation.
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := w.verifySafety612(ctx); err != nil {
		return err
	}
	stuck, err := w.client.ListStuckSending(ctx, w.cfg.StuckTimeout, w.cfg.BatchSize)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	// Iter2094: an inventory read may revoke the lease and return a store
	// error. Report lost ownership first, for both successful and failed
	// reads; a generic store error must not mask the fencing failure.
	if guardErr := w.verifySafety612(ctx); guardErr != nil {
		return guardErr
	}
	if err != nil {
		if w.metrics != nil {
			w.metrics.IncWatcherRPCFailed()
		}
		w.log.Error("watcher: list stuck sending", "error", err)
		return fmt.Errorf("watcher stuck store read failed: %w", err)
	}
	// Iter2143: diagnostic inventories obey the same bounded contract.
	// Do not emit partial operator guidance for an oversized, inconsistent
	// batch: the adapter must first be repaired and the inventory re-read.
	if len(stuck) > w.cfg.BatchSize {
		return fmt.Errorf("watcher stuck inventory exceeds configured batch size: got %d, limit %d", len(stuck), w.cfg.BatchSize)
	}
	if err := w.verifySafety612(ctx); err != nil {
		return err
	}
	seenStuck := make(map[string]struct{}, len(stuck))
	for _, claim := range stuck {
		// Iter2134: a fetched stuck batch remains ownership-sensitive while
		// its rows are validated, not only while they are logged.
		if err := w.verifySafety612(ctx); err != nil {
			return err
		}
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
// Iter2095: a terminal store call may return after the watcher has lost its
// exclusive lease. Recheck authority regardless of the write outcome, so
// callers never report a healthy cycle or mask a takeover with a generic
// persistence error. The durable store's own hash-bound CAS remains the
// definitive authorization for the write itself.
func (w *Watcher) confirmObserved642(ctx context.Context, id string, hash common.Hash, block, gas uint64) error {
	// Iter2118: a missing execution context is never valid ownership evidence.
	// Fail closed before store/RPC access instead of panicking on ctx.Err().
	if ctx == nil {
		return errors.New("watcher requires non-nil context")
	}

	// Iter2124: terminal helpers are also invoked directly by recovery tests.
	// Reject absent and typed-nil stores before a method dispatch; a typed-nil
	// interface can otherwise pass a receipt-bound assertion and panic.
	if w == nil || nilSenderDependency499(w.client) {
		return errors.New("watcher terminal transition requires a store")
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	if err := w.verifySafety612(ctx); err != nil {
		return err
	}
	// Iter2140: direct terminal calls must reject impossible identity and
	// SQLite counter values before dispatch, including legacy store adapters.
	if id == "" || hash == (common.Hash{}) || block > math.MaxInt64 || gas > math.MaxInt64 {
		return errors.New("watcher confirmation requires claim, nonzero hash and SQLite-range counters")
	}
	var err error
	if store, ok := w.client.(domain.ReceiptBoundWatcherStore642); ok {
		err = store.ConfirmObservedTransaction642(ctx, id, hash, block, gas)
	} else {
		if w.requireReceiptFence642 {
			return fmt.Errorf("watcher store lacks receipt-bound terminal transitions")
		}
		err = w.client.ConfirmTransaction(ctx, id, block, gas)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if guardErr := w.verifySafety612(ctx); guardErr != nil {
		return guardErr
	}
	return err
}
func (w *Watcher) failObserved642(ctx context.Context, id string, hash common.Hash, reason string) error {
	// Iter2118: a missing execution context is never valid ownership evidence.
	// Fail closed before store/RPC access instead of panicking on ctx.Err().
	if ctx == nil {
		return errors.New("watcher requires non-nil context")
	}

	// Iter2124: terminal helpers are also invoked directly by recovery tests.
	// Reject absent and typed-nil stores before a method dispatch; a typed-nil
	// interface can otherwise pass a receipt-bound assertion and panic.
	if w == nil || nilSenderDependency499(w.client) {
		return errors.New("watcher terminal transition requires a store")
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	if err := w.verifySafety612(ctx); err != nil {
		return err
	}
	// Iter2141: a reverted receipt also requires an unambiguous claim/hash
	// binding, independent of the backing store implementation.
	if id == "" || hash == (common.Hash{}) {
		return errors.New("watcher failure requires claim and nonzero hash")
	}
	var err error
	if store, ok := w.client.(domain.ReceiptBoundWatcherStore642); ok {
		err = store.FailObservedTransaction642(ctx, id, hash, reason)
	} else {
		if w.requireReceiptFence642 {
			return fmt.Errorf("watcher store lacks receipt-bound terminal transitions")
		}
		err = w.client.FailTransaction(ctx, id, reason)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if guardErr := w.verifySafety612(ctx); guardErr != nil {
		return guardErr
	}
	return err
}

// requireReceiptStore2074 verifies the production receipt-bound contract at
// startup and at direct polling entry, rather than only at terminal write time.
func (w *Watcher) requireReceiptStore2074() error {
	// Iter2129: the receipt-fence contract is an authority prerequisite,
	// not merely an interface assertion. Typed-nil implementations must
	// never be accepted as a usable receipt-bound store.
	if w == nil || nilSenderDependency499(w.client) {
		return errors.New("watcher receipt fence requires a store")
	}
	if w.requireReceiptFence642 {
		if _, ok := w.client.(domain.ReceiptBoundWatcherStore642); !ok {
			return fmt.Errorf("watcher store lacks receipt-bound terminal transitions")
		}
	}
	return nil
}

// RequireReceiptFence642 fails closed if a production store lacks the hash-bound API.
func (w *Watcher) RequireReceiptFence642() *Watcher {
	// Iter2145: a nil optional watcher must not panic during production
	// receipt-fence configuration. Run and direct entrypoints independently
	// reject the absent instance before any store/RPC activity.
	if w == nil {
		return nil
	}
	w.requireReceiptFence642 = true
	return w
}
