package httpapi

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// TestOwnerCampaign3938HTTPToSQLiteLifecycle exercises the real HTTP dispatcher,
// owner service and SQLite transactions. Proof verification is instrumented;
// cryptographic challenge acceptance is covered separately.
func TestOwnerCampaign3938HTTPToSQLiteLifecycle(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "owner-http.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	owner := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3938", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000001"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	svc := admin.NewSQLiteReadAdminService(db)
	proof := &proofAccept3938{}
	send := func(method, path, payload string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		if path == "/api/v1/wallet/campaigns" {
			handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		} else {
			handleWalletOwnerCampaignDispatch(proof, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
		}
		if rec.Code != want {
			t.Fatalf("%s %s got %d want %d: %s", method, path, rec.Code, want, rec.Body.String())
		}
		if want < 300 && !json.Valid(rec.Body.Bytes()) {
			t.Fatalf("invalid JSON %s", rec.Body.String())
		}
	}
	base := `"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"proof","wallet_signature":"signature"`
	send(http.MethodPost, "/api/v1/wallet/campaigns", `{`+base+`,"id":"campaign3938","name":"before","token_id":"token3938","scope":"public","budget_wei":"100"}`, http.StatusCreated)
	send(http.MethodPut, "/api/v1/wallet/campaigns/campaign3938", `{`+base+`,"id":"campaign3938","name":"after","token_id":"token3938","scope":"public","budget_wei":"200","enabled":true}`, http.StatusOK)
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign3938/disable", `{`+base+`,"id":"campaign3938"}`, http.StatusOK)
	campaign, err := db.GetCampaign(ctx, "campaign3938")
	if err != nil || campaign.Enabled || campaign.Name != "after" || campaign.BudgetWei.Cmp(big.NewInt(200)) != 0 {
		t.Fatalf("campaign=%+v err=%v", campaign, err)
	}
	if proof.calls != 3 {
		t.Fatalf("proof calls=%d", proof.calls)
	}
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign3938/disable", `{`+base+`,"id":"campaign3938"}`, http.StatusBadRequest)
}

type proofAccept3938 struct{ proofCounter3936 }

func (p *proofAccept3938) VerifyWalletProof(_ context.Context, _ common.Address, _, _ string) error {
	p.calls++
	return nil
}
