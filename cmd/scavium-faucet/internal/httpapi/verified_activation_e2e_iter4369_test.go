package httpapi

import (
	"context"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
)

// Exercises the actual HTTP handler, admin service, RPC verifier, SQLite
// transaction, and persisted idempotency receipts across a service restart.
func TestAdmin4369VerifiedActivationKeyEndToEndSQLiteRPC(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "activation.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "e2e-reg", TokenID: "e2e-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: "e2e-campaign", Name: "E2E", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	rpc := httpAuthorityRPC{owner: owner}
	newHandler := func(rpc httpAuthorityRPC) http.Handler {
		svc := admin.NewSQLiteReadAdminService(db)
		svc.ConfigureAuthorityActivation(rpc, 31337, 2, common.Hash{})
		deps := testAdminDeps()
		deps.AdminService = svc
		return NewHandler(deps)
	}
	handler := newHandler(rpc)
	call := func(path, key string, want int) {
		t.Helper()
		req := adminRequest(http.MethodPost, path, nil)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s key=%s: got %d want %d: %s", path, key, rec.Code, want, rec.Body.String())
		}
	}
	token := "/api/v1/admin/tokens/e2e-token/enable-verified"
	campaign := "/api/v1/admin/campaigns/e2e-campaign/enable-verified"
	call(campaign, "campaign4369", http.StatusServiceUnavailable)
	call(token, "token4369", http.StatusOK)
	call(token, "token4369", http.StatusOK)
	call(campaign, "campaign4369", http.StatusOK)
	handler = newHandler(rpc) // restart service, preserve SQLite receipts
	call(token, "token4369", http.StatusOK)
	call(campaign, "campaign4369", http.StatusOK)
	handler = newHandler(httpAuthorityRPC{owner: common.HexToAddress("0x3333333333333333333333333333333333333333")})
	call(token, "token4369", http.StatusServiceUnavailable)
	call(campaign, "campaign4369", http.StatusServiceUnavailable)
	handler = newHandler(httpAuthorityRPC{owner: owner, fail: true})
	call(token, "token4369", http.StatusServiceUnavailable)
	call(campaign, "campaign4369", http.StatusServiceUnavailable)
	handler = newHandler(rpc)
	call(token, "different4369", http.StatusServiceUnavailable)
	call(campaign, "different4369", http.StatusServiceUnavailable)
	entries, err := db.ListAdminAudit(ctx, 200)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, e := range entries {
		counts[e.Action]++
	}
	if counts["token_enable_authority_revalidated"] != 1 || counts["campaign_enable_authority_revalidated"] != 1 {
		t.Fatalf("duplicate success audits: %+v", counts)
	}
}

// Regression: a committed disable must not be bypassed by replaying the
// original activation key, even across a newly constructed HTTP handler.
func TestAdmin4372VerifiedActivationReplayAfterAdministrativeDisable(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "disable.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "disable-reg", TokenID: "disable-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: "disable-campaign", Name: "E2E", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	makeHandler := func() http.Handler {
		svc := admin.NewSQLiteReadAdminService(db)
		svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
		deps := testAdminDeps()
		deps.AdminService = svc
		return NewHandler(deps)
	}
	handler := makeHandler()
	call := func(path, key string, want int) {
		t.Helper()
		req := adminRequest(http.MethodPost, path, nil)
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s: got %d want %d: %s", path, rec.Code, want, rec.Body.String())
		}
	}
	token := "/api/v1/admin/tokens/disable-token/enable-verified"
	campaign := "/api/v1/admin/campaigns/disable-campaign/enable-verified"
	call(token, "disable-key-token", http.StatusOK)
	call(campaign, "disable-key-campaign", http.StatusOK)
	if err = db.DisableCampaignWithAudit(ctx, "disable-campaign", "admin"); err != nil {
		t.Fatal(err)
	}
	handler = makeHandler()
	call(campaign, "disable-key-campaign", http.StatusConflict)
	// Iter5118: ordinary token disable must not revoke a registration with
	// independently verified on-chain authority, even after a campaign
	// has been disabled. A durable activation receipt is not a bypass.
	if err = db.DisableTokenWithAudit(ctx, "disable-token", "admin"); !errors.Is(err, sqlite.ErrTokenDisableAuthorityConflict) {
		t.Fatalf("verified token disable should be refused: %v", err)
	}
	handler = makeHandler()
	call(token, "disable-key-token", http.StatusOK)
	call(campaign, "disable-key-campaign", http.StatusConflict)
	got, err := db.GetFaucetToken(ctx, "disable-token")
	if err != nil || !got.Enabled {
		t.Fatalf("verified token changed: %+v %v", got, err)
	}
	entries, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, e := range entries {
		counts[e.Action]++
	}
	if counts["token_enable_authority_revalidated"] != 1 || counts["campaign_enable_authority_revalidated"] != 1 || counts["token_disable"] != 0 || counts["campaign_disable"] != 1 {
		t.Fatalf("unexpected audit chronology: %+v", counts)
	}
	for action, n := range counts {
		if strings.Contains(action, "enable_authority_revalidated") && n != 1 {
			t.Fatalf("duplicate success %s=%d", action, n)
		}
	}
}
