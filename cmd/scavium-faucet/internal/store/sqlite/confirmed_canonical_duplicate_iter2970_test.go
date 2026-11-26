package sqlite

import (
	"context"
	"testing"
)

// Duplicate RPC observations must not inflate counters or create contradictory
// resolve/reopen transitions within one atomic page.
func TestCanonical2970DuplicatePageRollsBack(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	a := CanonicalConfirmationAudit2937{ClaimID: id, TxHash: hash, Status: "missing_receipt"}
	b := a
	b.Status = "canonical"
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{a, b}); err == nil {
		t.Fatal("duplicate accepted")
	}
	var tables int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name='canonical_confirmation_alerts_2940'`).Scan(&tables); err != nil || tables != 0 {
		t.Fatalf("partial schema write: %d %v", tables, err)
	}
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{a}); err != nil {
		t.Fatal(err)
	}
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{a, a}); err == nil {
		t.Fatal("duplicate retry accepted")
	}
	rows, err := s.ListCanonicalAlerts2940(ctx, "", 10)
	if err != nil || len(rows) != 1 || rows[0].Observations != 1 {
		t.Fatalf("counter changed: %+v %v", rows, err)
	}
}
