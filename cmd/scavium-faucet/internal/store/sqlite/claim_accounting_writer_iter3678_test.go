package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaim3678BudgetWritersPersistIndependentAccountingInstant(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusReceived}
	for i, legacy := range []bool{false, true} {
		id := "modern-3678"
		if legacy {
			id = "legacy-3679"
		}
		claim := domain.Claim{ID: id, Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(4), Status: domain.ClaimStatusReceived, CreatedAt: start, UpdatedAt: start}
		if legacy {
			_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, claim, id, "SCV", start, end, big.NewInt(20), statuses)
			if err != nil || exceeded {
				t.Fatalf("legacy: exceeded=%v err=%v", exceeded, err)
			}
		} else {
			_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, id, "SCV", start, end, big.NewInt(20), "", nil, statuses)
			if err != nil || reason != "" {
				t.Fatalf("modern: reason=%q err=%v", reason, err)
			}
		}
		var accounting, created string
		if err := s.db.QueryRowContext(ctx, `SELECT accounting_at_3675,created_at FROM requests WHERE id=?`, id).Scan(&accounting, &created); err != nil {
			t.Fatal(err)
		}
		recorded, err := parseTime(accounting)
		if err != nil || recorded.Before(now.Add(-10*time.Second)) || recorded.After(time.Now().Add(time.Second)) {
			t.Fatalf("writer %d accounting=%q err=%v", i, accounting, err)
		}
		if accounting == created {
			t.Fatalf("writer %d did not separate accounting from created_at", i)
		}
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(8)) != 0 {
		t.Fatalf("accounting total=%v err=%v", used, err)
	}
}
