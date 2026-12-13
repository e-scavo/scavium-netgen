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

// PX5.3: an independently authenticated wallet cannot mutate another owner's campaign.
func TestOwnerCampaign3960CrossOwnerSignedMutations(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "cross-owner.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ownerKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	strangerKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(ownerKey.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3960", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000060"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	sign := func(keyIndex int, fields string) string {
		t.Helper()
		key := ownerKey
		if keyIndex == 1 {
			key = strangerKey
		}
		address := crypto.PubkeyToAddress(key.PublicKey)
		ch, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: address})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return `{"owner_address":"` + address.Hex() + `","wallet_challenge_id":"` + ch.ID + `","wallet_signature":"0x` + common.Bytes2Hex(sig) + `",` + fields + `}`
	}
	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		if path == "/api/v1/wallet/campaigns" {
			handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		} else {
			handleWalletOwnerCampaignDispatch(proof, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
		}
		return rec
	}
	create := call(http.MethodPost, "/api/v1/wallet/campaigns", sign(0, `"id":"campaign3960","name":"original","token_id":"token3960","scope":"public","budget_wei":"100","enabled":true`))
	if create.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	for _, tc := range []struct{ method, path, fields string }{
		{http.MethodPut, "/api/v1/wallet/campaigns/campaign3960", `"id":"campaign3960","name":"hijacked","token_id":"token3960","scope":"public","budget_wei":"999","enabled":true`},
		{http.MethodPost, "/api/v1/wallet/campaigns/campaign3960/disable", `"id":"campaign3960"`},
	} {
		rec := call(tc.method, tc.path, sign(1, tc.fields))
		if rec.Code >= 200 && rec.Code < 300 {
			t.Fatalf("cross-owner mutation accepted: %s %d %s", tc.path, rec.Code, rec.Body.String())
		}
	}
	// Both unauthorized signed requests must leave the durable campaign untouched.
	campaigns, err := svc.ListOwnerCampaigns(ctx, owner, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(campaigns) != 1 || campaigns[0].Name != "original" || !campaigns[0].Enabled || campaigns[0].BudgetWei.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("cross-owner mutation changed persisted campaign: %+v", campaigns)
	}
	// Original owner can still update the campaign after both rejected attempts.
	valid := call(http.MethodPut, "/api/v1/wallet/campaigns/campaign3960", sign(0, `"id":"campaign3960","name":"original-updated","token_id":"token3960","scope":"public","budget_wei":"100","enabled":true`))
	if valid.Code != http.StatusOK {
		t.Fatalf("legitimate update after rejected cross-owner attempts: %d %s", valid.Code, valid.Body.String())
	}
}
