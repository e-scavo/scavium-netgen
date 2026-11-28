package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Recovery must not promote a received claim whose last update predates its creation.
// A malformed row must abort the entire recovery transaction, including healthy peers.
func TestReceivedRecovery1665RejectsInvertedUpdateChronologyAtomically(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"healthy1665", "corrupt1665"} {
		claim := testClaim(id)
		claim.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at = ?, updated_at = ? WHERE id = ?`, formatTime(now), formatTime(now.Add(-time.Hour)), "corrupt1665")
	if err != nil {
		t.Fatal(err)
	}
	n, err := s.RecoverReceivedClaims(ctx, 10)
	if err == nil || !strings.Contains(err.Error(), "chronology") || n != 0 {
		t.Fatalf("inverted chronology must abort recovery: n=%d err=%v", n, err)
	}
	for _, id := range []string{"healthy1665", "corrupt1665"} {
		var status string
		if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != string(domain.ClaimStatusReceived) {
			t.Fatalf("%s mutated despite corrupt peer: %s", id, status)
		}
	}
}

// A future-created received row cannot be safely promoted: recovery would
// overwrite updated_at with the present, introducing an inverted chronology.
func TestReceivedRecovery1666RejectsFutureCreatedAt(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("future1666")
	c.Status = domain.ClaimStatusReceived
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	future := formatTime(time.Now().UTC().Add(24 * time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, future, future, c.ID); err != nil {
		t.Fatal(err)
	}
	n, err := s.RecoverReceivedClaims(ctx, 1)
	if err == nil || n != 0 {
		t.Fatalf("future chronology promoted: n=%d err=%v", n, err)
	}
	got, err := s.GetClaim(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusReceived {
		t.Fatalf("future claim changed: %s", got.Status)
	}
}

// A corrupt future row must block the entire batch even if a healthy row
// sorts before it; no partial promotion is permitted.
func TestReceivedRecovery1667FuturePeerRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"healthy1667", "future1667"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	future := formatTime(time.Now().UTC().Add(24 * time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, future, future, "future1667"); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RecoverReceivedClaims(ctx, 1); err == nil || n != 0 {
		t.Fatalf("partial recovery accepted corrupt peer: n=%d err=%v", n, err)
	}
	for _, id := range []string{"healthy1667", "future1667"} {
		got, err := s.GetClaim(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != domain.ClaimStatusReceived {
			t.Fatalf("partial promotion of %s: %s", id, got.Status)
		}
	}
}
