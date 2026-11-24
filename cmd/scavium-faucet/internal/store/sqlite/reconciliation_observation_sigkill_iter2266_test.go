package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter2266: a real SIGKILL with an uncommitted SQLite writer must neither
// persist a fabricated receipt nor permit its old fencing generation to
// append an RPC observation after the successor takes over.
func TestObservation2266SIGKILLTakeoverRejectsStaleObservation(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	assertPendingWithoutProof320(t, s, claim)
	var stale ReconciliationFence
	var expiry string
	if err := s.db.QueryRowContext(ctx, `SELECT generation,owner,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&stale.Generation, &stale.Owner, &expiry); err != nil {
		t.Fatal(err)
	}
	stale.ExpiresAt, err = time.Parse(time.RFC3339Nano, expiry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	winner, err := s.AcquireReconciliationFence(ctx, "observation2266-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, stale); err == nil {
		t.Fatal("stale generation recorded observation after SIGKILL")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("stale observation persisted: %d %v", count, err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *winner); err != nil {
		t.Fatalf("successor observation: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE fence_generation=? AND fence_owner=?`, winner.Generation, winner.Owner).Scan(&count); err != nil || count != 1 {
		t.Fatalf("successor observation count=%d err=%v", count, err)
	}
	assertPendingWithoutProof320(t, s, claim)
}

// Iter2267: after a real process kill and takeover, a trigger attempting to
// extend the winner's authority must fail closed and roll back its observation.
// Removing the trigger must permit a single legitimate diagnostic continuation.
func TestObservation2267SIGKILLTakeoverRejectsForgedLease(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	winner, err := s.AcquireReconciliationFence(ctx, "observation2267-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var original string
	if err := s.db.QueryRowContext(ctx, `SELECT expires_at FROM reconciliation_fence WHERE id=1`).Scan(&original); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER observation2267 AFTER INSERT ON reconciliation_observations BEGIN UPDATE reconciliation_fence SET expires_at='2099-01-01T00:00:00Z' WHERE id=1; END`); err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *winner); err == nil {
		t.Fatal("forged authority after SIGKILL accepted")
	}
	var persisted string
	if err := s.db.QueryRowContext(ctx, `SELECT expires_at FROM reconciliation_fence WHERE id=1`).Scan(&persisted); err != nil || persisted != original {
		t.Fatalf("authority not rolled back: %q %v", persisted, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("observation not rolled back: %d %v", count, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER observation2267`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *winner); err != nil {
		t.Fatalf("successor continuation: %v", err)
	}
	assertPendingWithoutProof320(t, s, claim)
}

// Iter2268: after SIGKILL and a successful successor observation, a stale
// generation cannot append evidence or mutate the durable successor record.
// Repeated diagnostics by the live generation remain independent, read-only
// evidence and must not resolve the pending signed payout.
func TestObservation2268SIGKILLStaleReplayPreservesSuccessorEvidence(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	var stale ReconciliationFence
	var expiry string
	if err := s.db.QueryRowContext(ctx, `SELECT generation,owner,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&stale.Generation, &stale.Owner, &expiry); err != nil {
		t.Fatal(err)
	}
	stale.ExpiresAt, err = time.Parse(time.RFC3339Nano, expiry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	winner, err := s.AcquireReconciliationFence(ctx, "observation2268-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *winner); err != nil {
		t.Fatal(err)
	}
	var original string
	if err := s.db.QueryRowContext(ctx, `SELECT observed_at FROM reconciliation_observations WHERE fence_generation=?`, winner.Generation).Scan(&original); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, stale); err == nil {
		t.Fatal("stale replay after successor evidence accepted")
	}
	var count int
	var retained string
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*),MIN(observed_at) FROM reconciliation_observations`).Scan(&count, &retained); err != nil || count != 1 || retained != original {
		t.Fatalf("successor evidence changed: count=%d timestamp=%q err=%v", count, retained, err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *winner); err != nil {
		t.Fatalf("live repeat: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("live evidence count=%d err=%v", count, err)
	}
	assertPendingWithoutProof320(t, s, claim)
}
