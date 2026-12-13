package httpapi

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// A cancelled campaign RPC must leave its idempotency key reusable and must
// not create an activation receipt or an audit of a successful activation.
func TestAdmin4378CancelledCampaignRPCDoesNotConsumeKey(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "campaign-cancel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "cancel-campaign-reg", TokenID: "cancel-campaign-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: "cancel-campaign", Name: "Cancel", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	svc := admin.NewSQLiteReadAdminService(db)
	svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
	if err = svc.EnableVerifiedTokenKey4331(ctx, reg.TokenID, "admin", "setup-token-4378"); err != nil {
		t.Fatal(err)
	}
	barrier := &policyBarrierRPC4375{httpAuthorityRPC: httpAuthorityRPC{owner: owner}, entered: make(chan struct{}), release: make(chan struct{})}
	svc.ConfigureAuthorityActivation(barrier, 31337, 2, common.Hash{})
	cancelled, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- svc.EnableVerifiedCampaignKey4331(cancelled, "cancel-campaign", "admin", "campaign-key-4378")
	}()
	select {
	case <-barrier.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("campaign RPC did not start")
	}
	cancel()
	select {
	case err = <-done:
		if err == nil {
			t.Fatal("cancelled campaign activation succeeded")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("campaign RPC cancellation did not return")
	}
	svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
	if err = svc.EnableVerifiedCampaignKey4331(ctx, "cancel-campaign", "admin", "campaign-key-4378"); err != nil {
		t.Fatalf("retry after cancellation: %v", err)
	}
	if err = svc.EnableVerifiedCampaignKey4331(ctx, "cancel-campaign", "admin", "campaign-key-4378"); err != nil {
		t.Fatalf("replay after recovery: %v", err)
	}
	audits, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, a := range audits {
		if a.Action == "campaign_enable_authority_revalidated" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("campaign success audits=%d want 1", count)
	}
}
