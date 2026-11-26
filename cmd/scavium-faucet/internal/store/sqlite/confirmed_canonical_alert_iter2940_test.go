package sqlite

import (
	"context"
	"testing"
)

func TestCanonicalAlert2940DurableIdempotentAndNoPaymentMutation(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	item := CanonicalConfirmationAudit2937{ClaimID: id, TxHash: hash, Status: "missing_receipt"}
	for i := 0; i < 3; i++ {
		if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{item}); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := s.ListCanonicalAlerts2940(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Observations != 3 || rows[0].Status != "missing_receipt" {
		t.Fatalf("alerts=%+v", rows)
	}
	first := rows[0].FirstSeen
	item.Status = "orphaned_receipt"
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{item}); err != nil {
		t.Fatal(err)
	}
	rows, err = s.ListCanonicalAlerts2940(ctx, "", 10)
	if err != nil || len(rows) != 1 || rows[0].Status != "orphaned_receipt" || rows[0].Observations != 4 || rows[0].FirstSeen != first {
		t.Fatalf("alerts=%+v err=%v", rows, err)
	}
	item.Status = "rpc_unavailable"
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{item}); err != nil {
		t.Fatal(err)
	}
	rows, _ = s.ListCanonicalAlerts2940(ctx, "", 10)
	if rows[0].Observations != 4 {
		t.Fatal("rpc uncertainty changed alert")
	}
	item.Status = "changed_receipt"
	item.TxHash = "0x0000000000000000000000000000000000000000000000000000000000000001"
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{item}); err == nil {
		t.Fatal("forged proof accepted")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&count); err != nil || count != 1 {
		t.Fatalf("confirmation changed %d %v", count, err)
	}
}

func TestCanonicalAlert2941BatchRollbackAndPagination(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	valid := CanonicalConfirmationAudit2937{ClaimID: id, TxHash: hash, Status: "missing_receipt"}
	invalid := CanonicalConfirmationAudit2937{ClaimID: "not-present", TxHash: hash, Status: "changed_receipt"}
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{valid, invalid}); err == nil {
		t.Fatal("invalid batch accepted")
	}
	alerts, err := s.ListCanonicalAlerts2940(ctx, "", 10)
	if err == nil && len(alerts) != 0 {
		t.Fatalf("partial batch committed: %+v", alerts)
	}
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{valid}); err != nil {
		t.Fatal(err)
	}
	alerts, err = s.ListCanonicalAlerts2940(ctx, id, 10)
	if err != nil || len(alerts) != 0 {
		t.Fatalf("pagination after id: %+v %v", alerts, err)
	}
	alerts, err = s.ListCanonicalAlerts2940(ctx, "", 1)
	if err != nil || len(alerts) != 1 {
		t.Fatalf("pagination: %+v %v", alerts, err)
	}
}
