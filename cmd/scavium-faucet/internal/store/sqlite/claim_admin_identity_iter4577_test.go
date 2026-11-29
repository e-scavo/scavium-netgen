package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestClaim4577AdminControlCanonicalIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("claim-identity-4577")
	c.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	bad := " " + c.ID + " "
	operations := []struct {
		name string
		fn   func(string) error
	}{
		{"retry", func(id string) error { _, err := s.AdminRetryClaim(ctx, id); return err }},
		{"cancel", func(id string) error { _, err := s.AdminCancelClaim(ctx, id, ""); return err }},
		{"retry-audit", func(id string) error { _, err := s.AdminRetryClaimWithAudit(ctx, id, "operator"); return err }},
		{"cancel-audit", func(id string) error { _, err := s.AdminCancelClaimWithAudit(ctx, id, "operator"); return err }},
		{"retry-key", func(id string) error {
			return s.AdminClaimControlWithAuditKey(ctx, true, id, "operator", "key-4577-retry")
		}},
		{"cancel-key", func(id string) error {
			return s.AdminClaimControlWithAuditKey(ctx, false, id, "operator", "key-4577-cancel")
		}},
		{"lookup", func(id string) error { _, err := s.GetClaim(ctx, id); return err }},
		{"reject", func(id string) error {
			_, err := s.UpdateClaimStatus(ctx, id, domain.ClaimStatusRejected, "")
			return err
		}},
	}
	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			if err := op.fn(bad); err == nil {
				t.Fatal("accepted noncanonical claim id")
			}
		})
	}
	got, err := s.GetClaim(ctx, c.ID)
	if err != nil || got.Status != domain.ClaimStatusQueued {
		t.Fatalf("changed claim: %+v %v", got, err)
	}
	var audits, receipts int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=?", c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_claim_control_results WHERE claim_id=?", c.ID).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if audits != 0 || receipts != 0 {
		t.Fatalf("unexpected audit=%d receipt=%d", audits, receipts)
	}
	changed, err := s.AdminCancelClaimWithAudit(ctx, c.ID, "operator")
	if err != nil || !changed {
		t.Fatalf("valid cancel: %v %v", changed, err)
	}
}
