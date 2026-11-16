package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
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
	fence, err := s.AcquireReconciliationFence(ctx, "worker-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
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

// The RPC inspector must never persist evidence after SQLite silently coerces
// corrupt physical storage types into the same Go values.
func TestFencedObservationRejectsNonCanonicalJournalStorage307(t *testing.T) {
	cases := []struct{ name, statement string }{
		{"claim-id", `UPDATE requests SET id=CAST(id AS BLOB) WHERE id=?`},
		{"status", `UPDATE requests SET status=CAST(status AS BLOB) WHERE id=?`},
		{"tx-hash", `UPDATE signed_transaction_attempts SET tx_hash=CAST(tx_hash AS BLOB) WHERE claim_id=?`},
		{"sender", `UPDATE signed_transaction_attempts SET sender_address=CAST(sender_address AS BLOB) WHERE claim_id=?`},
		{"prepared", `UPDATE signed_transaction_attempts SET prepared_at=CAST(prepared_at AS BLOB) WHERE claim_id=?`},
		{"updated", `UPDATE requests SET updated_at=CAST(updated_at AS BLOB) WHERE id=?`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "storage-307", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			// Mutate after the RPC inspector has already accepted its initial snapshot.
			rpc := &rpcMutator263{recoveryRPC235: &recoveryRPC235{receiptErr: ethereum.NotFound}}
			rpc.mutate = func() error { _, err := s.db.ExecContext(ctx, tc.statement, id); return err }
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *fence); err == nil {
				t.Fatal("accepted corrupt SQLite storage class")
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("persisted corrupt observation: count=%d err=%v", n, err)
			}
		})
	}
}

// The private recorder must return the identity of its own committed row,
// never an independently queried MAX(id) that another writer could supersede.
func TestFencedObservationReturnsOwnCommittedID315(t *testing.T) {
	s, claimID := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "own-row-315", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	_, first, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, claimID, 2, *fence)
	if err != nil || first <= 0 {
		t.Fatalf("first observation id=%d err=%v", first, err)
	}
	_, second, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, claimID, 2, *fence)
	if err != nil || second <= first {
		t.Fatalf("second observation id=%d first=%d err=%v", second, first, err)
	}
	var storedClaim string
	if err := s.db.QueryRowContext(ctx, `SELECT claim_id FROM reconciliation_observations WHERE id=?`, first).Scan(&storedClaim); err != nil || storedClaim != claimID {
		t.Fatalf("first observation row mismatch: %q %v", storedClaim, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT claim_id FROM reconciliation_observations WHERE id=?`, second).Scan(&storedClaim); err != nil || storedClaim != claimID {
		t.Fatalf("second observation row mismatch: %q %v", storedClaim, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claimID).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("observation changed payout: %q %v", status, err)
	}
}
