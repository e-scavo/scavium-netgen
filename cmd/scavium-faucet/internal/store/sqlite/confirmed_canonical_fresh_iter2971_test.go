package sqlite

import (
	"context"
	"testing"
)

func TestCanonical2971FreshDatabaseReadEmptyThenWrite(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	alerts, err := s.ListCanonicalAlerts2940(ctx, "", 20)
	if err != nil || len(alerts) != 0 {
		t.Fatalf("fresh alerts: %+v %v", alerts, err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{{ClaimID: id, TxHash: hash, Status: "missing_receipt"}}); err != nil {
		t.Fatal(err)
	}
	alerts, err = s.ListCanonicalAlerts2940(ctx, "", 20)
	if err != nil || len(alerts) != 1 || alerts[0].ClaimID != id {
		t.Fatalf("after write: %+v %v", alerts, err)
	}
}
