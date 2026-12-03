package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaimControl5950TimestampMustAdvancePastPriorVersion(t *testing.T) {
	for _, retry := range []bool{false, true} {
		t.Run(map[bool]string{true: "retry", false: "cancel"}[retry], func(t *testing.T) {
			s := openTempStore(t)
			ctx := context.Background()
			claim := testClaim("claim5950")
			if retry {
				claim.Status = domain.ClaimStatusFailed
			} else {
				claim.Status = domain.ClaimStatusQueued
			}
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			prior := time.Date(2031, 3, 7, 12, 0, 0, 987654321, time.UTC)
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, formatTime(prior), claim.ID); err != nil {
				t.Fatal(err)
			}
			if err := s.AdminClaimControlWithAuditKey(ctx, retry, claim.ID, "operator", "key5950"); err != nil {
				t.Fatal(err)
			}
			var updated string
			if err := s.db.QueryRowContext(ctx, "SELECT updated_at FROM requests WHERE id=?", claim.ID).Scan(&updated); err != nil {
				t.Fatal(err)
			}
			after, err := parseTime(updated)
			if err != nil {
				t.Fatal(err)
			}
			if !after.After(prior) {
				t.Fatalf("chronology regressed %s <= %s", updated, formatTime(prior))
			}
			if err := s.AdminClaimControlWithAuditKey(ctx, retry, claim.ID, "operator", "key5950"); err != nil {
				t.Fatalf("replay after monotonic update: %v", err)
			}
		})
	}
}
