package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// A corrupted historical negative amount must never create budget headroom.
func TestClaim3483NegativeStoredAmountsCannotReduceBudgetUsage(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "negative-historical.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	first := testClaim("negative-history-3483")
	first.TokenID = "native"
	first.CreatedAt = now
	first.UpdatedAt = now
	first.AmountWei = big.NewInt(9)
	_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, first, "", first.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), []domain.ClaimStatus{first.Status})
	if err != nil || exceeded {
		t.Fatalf("fixture: %v %v", err, exceeded)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE requests SET amount_wei='-99' WHERE id=?", first.ID); err != nil {
		t.Fatal(err)
	}
	defer s.db.ExecContext(context.Background(), "UPDATE requests SET amount_wei='9' WHERE id=?", first.ID)
	if _, err := s.DailyClaimAmountWeiForToken(ctx, first.TokenID, now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{first.Status}); err == nil {
		t.Fatal("negative historical daily amount accepted")
	}
	second := testClaim("negative-history-new-3483")
	second.TokenID = "native"
	second.AmountWei = big.NewInt(2)
	if _, _, _, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, second, "", second.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), []domain.ClaimStatus{first.Status}); err == nil {
		t.Fatal("negative history permitted new budget claim")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id=?", second.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected claim persisted: %v %d", err, count)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE requests SET campaign_id='campaign-3483' WHERE id=?", first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := claimAmountWeiForCampaign(ctx, s.db, "campaign-3483", []domain.ClaimStatus{first.Status}); err == nil {
		t.Fatal("negative campaign amount accepted")
	}
	if _, err := s.CampaignUsage(ctx, "campaign-3483", []domain.ClaimStatus{first.Status}); err == nil {
		t.Fatal("negative amount accepted by public campaign usage")
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE requests SET amount_wei='9' WHERE id=?", first.ID); err != nil {
		t.Fatal(err)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, first.TokenID, now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{first.Status})
	if err != nil || used.Cmp(big.NewInt(9)) != 0 {
		t.Fatalf("restored amount: %v %v", used, err)
	}
}
