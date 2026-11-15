package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"testing"
	"time"
)

func TestFencedObservationPersistsWithoutPayoutMutation259(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "worker-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	report, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence)
	if err != nil || report == nil || report.Chain.ReceiptFound {
		t.Fatalf("observation: %+v %v", report, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=? AND fence_generation=? AND receipt_found=0`, id, fence.Generation).Scan(&count); err != nil || count != 1 {
		t.Fatalf("persisted count %d: %v", count, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("payout mutated: %s %v", status, err)
	}
}
func TestFencedObservationRejectsStaleLease260(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "worker-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err == nil {
		t.Fatal("accepted released fence")
	}
	var n int
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&n)
	if n != 0 {
		t.Fatal("recorded under stale fence")
	}
}
func TestFencedObservationRejectsExpiredLease261(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "worker-a", time.Nanosecond)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Millisecond)
	if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err == nil {
		t.Fatal("accepted expired fence")
	}
}

// rpcMutator263 injects a database mutation during the external RPC round trip.
// The observer must never persist an observation backed by the old snapshot.
type rpcMutator263 struct {
	*recoveryRPC235
	mutate func() error
}

func (r *rpcMutator263) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	if r.mutate != nil {
		fn := r.mutate
		r.mutate = nil
		if err := fn(); err != nil {
			return nil, err
		}
	}
	return r.recoveryRPC235.TransactionReceipt(ctx, hash)
}

func TestFencedObservationRejectsConcurrentJournalChange263(t *testing.T) {
	for _, tc := range []struct{ name, statement string }{
		{"updated-claim", `UPDATE requests SET updated_at='2026-12-01T00:00:00Z' WHERE id=?`},
		{"resolved-journal", `UPDATE signed_transaction_attempts SET resolved_at='2026-12-01T00:00:00Z' WHERE claim_id=?`},
		{"tampered-payload", `UPDATE signed_transaction_attempts SET signed_tx=x'010203' WHERE claim_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "worker-a", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &rpcMutator263{recoveryRPC235: &recoveryRPC235{receiptErr: ethereum.NotFound}}
			rpc.mutate = func() error { _, err := s.db.ExecContext(ctx, tc.statement, id); return err }
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *fence); err == nil {
				t.Fatal("accepted stale RPC evidence")
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("unexpected observations %d: %v", n, err)
			}
		})
	}
}

func TestFencedObservationRejectsLeaseRevokedDuringRPC264(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "worker-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &rpcMutator263{recoveryRPC235: &recoveryRPC235{receiptErr: ethereum.NotFound}}
	rpc.mutate = func() error { return s.ReleaseReconciliationFence(ctx, *fence) }
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *fence); err == nil {
		t.Fatal("accepted revoked lease")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected observations %d: %v", n, err)
	}
}

func TestFencedObservationRejectsReplacedGeneration265(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	old, err := s.AcquireReconciliationFence(ctx, "worker-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &rpcMutator263{recoveryRPC235: &recoveryRPC235{receiptErr: ethereum.NotFound}}
	rpc.mutate = func() error {
		if err := s.ReleaseReconciliationFence(ctx, *old); err != nil {
			return err
		}
		_, err := s.AcquireReconciliationFence(ctx, "worker-b", time.Minute)
		return err
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *old); err == nil {
		t.Fatal("accepted obsolete fencing generation")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected observations %d: %v", n, err)
	}
}
