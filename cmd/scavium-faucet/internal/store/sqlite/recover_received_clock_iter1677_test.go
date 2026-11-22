package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter1677: one recovery batch is one logical transition instant. A slow
// multi-row recovery must not manufacture different timestamps per row.
func TestRecovery1677BatchUsesSingleTransitionInstant(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"clock1677a", "clock1677b"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	before := time.Now().UTC()
	n, err := s.RecoverReceivedClaims(ctx, 2)
	after := time.Now().UTC()
	if err != nil || n != 2 {
		t.Fatalf("recovery n=%d err=%v", n, err)
	}
	var first, second string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM requests WHERE id=?`, "clock1677a").Scan(&first); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM requests WHERE id=?`, "clock1677b").Scan(&second); err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("batch timestamps differ: %q != %q", first, second)
	}
	parsed, err := parseTime(first)
	if err != nil || parsed.Before(before) || parsed.After(after) {
		t.Fatalf("timestamp outside batch: %q err=%v", first, err)
	}
}
