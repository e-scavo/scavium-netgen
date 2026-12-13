package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3259: renewal of the same durable generation while RPC is in flight
// must not be mistaken for a takeover. The original lease token remains
// bounded by its expiry; the renewed token may authorize the ACK.
// Iter3260: cancellation at either RPC boundary must not resolve the journal,
// even if the RPC implementation ignores the cancellation and returns a
// canonical receipt/header. A fresh operator may recover after restart.
func TestBroadcast3259RenewalAndCancellationDuringRPC(t *testing.T) {
	for _, scenario := range []string{"renew-receipt", "renew-header", "cancel-receipt", "cancel-header", "renew-stale-receipt"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			path := filepath.Join(t.TempDir(), "operator.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 3259)
			const id = "renew-cancel-3259"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 3259, sender, 31337); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
			lease, err := s.AcquireReconciliationFence(ctx, "operator-3259", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &takeoverReceiptRPC3256{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: receipt}}
			var renewed *ReconciliationFence
			var successor *ReconciliationFence
			callback := func() error {
				if scenario == "renew-stale-receipt" {
					if err := s.ReleaseReconciliationFence(ctx, *lease); err != nil {
						return err
					}
					var acquireErr error
					successor, acquireErr = s.AcquireReconciliationFence(ctx, "successor-stale-3261", time.Minute)
					if acquireErr != nil {
						return acquireErr
					}
					_, renewErr := s.RenewReconciliationFence(ctx, *lease, 2*time.Minute)
					if renewErr == nil {
						return errors.New("revoked lease renewed")
					}
					return nil
				}
				if scenario == "renew-receipt" || scenario == "renew-header" {
					var renewErr error
					renewed, renewErr = s.RenewReconciliationFence(ctx, *lease, 2*time.Minute)
					return renewErr
				}
				cancel()
				return nil
			}
			if scenario == "renew-receipt" || scenario == "cancel-receipt" || scenario == "renew-stale-receipt" {
				rpc.onReceipt = callback
			} else {
				rpc.onHeader = callback
			}
			result, reconcileErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *lease, 1)
			if !(rpc.called || rpc.headerCalled) {
				t.Fatal("RPC boundary callback was not exercised")
			}
			if scenario == "renew-stale-receipt" {
				if reconcileErr == nil || successor == nil {
					t.Fatalf("revoked renewal authorized ACK: %+v %v", result, reconcileErr)
				}
			} else if scenario == "cancel-receipt" || scenario == "cancel-header" {
				if !errors.Is(reconcileErr, context.Canceled) {
					t.Fatalf("cancelled batch result=%+v err=%v", result, reconcileErr)
				}
			} else if reconcileErr != nil || result.Resolved != 1 || renewed == nil || renewed.Generation != lease.Generation || renewed.Owner != lease.Owner || !renewed.ExpiresAt.After(lease.ExpiresAt) {
				t.Fatalf("same-generation renewal result=%+v err=%v renewed=%+v", result, reconcileErr, renewed)
			}
			verifyCtx := context.Background()
			var status string
			var pending, resolved int
			if err := s.db.QueryRowContext(verifyCtx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(verifyCtx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(verifyCtx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil {
				t.Fatal(err)
			}
			if rpc.sends != 0 {
				t.Fatalf("unexpected rebroadcast count %d", rpc.sends)
			}
			if scenario == "cancel-receipt" || scenario == "cancel-header" || scenario == "renew-stale-receipt" {
				if status != "sending" || pending != 1 || resolved != 0 {
					t.Fatalf("cancelled operation committed: %q %d %d", status, pending, resolved)
				}
				if scenario != "renew-stale-receipt" {
					if err := s.ReleaseReconciliationFence(verifyCtx, *lease); err != nil {
						t.Fatal(err)
					}
				}
				if err := s.Close(); err != nil {
					t.Fatal(err)
				}
				s, err = Open(path)
				if err != nil {
					t.Fatal(err)
				}
				if successor == nil {
					successor, err = s.AcquireReconciliationFence(verifyCtx, "successor-3259", time.Minute)
					if err != nil {
						t.Fatal(err)
					}
				}
				recovered, err := s.ReconcileConfirmedSignedTransactionsFenced(verifyCtx, rpc, 3, *successor, 1)
				if err != nil || recovered.Resolved != 1 {
					t.Fatalf("restart recovery=%+v err=%v", recovered, err)
				}
				if err := s.ReleaseReconciliationFence(verifyCtx, *successor); err != nil {
					t.Fatal(err)
				}
			} else {
				if status != "confirmed" || pending != 0 || resolved != 1 {
					t.Fatalf("renewal failed to ACK: %q %d %d", status, pending, resolved)
				}
				if err := s.ReleaseReconciliationFence(verifyCtx, *renewed); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
