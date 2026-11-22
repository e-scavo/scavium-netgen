package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
	"time"
)

// Iter1683: direct Enqueue must not bypass the chronology gate enforced by
// RecoverReceivedClaims. The invalid row must remain received.
func TestEnqueue1683RejectsFutureReceivedChronology(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("future-enqueue-1683")
	c.Status = domain.ClaimStatusReceived
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	future := formatTime(time.Now().UTC().Add(24 * time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, future, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Enqueue(ctx, c.ID); err == nil || !strings.Contains(err.Error(), "chronology") {
		t.Fatalf("expected chronology rejection: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, c.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.ClaimStatusReceived) {
		t.Fatalf("mutated invalid claim to %s", status)
	}
}

// Iter1684: the direct enqueue lane must reject corrupt payout evidence
// without changing the row, while leaving normal received admission intact.
func TestEnqueue1684RejectsCorruptReceivedEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, sql string
		value     any
	}{
		{"zero_amount", "amount_wei", "0"},
		{"noncanonical_amount", "amount_wei", "001"},
		{"negative_retry", "retry_count", -1},
		{"blank_identity", "id", " bad "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("enqueue-corrupt-1684")
			c.Status = domain.ClaimStatusReceived
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.sql+"=? WHERE id=?", tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			id := c.ID
			if tc.sql == "id" {
				id = " bad "
			}
			if err := s.Enqueue(ctx, id); err == nil {
				t.Fatal("corrupt evidence accepted")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != string(domain.ClaimStatusReceived) {
				t.Fatalf("unexpected status %s", status)
			}
		})
	}
	t.Run("valid", func(t *testing.T) {
		s := openTempStore(t)
		defer s.Close()
		ctx := context.Background()
		c := testClaim("enqueue-valid-1684")
		c.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if err := s.Enqueue(ctx, c.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.Enqueue(ctx, c.ID); err != nil {
			t.Fatalf("idempotent replay: %v", err)
		}
	})
}
