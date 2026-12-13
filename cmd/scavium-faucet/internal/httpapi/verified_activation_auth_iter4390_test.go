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

// A rejected HTTP caller must not consume a persistent activation key or
// produce a successful activation audit. Verify both resource types across
// a real SQLite close/reopen, rather than only testing the auth middleware.
func TestAdmin4390RejectedHTTPAuthDoesNotConsumeVerifiedActivationKeys(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "auth.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	now := time.Now().UTC()
	reg := domain.FaucetTokenRegistration{ID: "auth-reg", TokenID: "auth-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: "auth-campaign", Name: "Auth", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	handler := func() http.Handler {
		svc := admin.NewSQLiteReadAdminService(db)
		svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
		deps := testAdminDeps()
		deps.AdminService = svc
		return NewHandler(deps)
	}
	h := handler()
	call := func(path, key, auth string, want int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.Header.Set("Idempotency-Key", key)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s auth=%q got=%d want=%d body=%s", path, auth, rec.Code, want, rec.Body.String())
		}
	}
	token := "/api/v1/admin/tokens/auth-token/enable-verified"
	campaign := "/api/v1/admin/campaigns/auth-campaign/enable-verified"
	for _, path := range []string{token, campaign} {
		call(path, "auth4390", "", http.StatusUnauthorized)
		call(path, "auth4390", "Bearer invalid", http.StatusUnauthorized)
	}
	// Iter4391: malformed and ambiguous keys must fail at the HTTP boundary
	// without consuming a later valid key or creating a receipt.
	for _, endpoint := range []string{token, campaign} {
		for _, bad := range []string{"bad,key", " bad", "bad\nkey"} {
			call(endpoint, bad, "Bearer "+testAdminToken, http.StatusBadRequest)
		}
		req := adminRequest(http.MethodPost, endpoint, nil)
		req.Header.Add("Idempotency-Key", "first")
		req.Header.Add("Idempotency-Key", "second")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("duplicate keys endpoint=%s: %d %s", endpoint, rec.Code, rec.Body.String())
		}
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h = handler()
	for _, path := range []string{token, campaign} {
		call(path, "auth4390", "Bearer "+testAdminToken, http.StatusOK)
		call(path, "auth4390", "Bearer "+testAdminToken, http.StatusOK)
	}
	audits, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, a := range audits {
		counts[a.Action]++
	}
	if counts["token_enable_authority_revalidated"] != 1 || counts["campaign_enable_authority_revalidated"] != 1 {
		t.Fatalf("successful activation audits: %+v", counts)
	}
}
