package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestLegacyDequeue869RejectsCorruptQueuedEvidence(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"zero-amount", "amount_wei", "0"},
		{"negative-amount", "amount_wei", "-1"},
		{"negative-retry", "retry_count", "-1"},
		{"noncanonical-id", "id", " z-corrupt-869 "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"a-ready-869", "z-corrupt-869"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusQueued
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			_, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.column+"=? WHERE id='z-corrupt-869'", tc.value)
			if err != nil {
				t.Fatal(err)
			}
			claims, err := s.DequeueBatch(ctx, 1)
			if err == nil || len(claims) != 0 || !strings.Contains(err.Error(), "invalid") {
				t.Fatalf("claims=%v err=%v", claims, err)
			}
			ready, err := s.GetClaim(ctx, "a-ready-869")
			if err != nil || ready.Status != domain.ClaimStatusQueued {
				t.Fatalf("ready changed: %+v err=%v", ready, err)
			}
		})
	}
}
