package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter1709: a corrupt unsigned sending reservation must not be hidden by
// cutoff/limit or returned as safe for manual release after a restart.
func TestStuckSending1709RejectsFutureChronologyGlobally(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"future-created", "created_at", formatTime(time.Now().UTC().Add(24 * time.Hour))},
		{"future-updated", "updated_at", formatTime(time.Now().UTC().Add(24 * time.Hour))},
		{"invalid-created", "created_at", "not-a-time"},
		{"invalid-updated", "updated_at", "not-a-time"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"healthy-1709", "corrupt-1709"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusQueued
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending', updated_at=? WHERE id=?`, formatTime(time.Now().UTC().Add(-time.Hour)), id); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id='corrupt-1709'`, tc.value); err != nil {
				t.Fatal(err)
			}
			got, err := s.ListStuckSending(ctx, 5*time.Minute, 1)
			if err == nil || len(got) != 0 {
				t.Fatalf("corrupt inventory accepted: %v %v", got, err)
			}
		})
	}
}
