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
		// Iter3395: configuration invariants apply on every polling cycle,
		// including an empty journal. An empty inventory is not evidence that
		// a zero finality threshold or invalid network is safe for new sends.
		if cfg.ChainID <= 0 || cfg.MinConfirmations == 0 {
			return errors.New("worker recovery requires positive chain ID and confirmations")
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
		}
		// Iter3397: verify the live RPC network even with an empty journal.
		// Otherwise a switched endpoint can authorize the next reservation.
		liveChain, err := client.ChainID(ctx)
		// Iter3423: a cancelled RPC may report a transport error; preserve
		// cancellation semantics before treating its result as network drift.
		if cancelErr := ctx.Err(); cancelErr != nil {
			return cancelErr
		}
		if err != nil || liveChain == nil || !liveChain.IsInt64() || liveChain.Int64() != cfg.ChainID {
			return errors.New("worker RPC chain identity does not match configured network")
		}
		// Iter3401: an RPC client may return a successful chain identity after
		// cancelling the request. Do not invoke the reconciler on that context.
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := canonical(ctx); err != nil {
			return err
		}
		// Iter3399: callbacks may return nil despite cancellation. Never let a
		// cancelled recovery cycle authorize new reservations.
		if err := ctx.Err(); err != nil {
			return err
		}
		// Iter3398: the endpoint can be replaced while reconciliation is
		// running. A pre-callback check alone cannot authorize a subsequent
		// reservation; verify its network again after the callback returns.
		liveChain, err = client.ChainID(ctx)
		// Iter3424: the final network check has the same cancellation
		// priority as the first, including RPC errors after cancellation.
		if cancelErr := ctx.Err(); cancelErr != nil {
			return cancelErr
		}
		if err != nil || liveChain == nil || !liveChain.IsInt64() || liveChain.Int64() != cfg.ChainID {
			return errors.New("worker RPC chain identity changed during reconciliation")
		}
		// Iter3400: an RPC implementation may return a successful chain identity
		// even after the caller cancelled the cycle. Fail closed before inventory.
		if err := ctx.Err(); err != nil {
			return err
		}
		// A successful callback is not enough if a barrier or unresolved attempt
		// appeared during reconciliation. The worker must not reserve another nonce.
		if err := verifyLiveRecoveryInventory592(ctx, store); err != nil {
			return err
		}
		// Iter3402: inventory checks are not a cancellation barrier when a
		// database driver completes a query after context cancellation.
		return ctx.Err()
	}
}
