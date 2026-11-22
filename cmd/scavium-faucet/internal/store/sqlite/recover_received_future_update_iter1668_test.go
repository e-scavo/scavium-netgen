package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
	"time"
)

// Recovery must not silently move the last-update timestamp backwards.
func TestReceivedRecovery1668RejectsFutureUpdatedAt(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("future-update1668")
	c.Status = domain.ClaimStatusReceived
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	future := formatTime(time.Now().UTC().Add(24 * time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, future, c.ID); err != nil {
		t.Fatal(err)
	}
	n, err := s.RecoverReceivedClaims(ctx, 1)
	if err == nil || !strings.Contains(err.Error(), "chronology") || n != 0 {
		t.Fatalf("future update accepted: n=%d err=%v", n, err)
	}
	got, err := s.GetClaim(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusReceived {
		t.Fatalf("unexpected promotion: %s", got.Status)
	}
}

// A future last-update on one row must not allow a partial batch promotion.
func TestReceivedRecovery1669FutureUpdateBlocksHealthyPeer(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"healthy1669", "future1669"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	future := formatTime(time.Now().UTC().Add(2 * time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id='future1669'`, future); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RecoverReceivedClaims(ctx, 1); n != 0 || err == nil {
		t.Fatalf("expected atomic rejection: n=%d err=%v", n, err)
	}
	for _, id := range []string{"healthy1669", "future1669"} {
		got, err := s.GetClaim(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != domain.ClaimStatusReceived {
			t.Fatalf("partial promotion %s: %s", id, got.Status)
		}
	}
}
