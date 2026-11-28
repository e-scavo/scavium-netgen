package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A historical creation timestamp must not move a new approval into the old
// budget window, and a legacy row must not leak into the new approval window.
func TestAccounting3738HistoricalAndNewApprovalAcrossDayBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	today := now.Truncate(24 * time.Hour)
	yesterday := today.Add(-24 * time.Hour)
	old := yesterday.Add(12 * time.Hour)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, "legacy-3738", "0x1111111111111111111111111111111111111111", "SCV", "SCV", "6", string(domain.ClaimStatusReceived), formatTime(old), formatTime(old)); err != nil {
		t.Fatal(err)
	}
	claim := domain.Claim{ID: "new-3738", Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(4), Status: domain.ClaimStatusReceived, CreatedAt: old, UpdatedAt: old}
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "SCV", today, today.Add(24*time.Hour), big.NewInt(4), "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil || reason != "" {
		t.Fatalf("new approval reason=%q err=%v", reason, err)
	}
	// A second approval in the current window must see the first approval,
	// regardless of the historical CreatedAt supplied for both requests.
	second := claim
	second.ID = "new-over-cap-3739"
	second.Address = common.HexToAddress("0x3333333333333333333333333333333333333333")
	second.AmountWei = big.NewInt(1)
	_, _, reason, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, second, second.ID, "SCV", today, today.Add(24*time.Hour), big.NewInt(4), "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil || reason == "" {
		t.Fatalf("current-window over-cap approval reason=%q err=%v", reason, err)
	}
	for _, tc := range []struct {
		name  string
		start time.Time
		want  int64
	}{{"legacy", yesterday, 6}, {"approval", today, 4}} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", tc.start, tc.start.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived})
			if err != nil || got.Cmp(big.NewInt(tc.want)) != 0 {
				t.Fatalf("usage=%v want=%d err=%v", got, tc.want, err)
			}
		})
	}
}
