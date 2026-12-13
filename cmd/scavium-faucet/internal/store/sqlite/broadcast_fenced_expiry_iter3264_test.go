package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3264: expiration while RPC is in flight must not authorize an ACK.
// A successor can take over only after the expired lease has been rejected.
// Both RPC boundaries are exercised and the pending journal must survive a restart.
func TestBroadcast3264ExpiredFenceDuringRPC(t *testing.T) {
	for _, boundary := range []string{"receipt", "header"} {
		t.Run(boundary, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "expired-fence.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 3264)
			const id = "expired-fence-3264"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 3264, sender, 31337); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
			lease, err := s.AcquireReconciliationFence(ctx, "expiring-3264", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &takeoverReceiptRPC3256{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: receipt}}
			// Expire the current lease at the RPC boundary, not before preflight.
			expire := func() error {
				_, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1 AND generation=?`, "2020-01-01T00:00:00Z", lease.Generation)
				return err
			}
			if boundary == "receipt" {
				rpc.onReceipt = expire
			} else {
				rpc.onHeader = expire
			}
			result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *lease, 1)
			if err == nil {
				t.Fatalf("expired lease confirmed claim: %+v", result)
			}
			if !(rpc.called || rpc.headerCalled) {
				t.Fatal("RPC boundary not exercised")
			}
			var status string
			var pending int
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if status != "sending" || pending != 1 || rpc.sends != 0 {
				t.Fatalf("expired lease mutated claim: %q %d sends=%d", status, pending, rpc.sends)
			}
			// Iter3265: an expired generation must not be renewable, even
			// when its original owner still possesses the old token.
			if _, renewErr := s.RenewReconciliationFence(ctx, *lease, 2*time.Minute); renewErr == nil {
				t.Fatal("expired generation renewed")
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *lease, 1); err == nil {
				t.Fatal("expired lease revived after restart")
			}
			successor, err := s.AcquireReconciliationFence(ctx, "successor-expiry-3264", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			recovered, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *successor, 1)
			if err != nil || recovered.Resolved != 1 {
				t.Fatalf("successor recovery %+v %v", recovered, err)
			}
			if err := s.ReleaseReconciliationFence(ctx, *successor); err != nil {
				t.Fatal(err)
			}
		})
	}
}
