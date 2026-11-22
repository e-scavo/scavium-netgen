package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter1685: a corrupt sending reservation must not be laundered into a
// queueable claim by the unsigned-release path. The failure is atomic.
func TestRelease1685RejectsCorruptSendingEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		value       any
	}{
		{"future_update", "updated_at", formatTime(time.Now().UTC().Add(24 * time.Hour))},
		{"future_creation", "created_at", formatTime(time.Now().UTC().Add(24 * time.Hour))},
		{"invalid_update", "updated_at", "invalid-timestamp"},
		{"inverted_update", "updated_at", "2000-01-01T00:00:00Z"},
		{"zero_amount", "amount_wei", "0"},
		{"noncanonical_amount", "amount_wei", "001"},
		{"negative_retry", "retry_count", -1},
		{"blank_identity", "id", " bad "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("release-corrupt-1685")
			c.Status = domain.ClaimStatusSending
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.field+"=? WHERE id=?", tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			id := c.ID
			if tc.field == "id" {
				id = " bad "
			}
			if err := s.ReleaseUnsentClaim(ctx, id); err == nil {
				t.Fatal("corrupt sending reservation released")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != string(domain.ClaimStatusSending) {
				t.Fatalf("status changed to %q", status)
			}
		})
	}
}

// Iter1687: Fail must not turn a corrupt sending reservation into a retry
// or terminal claim; the previous retry count and status remain untouched.
func TestFail1687RejectsCorruptSendingEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		value       any
	}{
		{"future_update", "updated_at", formatTime(time.Now().UTC().Add(24 * time.Hour))},
		{"zero_amount", "amount_wei", "0"},
		{"noncanonical_amount", "amount_wei", "001"},
		{"negative_retry", "retry_count", -1},
		{"blank_identity", "id", " bad "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("fail-corrupt-1687")
			c.Status = domain.ClaimStatusSending
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.field+"=? WHERE id=?", tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			id := c.ID
			if tc.field == "id" {
				id = " bad "
			}
			if err := s.Fail(ctx, id, "retry", 3); err == nil {
				t.Fatal("corrupt sending reservation failed/retried")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != string(domain.ClaimStatusSending) {
				t.Fatalf("status changed to %q", status)
			}
		})
	}
}
