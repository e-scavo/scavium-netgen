package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A historical claim and a newly approved claim share a budget window without
// allowing the caller-controlled creation time to shift the new approval.
func TestAccounting3734MixedHistoricalAndNewApprovalSameWindow(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	historical := start.Add(time.Hour)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, "historical-3734", "0x1111111111111111111111111111111111111111", "SCV", "SCV", "6", string(domain.ClaimStatusReceived), formatTime(historical), formatTime(historical)); err != nil {
		t.Fatal(err)
	}
	old := start.Add(-48 * time.Hour)
	claim := domain.Claim{ID: "modern-3734", Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(4), Status: domain.ClaimStatusReceived, CreatedAt: old, UpdatedAt: old}
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "SCV", start, end, big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil || reason != "" {
		t.Fatalf("mixed approval: reason=%q err=%v", reason, err)
	}
	usage, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", start, end, []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil || usage.Cmp(big.NewInt(10)) != 0 {
		t.Fatalf("mixed usage=%v err=%v", usage, err)
	}
	second := claim
	second.ID = "modern-over-cap-3734"
	second.Address = common.HexToAddress("0x3333333333333333333333333333333333333333")
	second.AmountWei = big.NewInt(1)
	_, _, reason, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, second, second.ID, "SCV", start, end, big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil {
		t.Fatalf("over-cap check: %v", err)
	}
	if reason == "" {
		t.Fatal("historical and modern approvals must jointly enforce the cap")
	}
	usage, err = s.DailyClaimAmountWeiForToken(ctx, "SCV", start, end, []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil || usage.Cmp(big.NewInt(10)) != 0 {
		t.Fatalf("rejected approval changed usage=%v err=%v", usage, err)
	}
}
