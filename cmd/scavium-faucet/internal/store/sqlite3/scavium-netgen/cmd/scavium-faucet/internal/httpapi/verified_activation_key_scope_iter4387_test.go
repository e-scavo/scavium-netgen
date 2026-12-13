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

// A persisted key cannot authorize a different campaign, even after the
// HTTP service and SQLite connection are reconstructed.
func TestAdmin4387CampaignActivationKeyCannotChangeTargetAfterRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "scope.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	now := time.Now().UTC()
	reg := domain.FaucetTokenRegistration{ID: "scope-reg", TokenID: "scope-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"scope-first", "scope-second"} {
		if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: id, Name: id, TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	invoke := func(id, key string, want int) {
		t.Helper()
		svc := admin.NewSQLiteReadAdminService(db)
		svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
		deps := testAdminDeps()
		deps.AdminService = svc
		req := adminRequest(http.MethodPost, "/api/v1/admin/campaigns/"+id+"/enable-verified", nil)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		NewHandler(deps).ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("campaign=%s key=%s got=%d want=%d body=%s", id, key, rec.Code, want, rec.Body.String())
		}
	}
	// A campaign cannot be activated until its verified token is enabled.
	svc := admin.NewSQLiteReadAdminService(db)
	svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
	deps := testAdminDeps()
	deps.AdminService = svc
	req := adminRequest(http.MethodPost, "/api/v1/admin/tokens/scope-token/enable-verified", nil)
	req.Header.Set("Idempotency-Key", "scope-token-key")
	rec := httptest.NewRecorder()
	NewHandler(deps).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("enable token got %d: %s", rec.Code, rec.Body.String())
	}
	invoke("scope-first", "shared-scope-key", http.StatusOK)
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	invoke("scope-first", "shared-scope-key", http.StatusOK)
	invoke("scope-second", "shared-scope-key", http.StatusConflict)
	invoke("scope-second", "second-scope-key", http.StatusOK)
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
	if count != 2 {
		t.Fatalf("campaign success audits=%d want 2", count)
	}
}

// Token keys are also scoped to their original target; the HTTP layer must
// propagate the ledger conflict rather than silently activating another token.
func TestAdmin4388TokenActivationKeyCannotChangeTargetAfterRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "token-scope.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	now := time.Now().UTC()
	for i, id := range []string{"token-first", "token-second"} {
		contract := common.BigToAddress(big.NewInt(int64(100 + i)))
		reg := domain.FaucetTokenRegistration{ID: "reg-" + id, TokenID: id, Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
		evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
		if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
			t.Fatal(err)
		}
	}
	invoke := func(id, key string, want int) {
		t.Helper()
		svc := admin.NewSQLiteReadAdminService(db)
		svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
		deps := testAdminDeps()
		deps.AdminService = svc
		req := adminRequest(http.MethodPost, "/api/v1/admin/tokens/"+id+"/enable-verified", nil)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		NewHandler(deps).ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("token=%s key=%s got=%d want=%d body=%s", id, key, rec.Code, want, rec.Body.String())
		}
	}
	invoke("token-first", "shared-token-key", http.StatusOK)
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	invoke("token-first", "shared-token-key", http.StatusOK)
	invoke("token-second", "shared-token-key", http.StatusConflict)
	invoke("token-second", "second-token-key", http.StatusOK)
	audits, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, a := range audits {
		if a.Action == "token_enable_authority_revalidated" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("token success audits=%d want 2", count)
	}
}
