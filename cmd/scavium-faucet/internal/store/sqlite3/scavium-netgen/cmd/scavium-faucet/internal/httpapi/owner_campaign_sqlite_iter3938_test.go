package httpapi

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// TestOwnerCampaign3938HTTPToSQLiteLifecycle exercises the real HTTP dispatcher,
// owner service and SQLite transactions. Iter5833 replaces the historical
// synthetic proof adapter with a real signed, same-Store Wallet challenge:
// the official SQLite writer now fails closed without atomic coupling.
func TestOwnerCampaign3938HTTPToSQLiteLifecycle(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "owner-http.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3938", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000001"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	svc := admin.NewSQLiteReadAdminService(db)
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	var proofs []string
	send := func(method, path, payload string, want int) {
		t.Helper()
		challenge, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		var request map[string]any
		if err := json.Unmarshal([]byte(payload), &request); err != nil {
			t.Fatal(err)
		}
		request["wallet_challenge_id"] = challenge.ID
		request["wallet_signature"] = "0x" + common.Bytes2Hex(sig)
		body, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		proofs = append(proofs, challenge.ID)
		req := httptest.NewRequest(method, path, strings.NewReader(string(body)))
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
	for _, challengeID := range proofs {
		if _, err := db.GetWalletChallenge(ctx, challengeID, owner, time.Now()); err == nil {
			t.Fatalf("successful mutation left challenge reusable: %s", challengeID)
		}
	}
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign3938/disable", `{`+base+`,"id":"campaign3938"}`, http.StatusBadRequest)
	if len(proofs) != 4 {
		t.Fatalf("challenges created = %d", len(proofs))
	}
	if _, err := db.GetWalletChallenge(ctx, proofs[3], owner, time.Now()); err != nil {
		t.Fatalf("rejected second disable consumed proof: %v", err)
	}
}
