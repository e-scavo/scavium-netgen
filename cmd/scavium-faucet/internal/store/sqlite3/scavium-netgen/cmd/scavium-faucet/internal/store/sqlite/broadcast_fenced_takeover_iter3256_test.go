package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3256: the operator may lose its lease while waiting for an RPC receipt.
// A successor's valid generation must never authorize the predecessor's ACK.
type takeoverReceiptRPC3256 struct {
	*reconciliationRPC86
	onReceipt    func() error
	onHeader     func() error
	called       bool
	headerCalled bool
}

func (r *takeoverReceiptRPC3256) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	if r.onReceipt != nil && !r.called {
		r.called = true
		if err := r.onReceipt(); err != nil {
			return nil, err
		}
	}
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}

// Iter3257: losing the lease while fetching the canonical header is just as
// unsafe as losing it while fetching the receipt. Both RPC boundaries must
// reject a stale operator without writing an ACK.
func (r *takeoverReceiptRPC3256) HeaderByNumber(ctx context.Context, number *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	if r.onHeader != nil && !r.headerCalled {
		r.headerCalled = true
		if err := r.onHeader(); err != nil {
			return nil, err
		}
	}
	return r.reconciliationRPC86.HeaderByNumber(ctx, number)
}

func TestBroadcast3256FencedOperatorTakeoverDuringReceipt(t *testing.T) {
	for _, boundary := range []string{"receipt", "header"} {
		t.Run(boundary, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "operator-takeover.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 3256)
			const id = "operator-takeover-3256"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 3256, sender, 31337); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
			first, err := s.AcquireReconciliationFence(ctx, "operator-3256", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			var successor *ReconciliationFence
			rpc := &takeoverReceiptRPC3256{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: receipt}}
			takeover := func() error {
				if err := s.ReleaseReconciliationFence(ctx, *first); err != nil {
					return err
				}
				successor, err = s.AcquireReconciliationFence(ctx, "successor-3256", time.Minute)
				return err
			}
			if boundary == "receipt" {
				rpc.onReceipt = takeover
			} else {
				rpc.onHeader = takeover
			}
			result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *first, 1)
			if err == nil {
				t.Fatalf("revoked operator committed: %+v", result)
			}
			if !(rpc.called || rpc.headerCalled) || successor == nil {
				t.Fatalf("receipt takeover not exercised: called=%v successor=%v err=%v", rpc.called, successor, err)
			}
			var status string
			var pending, resolved int
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil {
				t.Fatal(err)
			}
			if status != "sending" || pending != 1 || resolved != 0 || rpc.sends != 0 {
				t.Fatalf("revoked authority changed payout: status=%q pending=%d resolved=%d sends=%d", status, pending, resolved, rpc.sends)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *first, 1); err == nil {
				t.Fatal("old generation revived after restart")
			}
			recovered, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *successor, 1)
			if err != nil || recovered.Resolved != 1 {
				t.Fatalf("successor recovery %+v %v", recovered, err)
			}
			if err := s.ReleaseReconciliationFence(ctx, *successor); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
				t.Fatalf("successor ACK %q %v", status, err)
			}
			if rpc.sends != 0 {
				t.Fatalf("unexpected rebroadcasts %d", rpc.sends)
			}

		})
	}
}
