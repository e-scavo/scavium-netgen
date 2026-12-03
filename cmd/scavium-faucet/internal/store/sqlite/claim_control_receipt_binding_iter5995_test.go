package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A forged receipt timestamp with a matching forged audit timestamp cannot
// disassociate a claim-control receipt from the original row version.
func TestClaimControl5995ReplayRejectsDisplacedReceiptAudit(t *testing.T) {
	for _, retry := range []bool{false, true} {
		t.Run(map[bool]string{true: "retry", false: "cancel"}[retry], func(t *testing.T) {
			s := openTempStore(t)
			ctx := context.Background()
			claim := testClaim("claim5995")
			if retry {
				claim.Status = domain.ClaimStatusFailed
			}
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			call := func() error { return s.AdminClaimControlWithAuditKey(ctx, retry, claim.ID, "operator", "key5995") }
			if err := call(); err != nil {
				t.Fatal(err)
			}
			if err := call(); err != nil {
				t.Fatalf("baseline replay: %v", err)
			}
			action := "cancel_claim"
			if retry {
				action = "retry_claim"
			}
			// Emulate an imported/damaged database with the immutability trigger missing.
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER admin_claim_control_receipt_no_update`); err != nil {
				t.Fatal(err)
			}
			at := "2027-01-03T13:00:00Z"
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_claim_control_results SET created_at=? WHERE actor='operator' AND request_key='key5995'`, at); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET created_at=? WHERE action=? AND actor='operator' AND target=?`, at, action, claim.ID); err != nil {
				t.Fatal(err)
			}
			if err := call(); !errors.Is(err, ErrClaimControlReplayStateConflict) {
				t.Fatalf("forged receipt+audit chronology accepted: %v", err)
			}
		})
	}
}

// Historic pre-072 receipts lack a snapshot, but operation/status/chronology
// are still independent durable proof fields and must be checked on replay.
func TestClaimControl5996LegacyReplayRejectsForgedStatusAndCreation(t *testing.T) {
	for _, retry := range []bool{false, true} {
		for _, drift := range []string{"status", "created_at"} {
			t.Run(map[bool]string{true: "retry", false: "cancel"}[retry]+"/"+drift, func(t *testing.T) {
				s := openTempStore(t)
				ctx := context.Background()
				claim := testClaim("claim5996")
				if retry {
					claim.Status = domain.ClaimStatusFailed
				}
				if _, err := s.CreateClaim(ctx, claim); err != nil {
					t.Fatal(err)
				}
				call := func() error { return s.AdminClaimControlWithAuditKey(ctx, retry, claim.ID, "operator", "key5996") }
				if err := call(); err != nil {
					t.Fatal(err)
				}
				if err := call(); err != nil {
					t.Fatalf("baseline replay: %v", err)
				}
				if _, err := s.db.ExecContext(ctx, `DROP TRIGGER admin_claim_control_receipt_no_update`); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, `UPDATE admin_claim_control_results SET claim_snapshot_sha256='' WHERE actor='operator' AND request_key='key5996'`); err != nil {
					t.Fatal(err)
				}
				switch drift {
				case "status":
					if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='validated' WHERE id=?`, claim.ID); err != nil {
						t.Fatal(err)
					}
					if _, err := s.db.ExecContext(ctx, `UPDATE admin_claim_control_results SET result_status='validated' WHERE actor='operator' AND request_key='key5996'`); err != nil {
						t.Fatal(err)
					}
				case "created_at":
					if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at='2035-01-01T00:00:00Z' WHERE id=?`, claim.ID); err != nil {
						t.Fatal(err)
					}
				}
				if err := call(); !errors.Is(err, ErrClaimControlReplayStateConflict) {
					t.Fatalf("forged legacy %s accepted: %v", drift, err)
				}
			})
		}
	}
}
