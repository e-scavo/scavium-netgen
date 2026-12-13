package httpapi

import (
	"context"
	"database/sql"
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

// A token transfer must not silently transfer ownership of campaigns created
// by the previous wallet: the new owner may create fresh campaigns, but cannot
// mutate old campaigns whose owner_address is still the previous wallet.
func TestOwnerCampaign3969ReturnTransferRestoresHistoricalAccess(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "transfer-historical.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	oldKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	newKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	oldOwner := crypto.PubkeyToAddress(oldKey.PublicKey)
	newOwner := crypto.PubkeyToAddress(newKey.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3969", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000066"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: oldOwner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	call := func(keyIndex int, method, url, fields string) *httptest.ResponseRecorder {
		t.Helper()
		key := oldKey
		if keyIndex == 1 {
			key = newKey
		}
		owner := crypto.PubkeyToAddress(key.PublicKey)
		ch, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		body := `{"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"` + ch.ID + `","wallet_signature":"0x` + common.Bytes2Hex(sig) + `",` + fields + `}`
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		if url == "/api/v1/wallet/campaigns" {
			handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		} else {
			handleWalletOwnerCampaignDispatch(proof, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
		}
		return rec
	}
	create := call(0, http.MethodPost, "/api/v1/wallet/campaigns", `"id":"campaign3969-old","name":"original","token_id":"token3969","scope":"public","budget_wei":"100","enabled":true`)
	if create.Code != http.StatusCreated {
		t.Fatalf("initial create: %d %s", create.Code, create.Body.String())
	}
	if _, err := raw.ExecContext(ctx, "UPDATE faucet_tokens SET owner_address=? WHERE id=?", newOwner.Hex(), "token3969"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ method, url, fields string }{
		{http.MethodPut, "/api/v1/wallet/campaigns/campaign3969-old", `"id":"campaign3969-old","name":"hijacked","token_id":"token3969","scope":"public","budget_wei":"999","enabled":true`},
		{http.MethodPost, "/api/v1/wallet/campaigns/campaign3969-old/disable", `"id":"campaign3969-old"`},
	} {
		denied := call(1, tc.method, tc.url, tc.fields)
		if denied.Code >= 200 && denied.Code < 300 {
			t.Fatalf("new owner hijacked historical campaign: %d %s", denied.Code, denied.Body.String())
		}
	}
	existing, err := db.GetCampaign(ctx, "campaign3969-old")
	if err != nil {
		t.Fatal(err)
	}
	if existing.OwnerAddress != oldOwner || existing.Name != "original" || !existing.Enabled || existing.BudgetWei.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("historical campaign modified: %+v", existing)
	}
	var count int
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action IN ('campaign_update','campaign_disable')", "campaign3969-old").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("unauthorized audit records: %d", count)
	}
	fresh := call(1, http.MethodPost, "/api/v1/wallet/campaigns", `"id":"campaign3969-new","name":"new","token_id":"token3969","scope":"public","budget_wei":"50","enabled":true`)
	if fresh.Code != http.StatusCreated {
		t.Fatalf("new owner cannot create fresh campaign: %d %s", fresh.Code, fresh.Body.String())
	}
	// Historical campaigns remain durable but are hidden from both owners
	// after transfer; the new wallet sees only its freshly created campaign.
	oldList, err := svc.ListOwnerCampaigns(ctx, oldOwner, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	newList, err := svc.ListOwnerCampaigns(ctx, newOwner, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(oldList) != 0 || len(newList) != 1 || newList[0].ID != "campaign3969-new" {
		t.Fatalf("historical owner isolation lost: old=%+v new=%+v", oldList, newList)
	}
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_create'", "campaign3969-new").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("new campaign creation audit count: %d", count)
	}
	// Return the token to its original owner. Historical campaign ownership
	// remains immutable and should become manageable again by that wallet.
	if _, err := raw.ExecContext(ctx, "UPDATE faucet_tokens SET owner_address=? WHERE id=?", oldOwner.Hex(), "token3969"); err != nil {
		t.Fatal(err)
	}
	oldAgain, err := svc.ListOwnerCampaigns(ctx, oldOwner, 10, 0)
	if err != nil || len(oldAgain) != 1 || oldAgain[0].ID != "campaign3969-old" {
		t.Fatalf("historical campaign not restored: campaigns=%+v err=%v", oldAgain, err)
	}
	newAgain, err := svc.ListOwnerCampaigns(ctx, newOwner, 10, 0)
	if err != nil || len(newAgain) != 0 {
		t.Fatalf("transferred owner retained campaign access: campaigns=%+v err=%v", newAgain, err)
	}
	restored := call(0, http.MethodPut, "/api/v1/wallet/campaigns/campaign3969-old", `"id":"campaign3969-old","name":"restored","token_id":"token3969","scope":"public","budget_wei":"101","enabled":true`)
	if restored.Code != http.StatusOK {
		t.Fatalf("original owner cannot update after return: %d %s", restored.Code, restored.Body.String())
	}
	deniedAgain := call(1, http.MethodPost, "/api/v1/wallet/campaigns/campaign3969-new/disable", `"id":"campaign3969-new"`)
	if deniedAgain.Code >= 200 && deniedAgain.Code < 300 {
		t.Fatalf("former owner disabled campaign after return: %d %s", deniedAgain.Code, deniedAgain.Body.String())
	}
}
