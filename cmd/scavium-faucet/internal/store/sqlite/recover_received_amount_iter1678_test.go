package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter1678/1680: recovery must not turn a corrupt or noncanonical amount into an eligible payout.
// Validate the entire received inventory before promoting any row.
func TestRecovery1678RejectsInvalidAmountAtomically(t *testing.T) {
	for _, amount := range []string{"0", "-1", "garbage", "001", "+1", " 1"} {
		t.Run(amount, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"valid1678", "corrupt1678"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusReceived
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei=? WHERE id=?`, amount, "corrupt1678"); err != nil {
				t.Fatal(err)
			}
			n, err := s.RecoverReceivedClaims(ctx, 1)
			if err == nil || !strings.Contains(err.Error(), "amount") || n != 0 {
				t.Fatalf("invalid amount promoted: n=%d err=%v", n, err)
			}
			for _, id := range []string{"valid1678", "corrupt1678"} {
				var status string
				if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
					t.Fatal(err)
				}
				if status != string(domain.ClaimStatusReceived) {
					t.Fatalf("%s mutated to %s", id, status)
				}
			}
		})
	}
}
