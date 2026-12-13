package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// A verified ERC20 activation must admit the original claim. An independently
// signed extraordinary revocation (never an ordinary admin disable) must be
// observed by other SQLite connections during subsequent claim admission.
func TestCampaign1178VerifiedActivationClaimAndRevocation(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var path string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	tokenID, contract, owner, fundingKey := setupActivationTokenWithFundingSigner6569_6(t, first)
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "campaign1178", Name: "Claims lifecycle", TokenID: tokenID, Scope: domain.CampaignScopePublic, OwnerAddress: owner, CreatedAt: now, UpdatedAt: now}
	if _, err := first.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	ctx = fundActivationCampaign6569_6(t, first, ctx, campaign, fundingKey)
	makeClaim := func(id string) domain.Claim {
		c := testClaim(id)
		c.TokenID = tokenID
		c.TokenType = domain.TokenTypeERC20
		c.TokenAddress = contract
		c.TokenSymbol = "EXM"
		c.TokenDecimals = 18
		c.CampaignID = campaign.ID
		c.AmountWei = big.NewInt(100)
		return c
	}
	submit := func(id string) (domain.Claim, string, error) {
		c := makeClaim(id)
		created, _, reason, err := second.CreateClaimWithCatalogBudget(ctx, c, "", tokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false)
		return created, reason, err
	}
	if c, reason, err := submit("claim1178-before"); err == nil && (reason == "" || c.ID != "") {
		t.Fatalf("unverified campaign admitted claim: %+v reason=%q", c, reason)
	}
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := first.RevalidateAndEnableToken(ctx, tokenID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if err := first.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	created, reason, err := submit("claim1178-valid")
	if err != nil || reason != "" || created.ID != "claim1178-valid" {
		t.Fatalf("verified campaign claim: %+v reason=%q err=%v", created, reason, err)
	}
	revokeVerifiedCampaign5814(t, first, tokenID, campaign.ID)
	c, reason, err := submit("claim1178-revoked")
	if err == nil && (reason == "" || c.ID != "") {
		t.Fatalf("revoked campaign admitted claim: %+v reason=%q", c, reason)
	}
	if _, err := second.GetClaim(ctx, "claim1178-revoked"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("revoked claim persisted: %v", err)
	}
	if _, err := second.GetClaim(ctx, "claim1178-valid"); err != nil {
		t.Fatalf("previously accepted claim disappeared: %v", err)
	}
	// The accepted queued claim is the only candidate for the payout reservation.
	reserved, err := first.DequeueOneForPayout(ctx)
	if err != nil {
		t.Fatalf("reserve accepted claim: %v", err)
	}
	if len(reserved) != 1 || reserved[0].ID != "claim1178-valid" {
		t.Fatalf("reserved claims: %+v", reserved)
	}
	again, err := second.DequeueOneForPayout(ctx)
	if err != nil || len(again) != 0 {
		t.Fatalf("duplicate reservation after revocation: %+v err=%v", again, err)
	}

}
