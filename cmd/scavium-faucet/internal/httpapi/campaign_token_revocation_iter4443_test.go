package httpapi

import (
	"context"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// TestAdmin4443 exercises disable -> independently verified reactivation ->
// stale disable replay using the real HTTP/admin/SQLite paths and a deterministic
// authority RPC stub. It does not claim a live blockchain acceptance test.
func TestAdmin4443CampaignActivationBlockedByRevokedToken(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "lifecycle.db")
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "lifecycle-reg-4443", TokenID: "lifecycle-token-4443", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	campaign := domain.Campaign{ID: "lifecycle-campaign-4443", Name: "Lifecycle", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err = db.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	newHandler := func(rpcOwner common.Address) http.Handler {
		svc := admin.NewSQLiteReadAdminService(db)
		svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: rpcOwner}, 31337, 2, common.Hash{})
		deps := testAdminDeps()
		deps.AdminService = svc
		return NewHandler(deps)
	}
	h := newHandler(owner)
	call := func(endpoint, key string, want int, code string) {
		t.Helper()
		req := adminRequest(http.MethodPost, endpoint, nil)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want || (code != "" && !strings.Contains(rec.Body.String(), code)) {
			t.Fatalf("%s key=%s got=%d %s want=%d %s", endpoint, key, rec.Code, rec.Body.String(), want, code)
		}
	}
	token := "/api/v1/admin/tokens/" + reg.TokenID + "/enable-verified"
	activate := "/api/v1/admin/campaigns/" + campaign.ID + "/enable-verified"
	disableToken := "/api/v1/admin/tokens/" + reg.TokenID + "/disable"
	disableCampaign := "/api/v1/admin/campaigns/" + campaign.ID + "/disable"
	call(token, "token4443-first", http.StatusOK, "")
	call(activate, "campaign4443-first", http.StatusOK, "")
	call(disableCampaign, "campaign4443-disable", http.StatusOK, "")
	call(disableToken, "token4443-disable", http.StatusOK, "")
	// Iter4444: the revocation must survive SQLite close/reopen before retry.
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h = newHandler(owner)
	call(activate, "campaign4443-second", http.StatusServiceUnavailable, "verified_activation_retry_required")
	got, err := db.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled {
		t.Fatalf("revoked token permitted campaign: %+v %v", got, err)
	}
	call(token, "token4443-second", http.StatusOK, "")
	call(activate, "campaign4443-second", http.StatusOK, "")
	call(disableCampaign, "campaign4443-disable", http.StatusConflict, "campaign_disable_superseded")
	got, err = db.GetCampaign(ctx, campaign.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("campaign recovery failed: %+v %v", got, err)
	}
	defer db.Close()
	audits, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, a := range audits {
		counts[a.Action]++
	}
	if counts["token_disable"] != 1 || counts["campaign_disable"] != 1 || counts["campaign_enable_authority_revalidated"] != 2 || counts["token_enable_authority_revalidated"] != 2 {
		t.Fatalf("audit counts: %+v", counts)
	}
}
