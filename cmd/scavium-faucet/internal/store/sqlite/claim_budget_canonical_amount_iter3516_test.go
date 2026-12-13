package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A noncanonical SQLite amount must not silently influence an approval or
// a public usage report. TEXT coercion from BLOB is not valid evidence.
func TestClaim3516BudgetRejectsNoncanonicalHistoricalAmounts(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "canonical.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	first := testClaim("canonical-first-3516")
	first.TokenID = "native"
	first.AmountWei = big.NewInt(9)
	first.CreatedAt = now
	first.UpdatedAt = now
	first.CampaignID = "canonical-campaign-3516"
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, first, "", first.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	// The campaign identity must match; this fixture intentionally uses a
	// no-campaign approval, then attaches a campaign for usage inspection.
	if err != nil || reason != "invalid_campaign" {
		t.Fatalf("fixture mismatch: %s %v", reason, err)
	}
	first.CampaignID = ""
	_, _, reason, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, first, "", first.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("fixture: %s %v", reason, err)
	}
	second := testClaim("canonical-second-3516")
	second.TokenID = "native"
	second.AmountWei = big.NewInt(2)
	for _, tc := range []struct {
		name  string
		value any
	}{{"leading-zero", "009"}, {"plus-sign", "+9"}, {"blob", []byte("9")}} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET amount_wei=?, campaign_id='canonical-campaign-3516' WHERE id=?", tc.value, first.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DailyClaimAmountWeiForToken(ctx, first.TokenID, now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued}); err == nil {
				t.Fatal("daily accepted corrupt amount")
			}
			if _, err := claimAmountWeiForCampaign(ctx, s.db, "canonical-campaign-3516", []domain.ClaimStatus{domain.ClaimStatusQueued}); err == nil {
				t.Fatal("campaign accepted corrupt amount")
			}
			if _, err := s.CampaignUsage(ctx, "canonical-campaign-3516", []domain.ClaimStatus{domain.ClaimStatusQueued}); err == nil {
				t.Fatal("public usage accepted corrupt amount")
			}
			if _, _, _, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, second, "", second.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), []domain.ClaimStatus{domain.ClaimStatusQueued}); err == nil {
				t.Fatal("writer accepted corrupt amount")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", second.ID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("unexpected persistence: %d %v", count, err)
			}
		})
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE requests SET amount_wei='9' WHERE id=?", first.ID); err != nil {
		t.Fatal(err)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, first.TokenID, now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || used.Cmp(big.NewInt(9)) != 0 {
		t.Fatalf("restored: %v %v", used, err)
	}
}
