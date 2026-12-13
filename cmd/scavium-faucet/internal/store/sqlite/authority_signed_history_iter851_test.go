package sqlite

import (
	"context"
	"fmt"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Signed payout history is a permanent replay barrier, regardless of whether
// its reconciliation journal is still unresolved. Administrative state changes
// must not bypass the same protection enforced by worker dequeue.
func TestAdminSignedHistory851RejectsRetryAndCancellation(t *testing.T) {
	for _, operation := range []string{"retry", "cancel"} {
		for _, audited := range []bool{false, true} {
			for _, resolved := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/audited=%t/resolved=%t", operation, audited, resolved), func(t *testing.T) {
					s := openTempStore(t)
					defer s.Close()
					ctx := context.Background()
					claim := testClaim("signed-history-851")
					claim.Status = domain.ClaimStatusFailed
					claim.Reason = "worker error"
					if _, err := s.CreateClaim(ctx, claim); err != nil {
						t.Fatal(err)
					}
					var resolvedAt any
					_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts
                        (claim_id, tx_hash, signed_tx, nonce, sender_address, chain_id, prepared_at, resolved_at)
                        VALUES (?, ?, x'01', 1, ?, 31337, '2026-01-01T00:00:00Z', ?)`,
						claim.ID, "0x"+"1111111111111111111111111111111111111111111111111111111111111111",
						"0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266", resolvedAt)
					if err != nil {
						t.Fatal(err)
					}
					if resolved {
						if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-01-01T00:00:01Z", claim.ID); err != nil {
							t.Fatal(err)
						}
					}
					var changed bool
					if operation == "retry" {
						if audited {
							changed, err = s.AdminRetryClaimWithAudit(ctx, claim.ID, "admin-851")
						} else {
							changed, err = s.AdminRetryClaim(ctx, claim.ID)
						}
					} else {
						if audited {
							changed, err = s.AdminCancelClaimWithAudit(ctx, claim.ID, "admin-851")
						} else {
							changed, err = s.AdminCancelClaim(ctx, claim.ID, "cancelled by admin")
						}
					}
					if err != nil || changed {
						t.Fatalf("signed claim modified: changed=%v err=%v", changed, err)
					}
					got, err := s.GetClaim(ctx, claim.ID)
					if err != nil {
						t.Fatal(err)
					}
					if got.Status != claim.Status || got.Reason != claim.Reason {
						t.Fatalf("signed claim changed: status=%s reason=%q", got.Status, got.Reason)
					}
					var auditCount int
					if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target = ?`, claim.ID).Scan(&auditCount); err != nil {
						t.Fatal(err)
					}
					if auditCount != 0 {
						t.Fatalf("unexpected audit records: %d", auditCount)
					}
				})
			}
		}
	}
}
