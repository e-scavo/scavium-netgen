package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1163 exercises the operator review boundary and the campaign activation
// boundary in one durable SQLite lifecycle, not isolated mocked rows.
func TestLifecycle1163ReviewApprovalCampaignActivation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "review-1163", TokenID: "token-1163", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, OwnerAddress: owner, Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationApproved, "reviewed", "operator", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	tok, err := s.GetFaucetToken(ctx, reg.TokenID)
	if err != nil {
		t.Fatal(err)
	}
	if !tok.Enabled {
		t.Fatal("approved token not enabled")
	}
	if _, err = s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1163", Name: "Lifecycle", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic}); err != nil {
		t.Fatal(err)
	}
	if err = s.RevalidateAndEnableCampaign(ctx, "campaign-1163", "operator", activationRPC{owner: owner, chainID: 31337}, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("unverified operator approval activated campaign")
	}
	var enabled int
	if err = s.db.QueryRowContext(ctx, "SELECT enabled FROM campaigns WHERE id='campaign-1163'").Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 {
		t.Fatal("campaign enabled without verified approval")
	}
}
