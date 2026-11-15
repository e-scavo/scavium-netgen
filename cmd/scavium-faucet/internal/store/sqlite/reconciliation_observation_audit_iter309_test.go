package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

func TestReconciliationObservationAudit309(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "audit-309", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
			t.Fatal(err)
		}
	}
	audit, err := s.AuditReconciliationObservations(ctx, id, 3)
	if err != nil || audit.Count != 3 || audit.LatestID <= 0 || audit.ReceiptSeen {
		t.Fatalf("audit=%+v err=%v", audit, err)
	}
	if _, err := s.AuditReconciliationObservations(ctx, id, 2); err == nil {
		t.Fatal("truncated audit accepted")
	}
	if _, err := s.AuditReconciliationObservations(ctx, id, 0); err == nil {
		t.Fatal("unbounded audit accepted")
	}
}

func TestReconciliationObservationAuditRejectsRegressedFence309(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "audit-309", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET fence_generation=2 WHERE id=(SELECT MIN(id) FROM reconciliation_observations WHERE claim_id=?)`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuditReconciliationObservations(ctx, id, 10); err == nil {
		t.Fatal("regressed generation accepted")
	}
}

// The helper used by the audit must retain a single snapshot across pages.
// A separate connection may append evidence after the first page; that new
// evidence belongs to a later snapshot and must not enter the ongoing audit.
func TestReconciliationObservationSnapshotAcrossPages310(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "snapshot-310", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	page, err := listReconciliationObservationsTx(ctx, tx, id, 0, 1)
	if err != nil || len(page) != 1 {
		t.Fatalf("first page=%+v err=%v", page, err)
	}
	// WAL allows this write while the read snapshot remains open.
	if _, err := s.db.ExecContext(ctx, `INSERT INTO reconciliation_observations (claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES (?,?,?,?,0,0,0,?)`, id, page[0].TxHash, page[0].FenceGeneration, "snapshot-310", time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	later, err := listReconciliationObservationsTx(ctx, tx, id, page[0].ID, 1)
	if err != nil || len(later) != 0 {
		t.Fatalf("snapshot leaked concurrent insert: %+v err=%v", later, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	visible, err := s.ListReconciliationObservations(ctx, id, page[0].ID, 1)
	if err != nil || len(visible) != 1 {
		t.Fatalf("new snapshot missed insert: %+v err=%v", visible, err)
	}
}

func TestReconciliationObservationAuditMultipage310(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "multipage-310", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListReconciliationObservations(ctx, id, 0, 1)
	if err != nil || len(page) != 1 {
		t.Fatalf("seed=%+v err=%v", page, err)
	}
	for i := 0; i < 100; i++ {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO reconciliation_observations (claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES (?,?,?,?,0,0,0,?)`, id, page[0].TxHash, page[0].FenceGeneration, "multipage-310", time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			t.Fatal(err)
		}
	}
	audit, err := s.AuditReconciliationObservations(ctx, id, 101)
	if err != nil || audit.Count != 101 {
		t.Fatalf("audit=%+v err=%v", audit, err)
	}
	if _, err := s.AuditReconciliationObservations(ctx, id, 100); err == nil {
		t.Fatal("accepted truncated multipage audit")
	}
}

// A fencing generation identifies one lease acquisition and therefore one owner.
// Historical RPC evidence must not silently combine different owners under it.
func TestReconciliationObservationAuditRejectsConflictingOwner311(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "owner-311", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
			t.Fatal(err)
		}
	}
	good, err := s.AuditReconciliationObservations(ctx, id, 2)
	if err != nil || good.Count != 2 || good.LatestFenceOwner != "owner-311" {
		t.Fatalf("baseline audit=%+v err=%v", good, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET fence_owner='other-311' WHERE id=(SELECT MAX(id) FROM reconciliation_observations WHERE claim_id=?)`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuditReconciliationObservations(ctx, id, 2); err == nil {
		t.Fatal("conflicting fence owner accepted")
	}
}

// A different owner is permitted when it owns a newer generation. The audit
// checks identity within each generation rather than requiring a global owner.
func TestReconciliationObservationAuditAllowsNewGenerationOwner311(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	first, err := s.AcquireReconciliationFence(ctx, "first-311", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *first); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *first); err != nil {
		t.Fatal(err)
	}
	second, err := s.AcquireReconciliationFence(ctx, "second-311", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *second); err != nil {
		t.Fatal(err)
	}
	audit, err := s.AuditReconciliationObservations(ctx, id, 2)
	if err != nil || audit.Count != 2 || audit.LatestFenceGeneration != second.Generation || audit.LatestFenceOwner != "second-311" {
		t.Fatalf("audit=%+v err=%v", audit, err)
	}
}
