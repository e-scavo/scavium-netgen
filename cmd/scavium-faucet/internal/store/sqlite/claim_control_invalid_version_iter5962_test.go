package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A damaged legacy row must never generate a receipt or a success audit whose
// version cannot be ordered. The operator can repair the row and retry safely.
func TestClaimControl5962InvalidVersionIsAtomicAndRecoverable(t *testing.T) {
	for _, retry := range []bool{false, true} {
		name := "cancel"
		status := domain.ClaimStatusQueued
		if retry {
			name = "retry"
			status = domain.ClaimStatusFailed
		}
		t.Run(name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			claim := testClaim("claim5962")
			claim.Status = status
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			var validVersion string
			if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM requests WHERE id=?`, claim.ID).Scan(&validVersion); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at='not-rfc3339' WHERE id=?`, claim.ID); err != nil {
				t.Fatal(err)
			}
			call := func() error { return s.AdminClaimControlWithAuditKey(ctx, retry, claim.ID, "operator", "key5962") }
			if err := call(); err == nil || !strings.Contains(err.Error(), "invalid prior claim version") {
				t.Fatalf("invalid version accepted: %v", err)
			}
			var receipts, audits int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_claim_control_results WHERE claim_id=?`, claim.ID).Scan(&receipts); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, claim.ID).Scan(&audits); err != nil {
				t.Fatal(err)
			}
			if receipts != 0 || audits != 0 {
				t.Fatalf("failed transition persisted receipts=%d audits=%d", receipts, audits)
			}
			var currentStatus string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim.ID).Scan(&currentStatus); err != nil {
				t.Fatal(err)
			}
			if currentStatus != string(status) {
				t.Fatalf("failed transition changed status: %s", currentStatus)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, validVersion, claim.ID); err != nil {
				t.Fatal(err)
			}
			if err := call(); err != nil {
				t.Fatalf("repaired row cannot transition: %v", err)
			}
			if err := call(); err != nil {
				t.Fatalf("valid replay after repair: %v", err)
			}
		})
	}
}
