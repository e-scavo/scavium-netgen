package sqlite

import (
	"context"
	"testing"
)

// A legacy alert for a different tx must not silently swallow a new canonical
// discrepancy. The batch must fail without advancing the audit cursor.
func TestCanonical2966HistoricalAlertIdentityConflictRollsBack(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	item := CanonicalConfirmationAudit2937{ClaimID: id, TxHash: hash, Status: "missing_receipt"}
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{item}); err != nil {
		t.Fatal(err)
	}
	old := "0x0000000000000000000000000000000000000000000000000000000000000001"
	if _, err := s.db.ExecContext(ctx, `UPDATE canonical_confirmation_alerts_2940 SET tx_hash=? WHERE claim_id=?`, old, id); err != nil {
		t.Fatal(err)
	}
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{item}); err == nil {
		t.Fatal("silent conflict accepted")
	}
	var got string
	var observations int
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash,observations FROM canonical_confirmation_alerts_2940 WHERE claim_id=?`, id).Scan(&got, &observations); err != nil {
		t.Fatal(err)
	}
	if got != old || observations != 1 {
		t.Fatalf("conflicting alert mutated: %s %d", got, observations)
	}
}
