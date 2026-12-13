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

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestOwnerCampaign4164SignedKeyedCreateDisableReplay(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "keyed.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token4164", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000004"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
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
			t.Fatalf("%s %s: %d want %d: %s", method, path, rec.Code, want, rec.Body.String())
		}
	}
	create := `"id":"campaign4164","name":"test","token_id":"token4164","scope":"public","budget_wei":"100","enabled":true,"request_key":"create4164"`
	send(http.MethodPost, "/api/v1/wallet/campaigns", create, http.StatusCreated)
	send(http.MethodPost, "/api/v1/wallet/campaigns", create, http.StatusCreated)
	send(http.MethodPost, "/api/v1/wallet/campaigns", `"id":"campaign4164","name":"changed","token_id":"token4164","scope":"public","budget_wei":"100","enabled":true,"request_key":"create4164"`, http.StatusConflict)
	disable := `"id":"campaign4164","request_key":"disable4164"`
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign4164/disable", disable, http.StatusOK)
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign4164/disable", disable, http.StatusOK)
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign4164/disable", `"id":"campaign4164","request_key":"create4164"`, http.StatusConflict)
	// Iter4167: invalid keys on PUT must be rejected before Wallet proof is consumed.
	// A subsequent valid request can still use its own fresh challenge.
	send(http.MethodPut, "/api/v1/wallet/campaigns/campaign4164", `"id":"campaign4164","name":"test","token_id":"token4164","scope":"public","budget_wei":"100","enabled":false,"expected_updated_at":"2026-11-28T12:00:00Z","request_key":"   "`, http.StatusBadRequest)
	send(http.MethodPut, "/api/v1/wallet/campaigns/campaign4164", `"id":"campaign4164","name":"test","token_id":"token4164","scope":"public","budget_wei":"100","enabled":false,"expected_updated_at":"2026-11-28T12:00:00Z","request_key":"`+strings.Repeat("x", 129)+`"`, http.StatusBadRequest)
	c, err := db.GetCampaign(ctx, "campaign4164")
	if err != nil {
		t.Fatal(err)
	}
	if c.Enabled {
		t.Fatal("campaign remains enabled")
	}
}
