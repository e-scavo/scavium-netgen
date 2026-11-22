package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter1679: a negative durable retry count must not be promoted to the payout lane.
func TestRecovery1679RejectsNegativeRetryCountAtomically(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"valid1679", "corrupt1679"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET retry_count=-1 WHERE id=?`, "corrupt1679"); err != nil {
		t.Fatal(err)
	}
	n, err := s.RecoverReceivedClaims(ctx, 1)
	if err == nil || !strings.Contains(err.Error(), "retry") || n != 0 {
		t.Fatalf("negative retry count promoted: n=%d err=%v", n, err)
	}
	for _, id := range []string{"valid1679", "corrupt1679"} {
		var status string
		if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != string(domain.ClaimStatusReceived) {
			t.Fatalf("%s mutated to %s", id, status)
		}
	}
}
