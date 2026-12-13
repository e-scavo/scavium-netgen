package httpapi

import (
	"context"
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

func TestOwnerCampaign3944SignedLifecycleHTTPToSQLite(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "lifecycle.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3944", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000004"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	send := func(method, path, fields string, want int) {
		t.Helper()
		challenge, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		body := `{"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"` + challenge.ID + `","wallet_signature":"0x` + common.Bytes2Hex(sig) + `",` + fields + `}`
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		if path == "/api/v1/wallet/campaigns" {
			handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		} else {
			handleWalletOwnerCampaignDispatch(proof, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
		}
		if rec.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, rec.Code, want, rec.Body.String())
		}
	}
	send(http.MethodPost, "/api/v1/wallet/campaigns", `"id":"campaign3944","name":"before","token_id":"token3944","scope":"public","budget_wei":"100"`, http.StatusCreated)
	send(http.MethodPut, "/api/v1/wallet/campaigns/campaign3944", `"id":"campaign3944","name":"after","token_id":"token3944","scope":"public","budget_wei":"200","enabled":true`, http.StatusOK)
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign3944/disable", `"id":"campaign3944"`, http.StatusOK)
	campaign, err := db.GetCampaign(ctx, "campaign3944")
	if err != nil {
		t.Fatal(err)
	}
	if campaign.Enabled || campaign.Name != "after" || campaign.BudgetWei.Cmp(big.NewInt(200)) != 0 {
		t.Fatalf("unexpected durable campaign: %+v", campaign)
	}
	// A fresh valid proof cannot turn an already-disabled campaign into a second mutation.
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign3944/disable", `"id":"campaign3944"`, http.StatusBadRequest)
}
