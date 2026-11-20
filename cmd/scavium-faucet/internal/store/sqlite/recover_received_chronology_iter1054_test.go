package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestReceivedRecovery1054RejectsMalformedUpdateAtomic(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"valid-1054", "invalid-1054"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{"broken-time", "not-rfc3339"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id='invalid-1054'`, bad); err != nil {
			t.Fatal(err)
		}
		n, err := s.RecoverReceivedClaims(ctx, 1)
		if n != 0 || err == nil || !strings.Contains(err.Error(), "chronology") {
			t.Fatalf("bad=%q n=%d err=%v", bad, n, err)
		}
		c, err := s.GetClaim(ctx, "valid-1054")
		if err != nil || c.Status != domain.ClaimStatusReceived {
			t.Fatalf("partial recovery: %+v %v", c, err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=created_at WHERE id='invalid-1054'`); err != nil {
		t.Fatal(err)
	}
	n, err := s.RecoverReceivedClaims(ctx, 2)
	if n != 2 || err != nil {
		t.Fatalf("repair n=%d err=%v", n, err)
	}
}
