package httpapi

import (
	"context"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
)

// A fresh SQLite connection and fresh admin service must honor the original
// verified activation receipts; replay cannot create a second audit entry.
func TestAdmin4384VerifiedActivationSurvivesSQLiteReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart.db")
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	now := time.Now().UTC()
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	reg := domain.FaucetTokenRegistration{ID: "restart-reg", TokenID: "restart-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: "restart-campaign", Name: "Restart", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	invoke := func(db *sqlite.Store, path, key string, want int) {
		t.Helper()
		svc := admin.NewSQLiteReadAdminService(db)
		svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
		deps := testAdminDeps()
		deps.AdminService = svc
		req := adminRequest(http.MethodPost, path, nil)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		NewHandler(deps).ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s got %d want %d: %s", path, rec.Code, want, rec.Body.String())
		}
	}
	token := "/api/v1/admin/tokens/restart-token/enable-verified"
	campaign := "/api/v1/admin/campaigns/restart-campaign/enable-verified"
	invoke(db, token, "restart-token-key", http.StatusOK)
	invoke(db, campaign, "restart-campaign-key", http.StatusOK)
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	invoke(db, token, "restart-token-key", http.StatusOK)
	invoke(db, campaign, "restart-campaign-key", http.StatusOK)
	audits, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, a := range audits {
		counts[a.Action]++
	}
	for _, action := range []string{"token_enable_authority_revalidated", "campaign_enable_authority_revalidated"} {
		if counts[action] != 1 {
			t.Fatalf("%s count=%d want 1", action, counts[action])
		}
	}
}
