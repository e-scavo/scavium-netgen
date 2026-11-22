package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter1681: a legacy queue must not interpret noncanonical persisted amounts as
// authorization to pay, even if another queued claim would be selected first.
func TestDequeue1681RejectsNoncanonicalAmountsAtomically(t *testing.T) {
	for _, amount := range []string{"001", "+1", " 1", "1 ", "-1", "0"} {
		t.Run(amount, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"ready1681", "corrupt1681"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusQueued
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei=? WHERE id=?`, amount, "corrupt1681"); err != nil {
				t.Fatal(err)
			}
			claims, err := s.DequeueBatch(ctx, 1)
			if err == nil || !strings.Contains(err.Error(), "amount") || len(claims) != 0 {
				t.Fatalf("invalid amount %q: claims=%v err=%v", amount, claims, err)
			}
			for _, id := range []string{"ready1681", "corrupt1681"} {
				var status string
				if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
					t.Fatal(err)
				}
				if status != string(domain.ClaimStatusQueued) {
					t.Fatalf("%s changed to %s", id, status)
				}
			}
		})
	}
}
