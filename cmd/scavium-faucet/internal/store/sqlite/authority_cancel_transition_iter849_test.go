package sqlite

import (
	"context"
	"fmt"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Administrative cancellation is a state transition, not a rewrite of terminal
// outcomes. Both entrypoints must use the same allowlist of cancellable states.
func TestAdminCancellation849StateTransitions(t *testing.T) {
	eligible := []domain.ClaimStatus{
		domain.ClaimStatusReceived, domain.ClaimStatusValidated,
		domain.ClaimStatusQueued, domain.ClaimStatusFailed,
		domain.ClaimStatusPaused,
	}
	ineligible := []domain.ClaimStatus{
		domain.ClaimStatusSending, domain.ClaimStatusSent,
		domain.ClaimStatusConfirmed, domain.ClaimStatusRejected,
	}
	for _, audited := range []bool{false, true} {
		for _, group := range []struct {
			name     string
			statuses []domain.ClaimStatus
			eligible bool
		}{
			{"eligible", eligible, true},
			{"ineligible", ineligible, false},
		} {
			for _, status := range group.statuses {
				t.Run(fmt.Sprintf("audited=%t/%s/%s", audited, group.name, status), func(t *testing.T) {
					s := openTempStore(t)
					defer s.Close()
					ctx := context.Background()
					claim := testClaim("cancel-849")
					claim.Status = status
					if _, err := s.CreateClaim(ctx, claim); err != nil {
						t.Fatal(err)
					}
					var changed bool
					var err error
					if audited {
						changed, err = s.AdminCancelClaimWithAudit(ctx, claim.ID, "admin-849")
					} else {
						changed, err = s.AdminCancelClaim(ctx, claim.ID, "cancelled by admin")
					}
					if err != nil {
						t.Fatal(err)
					}
					if changed != group.eligible {
						t.Fatalf("changed=%t, want %t", changed, group.eligible)
					}
					got, err := s.GetClaim(ctx, claim.ID)
					if err != nil {
						t.Fatal(err)
					}
					expected := status
					if group.eligible {
						expected = domain.ClaimStatusRejected
					}
					if got.Status != expected {
						t.Fatalf("status=%s, want %s", got.Status, expected)
					}
					var auditCount int
					if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action = 'cancel_claim'`).Scan(&auditCount); err != nil {
						t.Fatal(err)
					}
					expectedAudit := 0
					if audited && group.eligible {
						expectedAudit = 1
					}
					if auditCount != expectedAudit {
						t.Fatalf("audit=%d, want %d", auditCount, expectedAudit)
					}
					if group.eligible {
						if audited {
							changed, err = s.AdminCancelClaimWithAudit(ctx, claim.ID, "admin-849")
						} else {
							changed, err = s.AdminCancelClaim(ctx, claim.ID, "cancelled by admin")
						}
						if err != nil || changed {
							t.Fatalf("repeat cancel: changed=%t err=%v", changed, err)
						}
						if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action = 'cancel_claim'`).Scan(&auditCount); err != nil {
							t.Fatal(err)
						}
						if auditCount != expectedAudit {
							t.Fatalf("duplicate audit=%d, want %d", auditCount, expectedAudit)
						}
					}
				})
			}
		}
	}
}
