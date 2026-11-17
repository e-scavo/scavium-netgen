package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A ready claim must not conceal corrupt evidence in a later queued row.
// The transaction must roll back without creating any sending reservation.
func TestLegacyDequeue867RejectsCorruptLaterQueuedRow(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"invalid-retry", "next_attempt_at", "not-a-time"},
		{"invalid-updated", "updated_at", "not-a-time"},
		{"invalid-amount", "amount_wei", "not-a-number"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"a-ready-867", "z-corrupt-867"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusQueued
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			switch tc.column {
			case "next_attempt_at":
				if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id='z-corrupt-867'`, tc.value); err != nil {
					t.Fatal(err)
				}
			case "updated_at":
				if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id='z-corrupt-867'`, tc.value); err != nil {
					t.Fatal(err)
				}
			case "amount_wei":
				if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei=? WHERE id='z-corrupt-867'`, tc.value); err != nil {
					t.Fatal(err)
				}
			}
			got, err := s.DequeueBatch(ctx, 1)
			if err == nil || len(got) != 0 {
				t.Fatalf("corrupt queued row accepted: claims=%v err=%v", got, err)
			}
			if !strings.Contains(err.Error(), "invalid") && !strings.Contains(err.Error(), "time") {
				t.Fatalf("unexpected error: %v", err)
			}
			ready, err := s.GetClaim(ctx, "a-ready-867")
			if err != nil || ready.Status != domain.ClaimStatusQueued {
				t.Fatalf("ready claim mutated: %+v %v", ready, err)
			}
		})
	}
}
