package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaim3511ApprovalRejectsInvertedTimeline(t *testing.T) {
	for _, route := range []string{"modern", "legacy"} {
		t.Run(route, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "timeline.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			now := time.Now().UTC()
			c := testClaim("timeline-" + route)
			c.TokenID = "native"
			c.Status = domain.ClaimStatusQueued
			c.AmountWei = big.NewInt(2)
			c.CreatedAt = now.Add(-time.Minute)
			c.UpdatedAt = c.CreatedAt.Add(-time.Second)
			start, end := now.Add(-time.Hour), now.Add(time.Hour)
			statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
			if route == "modern" {
				_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "timeline-key", c.TokenID, start, end, big.NewInt(100), "", nil, statuses)
				if err != nil || reason != "invalid_claim_timestamp" {
					t.Fatalf("reason=%q err=%v", reason, err)
				}
			} else {
				_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "timeline-key", c.TokenID, start, end, big.NewInt(100), statuses)
				if err == nil || exceeded {
					t.Fatalf("exceeded=%v err=%v", exceeded, err)
				}
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", c.ID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("count=%d err=%v", count, err)
			}
			// Iter3514: future update timestamps must not be approved either.
			c.UpdatedAt = now.Add(time.Hour)
			if route == "modern" {
				_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "timeline-key", c.TokenID, start, end, big.NewInt(100), "", nil, statuses)
				if err != nil || reason != "invalid_claim_timestamp" {
					t.Fatalf("future update reason=%q err=%v", reason, err)
				}
			} else {
				_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "timeline-key", c.TokenID, start, end, big.NewInt(100), statuses)
				if err == nil || exceeded {
					t.Fatalf("future update exceeded=%v err=%v", exceeded, err)
				}
			}
			if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", c.ID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("future update count=%d err=%v", count, err)
			}
			c.UpdatedAt = c.CreatedAt
			if route == "modern" {
				_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "timeline-key", c.TokenID, start, end, big.NewInt(100), "", nil, statuses)
				if err != nil || reason != "" {
					t.Fatalf("valid reason=%q err=%v", reason, err)
				}
			} else {
				_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "timeline-key", c.TokenID, start, end, big.NewInt(100), statuses)
				if err != nil || exceeded {
					t.Fatalf("valid exceeded=%v err=%v", exceeded, err)
				}
			}
			if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", c.ID).Scan(&count); err != nil || count != 1 {
				t.Fatalf("persisted count=%d err=%v", count, err)
			}
		})
	}
}
