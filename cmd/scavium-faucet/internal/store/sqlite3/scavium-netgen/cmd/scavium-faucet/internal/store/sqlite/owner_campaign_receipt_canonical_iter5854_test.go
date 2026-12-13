package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Strengthened receipt equality must use time INSTANTS, not timezone text.
// A nil budget remains nil; a legacy re-encoding of a schedule must not
// falsely turn an otherwise durable successful replay into a 409 conflict.
func TestIter5854OwnerReceiptEquivalentTimezoneAndNilBudget(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "canonical5854.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	owner := common.HexToAddress("0x0000000000000000000000000000000000005854")
	if _, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
		ID: "token5854", Symbol: "TZ", Name: "Timezone", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x0000000000000000000000000000000000005855"),
		Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration"}); err != nil {
		t.Fatal(err)
	}
	start := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
	end := start.Add(48 * time.Hour)
	original := domain.Campaign{ID: "campaign5854", Name: "TZ", TokenID: "token5854", Scope: "public", BudgetWei: nil,
		StartsAt: &start, EndsAt: &end, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, original, owner.Hex(), "create5854")
	if err != nil {
		t.Fatal(err)
	}
	// Alternate RFC3339 encodings of the SAME instants are legitimate.
	offset := time.FixedZone("same instant", 2*3600)
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET starts_at=?,ends_at=? WHERE id=?`,
		start.In(offset).Format(time.RFC3339), end.In(offset).Format(time.RFC3339), original.ID); err != nil {
		t.Fatal(err)
	}
	replay, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, original, owner.Hex(), "create5854")
	if err != nil || replay.ID != created.ID || !replay.UpdatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("same-instant create receipt incorrectly stale: %+v %v", replay, err)
	}
	update := original
	update.Name = "TZ Updated"
	expected := formatTime(created.UpdatedAt)
	updated, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, update, owner.Hex(), expected, "update5854")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET starts_at=?,ends_at=? WHERE id=?`,
		start.In(offset).Format(time.RFC3339), end.In(offset).Format(time.RFC3339), original.ID); err != nil {
		t.Fatal(err)
	}
	replay, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, update, owner.Hex(), expected, "update5854")
	if err != nil || replay.ID != updated.ID || !replay.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Fatalf("same-instant update receipt incorrectly stale: %+v %v", replay, err)
	}
}
