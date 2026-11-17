package sqlite

import (
	"context"
	"fmt"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A cancelled request must never be requeued by the generic retry endpoint.
// Rejected requests for unrelated reasons retain the established retry behavior.
func TestAdminRetry850DoesNotResurrectCancelledClaim(t *testing.T) {
	cases := []struct {
		name    string
		status  domain.ClaimStatus
		reason  string
		allowed bool
	}{
		{"cancelled", domain.ClaimStatusRejected, "cancelled by admin", false},
		{"cancelled-spaced", domain.ClaimStatusRejected, " cancelled by admin ", false},
		{"rejected-other", domain.ClaimStatusRejected, "rate limit", true},
		{"rejected-empty", domain.ClaimStatusRejected, "", true},
		{"failed", domain.ClaimStatusFailed, "worker error", true},
		{"confirmed", domain.ClaimStatusConfirmed, "", false},
		{"sent", domain.ClaimStatusSent, "", false},
	}
	for _, audited := range []bool{false, true} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("audited=%t/%s", audited, tc.name), func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				ctx := context.Background()
				claim := testClaim("retry-850")
				claim.Status = tc.status
				claim.Reason = tc.reason
				if _, err := s.CreateClaim(ctx, claim); err != nil {
					t.Fatal(err)
				}
				var changed bool
				var err error
				if audited {
					changed, err = s.AdminRetryClaimWithAudit(ctx, claim.ID, "admin-850")
				} else {
					changed, err = s.AdminRetryClaim(ctx, claim.ID)
				}
				if err != nil {
					t.Fatal(err)
				}
				if changed != tc.allowed {
					t.Fatalf("changed=%v want %v", changed, tc.allowed)
				}
				got, err := s.GetClaim(ctx, claim.ID)
				if err != nil {
					t.Fatal(err)
				}
				wantStatus := tc.status
				wantReason := tc.reason
				if tc.allowed {
					wantStatus = domain.ClaimStatusQueued
					wantReason = ""
				}
				if got.Status != wantStatus || got.Reason != wantReason {
					t.Fatalf("status/reason=%q/%q want %q/%q", got.Status, got.Reason, wantStatus, wantReason)
				}
				var n int
				if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='retry_claim'").Scan(&n); err != nil {
					t.Fatal(err)
				}
				wantAudit := 0
				if audited && tc.allowed {
					wantAudit = 1
				}
				if n != wantAudit {
					t.Fatalf("audit count=%d want %d", n, wantAudit)
				}
			})
		}
	}
}
