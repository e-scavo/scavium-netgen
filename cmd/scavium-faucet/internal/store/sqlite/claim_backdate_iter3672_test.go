package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter3680 supersedes the temporary 3672/3673 backdating rejection: approval
// accounting is independent of historical claim creation timestamps.
func TestClaim3672RejectsBackdatedBudgetWriters(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	day := now.Truncate(24 * time.Hour)
	end := day.Add(24 * time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusReceived}
	for _, legacy := range []bool{false, true} {
		id := "modern-3672"
		if legacy {
			id = "legacy-3673"
		}
		old := day.Add(-time.Hour)
		claim := domain.Claim{ID: id, Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(4), Status: domain.ClaimStatusReceived, CreatedAt: old, UpdatedAt: old}
		if legacy {
			_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, claim, id, "SCV", day, end, big.NewInt(10), statuses)
			if err != nil || exceeded {
				t.Fatalf("legacy: exceeded=%v err=%v", exceeded, err)
			}
		} else {
			_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, id, "SCV", day, end, big.NewInt(10), "", nil, statuses)
			if err != nil || reason != "" {
				t.Fatalf("modern: reason=%q err=%v", reason, err)
			}
		}
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", day, end, statuses)
	if err != nil || used.Cmp(big.NewInt(8)) != 0 {
		t.Fatalf("unexpected usage %v %v", used, err)
	}
}
