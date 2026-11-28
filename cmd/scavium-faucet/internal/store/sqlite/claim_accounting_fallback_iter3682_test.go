package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Pre-migration historical claims without an accounting timestamp retain
// CreatedAt fallback; all modern writers now persist accounting_at_3675.
func TestAccounting3682LegacyFallbackCoexistsWithModernApprovals(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusReceived}
	makeClaim := func(id string, created time.Time, amount int64) domain.Claim {
		return domain.Claim{ID: id, Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(amount), Status: domain.ClaimStatusReceived, CreatedAt: created, UpdatedAt: created}
	}
	historical := makeClaim("legacy-fallback-3682", start.Add(time.Hour), 3)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, historical.ID, historical.Address.Hex(), historical.TokenID, historical.TokenSymbol, historical.AmountWei.String(), string(historical.Status), formatTime(historical.CreatedAt), formatTime(historical.UpdatedAt)); err != nil {
		t.Fatalf("legacy insert: %v", err)
	}
	var legacyTime *string
	if err := s.db.QueryRowContext(ctx, `SELECT accounting_at_3675 FROM requests WHERE id=?`, historical.ID).Scan(&legacyTime); err != nil {
		t.Fatal(err)
	}
	if legacyTime != nil {
		t.Fatalf("legacy row unexpectedly set approval timestamp %q", *legacyTime)
	}
	modern := makeClaim("modern-fallback-3682", start.Add(-48*time.Hour), 4)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, modern, modern.ID, "SCV", start, end, big.NewInt(10), "", nil, statuses)
	if err != nil || reason != "" {
		t.Fatalf("modern approval reason=%q err=%v", reason, err)
	}
	usage, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", start, end, statuses)
	if err != nil || usage.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("combined usage=%v err=%v", usage, err)
	}
}
