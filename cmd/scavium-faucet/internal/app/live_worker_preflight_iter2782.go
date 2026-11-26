package app

import (
	"context"
	"errors"
	"fmt"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// liveWorkerRecoveryPreflight2782 extends the canonical fenced reconciliation
// callback with the same signed-network and RPC-barrier invariants enforced at
// startup. A process can acquire new uncertain evidence after startup; checking
// only once at boot would permit later polling cycles to miss that evidence.
// No failure in this wrapper authorizes rebroadcast or deletes durable state.
func liveWorkerRecoveryPreflight2782(cfg config.Config, store *sqlite.Store, client chain.ChainClient, canonical func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		if ctx == nil {
			return errors.New("worker recovery requires context")
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if store == nil || canonical == nil || !liveRecoveryClientAvailable550(client) {
			return errors.New("worker recovery requires store, RPC and reconciler")
		}
		stranded, err := store.HasDurableBroadcastBarrier2770(ctx)
		if err != nil {
			return fmt.Errorf("worker RPC barrier inventory: %w", err)
		}
		if stranded {
			// Iter2787: a marker can survive an interrupted RPC after startup,
			// while the service remains running. Use exactly the same strict,
			// canonical recovery and fenced reconciliation as the startup path.
			// Never clear the marker, ACK, or rebroadcast from this wrapper.
			// A failure leaves the durable marker untouched and stops the batch.
			if err := liveStartupRecovery475(ctx, cfg, store, client); err != nil {
				return fmt.Errorf("worker RPC barrier remains unresolved: %w", err)
			}
			// Startup recovery already ran the canonical reconciler and checked
			// the complete inventory. Do not invoke the callback a second time.
			return verifyLiveRecoveryInventory592(ctx, store)
		}
		pending, err := store.UnresolvedSignedTransactionCount(ctx)
		if err != nil {
			return fmt.Errorf("worker signed journal inventory: %w", err)
		}
		if pending > 0 {
			if err := store.VerifyUnresolvedSignedJournalNetwork2780(ctx, cfg.ChainID); err != nil {
				return fmt.Errorf("worker signed journal network preflight: %w", err)
			}
			liveChain, err := client.ChainID(ctx)
			if err != nil || liveChain == nil || !liveChain.IsInt64() || liveChain.Int64() != cfg.ChainID {
				return errors.New("worker signed journal RPC chain identity does not match configured network")
			}
		}
		if err := canonical(ctx); err != nil {
			return err
		}
		// A successful callback is not enough if a barrier or unresolved attempt
		// appeared during reconciliation. The worker must not reserve another nonce.
		return verifyLiveRecoveryInventory592(ctx, store)
	}
}
