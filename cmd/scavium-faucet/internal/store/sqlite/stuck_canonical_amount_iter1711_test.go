package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter1711: a parsed big.Int loses the persisted representation. A corrupted
// unsigned reservation must block the entire recovery inventory, even if
// pagination would otherwise return only a healthy reservation.
func TestStuckSending1711RejectsNoncanonicalAmountGlobally(t *testing.T) {
	for _, raw := range []string{"001", "+1", " 1", "0", "-1", "not-an-amount"} {
		t.Run(raw, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"healthy-1711", "corrupt-1711"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusQueued
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending',updated_at=? WHERE id=?`, formatTime(time.Now().UTC().Add(-time.Hour)), id); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei=? WHERE id='corrupt-1711'`, raw); err != nil {
				t.Fatal(err)
			}
			got, err := s.ListStuckSending(ctx, 5*time.Minute, 1)
			if err == nil || len(got) != 0 {
				t.Fatalf("corrupt inventory accepted: %v %v", got, err)
			}
		})
	}
}

// Iter1712: canonical positive amounts remain recoverable; the strict
// persisted-text check must not reject legitimate very large token amounts.
func TestStuckSending1712AcceptsCanonicalLargeAmount(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("canonical-1712")
	c.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending',amount_wei=?,updated_at=? WHERE id=?`, "123456789012345678901234567890123456789", formatTime(time.Now().UTC().Add(-time.Hour)), c.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.ListStuckSending(ctx, 5*time.Minute, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].AmountWei.String() != "123456789012345678901234567890123456789" {
		t.Fatalf("canonical amount lost: %+v", got)
	}
}
