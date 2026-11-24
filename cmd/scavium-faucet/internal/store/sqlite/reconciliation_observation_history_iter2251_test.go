package sqlite

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter2251: a successful +1 total-count delta must not hide the deletion
// of historical evidence followed by insertion of two forged observations.
func TestObservation2251PreservesHistoricalObservationIdentities(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "observation2251", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *fence); err != nil {
		t.Fatal(err)
	}
	var oldID int64
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM reconciliation_observations LIMIT 1`).Scan(&oldID); err != nil {
		t.Fatal(err)
	}
	// A trigger can delete the old row, then insert two replacements. The net
	// count is still +1, so the earlier cardinality check would accept it.
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER observation2251 AFTER INSERT ON reconciliation_observations WHEN NEW.id>`+strconv.FormatInt(oldID, 10)+` BEGIN
 DELETE FROM reconciliation_observations WHERE id=`+strconv.FormatInt(oldID, 10)+`;
 INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(NEW.claim_id,NEW.tx_hash,NEW.fence_generation,'forged-one',NEW.receipt_found,NEW.confirmed,NEW.reverted,NEW.observed_at);
 INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(NEW.claim_id,NEW.tx_hash,NEW.fence_generation,'forged-two',NEW.receipt_found,NEW.confirmed,NEW.reverted,NEW.observed_at);
 END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *fence); err == nil {
		t.Fatal("historical evidence replacement accepted")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE id=?`, oldID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("historical observation lost: %d %v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("rollback failed: %d %v", count, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER observation2251`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *fence); err != nil {
		t.Fatalf("legitimate successor observation failed: %v", err)
	}
}
