package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The historical creation timestamp is not an authoritative approval date.
// A modern accounting timestamp must win even when CreatedAt is on another day.
func TestAccounting3681IndependentTimestampWinsOverHistoricalCreation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	old := start.Add(-48 * time.Hour)
	claim := domain.Claim{ID: "accounting-3681", Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(7), Status: domain.ClaimStatusReceived, CreatedAt: old, UpdatedAt: old}
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "SCV", start, end, big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil || reason != "" {
		t.Fatalf("approval: reason=%q err=%v", reason, err)
	}
	statuses := []domain.ClaimStatus{domain.ClaimStatusReceived}
	current, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", start, end, statuses)
	if err != nil || current.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("current usage=%v err=%v", current, err)
	}
	previous, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", old.Truncate(24*time.Hour), old.Truncate(24*time.Hour).Add(24*time.Hour), statuses)
	if err != nil || previous.Sign() != 0 {
		t.Fatalf("historical usage=%v err=%v", previous, err)
	}
}
