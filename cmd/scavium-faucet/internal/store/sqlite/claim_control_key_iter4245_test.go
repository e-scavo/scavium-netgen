package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaimControl4245RetryCancelDurable(t *testing.T) {
	for _, tc := range []struct {
		name    string
		retry   bool
		initial domain.ClaimStatus
	}{
		{"retry", true, domain.ClaimStatusFailed}, {"cancel", false, domain.ClaimStatusQueued},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			claim := testClaim("claim4245" + tc.name)
			claim.Status = tc.initial
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			call := func(id, key string) error { return s.AdminClaimControlWithAuditKey(ctx, tc.retry, id, "operator", key) }
			if err := call(claim.ID, "key4245"); err != nil {
				t.Fatal(err)
			}
			if err := call(claim.ID, "key4245"); err != nil {
				t.Fatalf("replay %v", err)
			}
			if err := call("other", "key4245"); !errors.Is(err, ErrClaimControlRequestKeyConflict) {
				t.Fatalf("key conflict %v", err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, claim.ID).Scan(&n); err != nil || n != 1 {
				t.Fatalf("audit %d %v", n, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at='2001-01-01T00:00:00Z' WHERE id=?`, claim.ID); err != nil {
				t.Fatal(err)
			}
			if err := call(claim.ID, "key4245"); !errors.Is(err, ErrClaimControlReplayStateConflict) {
				t.Fatalf("stale replay %v", err)
			}
		})
	}
}

func TestClaimControl4246LedgerFailureRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("claim4246")
	claim.Status = domain.ClaimStatusFailed
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail4246 BEFORE INSERT ON admin_claim_control_results BEGIN SELECT RAISE(ABORT,'ledger unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminClaimControlWithAuditKey(ctx, true, claim.ID, "operator", "key4246"); err == nil {
		t.Fatal("expected failure")
	}
	got, err := s.GetClaim(ctx, claim.ID)
	if err != nil || got.Status != domain.ClaimStatusFailed {
		t.Fatalf("rollback: %v %v", got.Status, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fail4246`); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminClaimControlWithAuditKey(ctx, true, claim.ID, "operator", "key4246"); err != nil {
		t.Fatal(err)
	}
}
