package sqlite

import (
	"context"
	"testing"
)

func TestCanonicalResolution2955ReopenAndSummary2956(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	observation := CanonicalConfirmationAudit2937{ClaimID: id, TxHash: hash, Status: "missing_receipt"}
	check := func(active, resolved int64, seen int64) {
		t.Helper()
		sum, err := s.CanonicalAlertSummary2956(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if sum.Active != active || sum.Resolved != resolved || sum.Total != 1 {
			t.Fatalf("summary=%+v", sum)
		}
		alerts, err := s.ListCanonicalAlerts2940(ctx, "", 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(alerts) != 1 || alerts[0].Observations != seen || (alerts[0].ResolvedAt != "") != (resolved == 1) {
			t.Fatalf("alerts=%+v", alerts)
		}
	}
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{observation}); err != nil {
		t.Fatal(err)
	}
	check(1, 0, 1)
	observation.Status = "canonical"
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{observation}); err != nil {
		t.Fatal(err)
	}
	check(0, 1, 1)
	rows, err := s.ListCanonicalAlerts2940(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	firstResolved := rows[0].ResolvedAt
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{observation}); err != nil {
		t.Fatal(err)
	}
	rows, err = s.ListCanonicalAlerts2940(ctx, "", 10)
	if err != nil || rows[0].ResolvedAt != firstResolved {
		t.Fatalf("resolution timestamp changed: %+v %v", rows, err)
	}
	observation.Status = "rpc_unavailable"
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{observation}); err != nil {
		t.Fatal(err)
	}
	check(0, 1, 1)
	observation.Status = "orphaned_receipt"
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{observation}); err != nil {
		t.Fatal(err)
	}
	check(1, 0, 2)
}
func TestCanonicalResolution2955RollbackOnForgedProof(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	alert := CanonicalConfirmationAudit2937{ClaimID: id, TxHash: hash, Status: "missing_receipt"}
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{alert}); err != nil {
		t.Fatal(err)
	}
	valid := alert
	valid.Status = "canonical"
	invalid := valid
	invalid.TxHash = "0x0000000000000000000000000000000000000000000000000000000000000001"
	if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{valid, invalid}); err == nil {
		t.Fatal("forged resolution accepted")
	}
	sum, err := s.CanonicalAlertSummary2956(ctx)
	if err != nil || sum.Active != 1 || sum.Resolved != 0 {
		t.Fatalf("partial resolution committed: %+v %v", sum, err)
	}
}
