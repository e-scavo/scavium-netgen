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
func TestOwnerCampaign3970DisabledTokenCannotDisableCampaign(t *testing.T) {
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
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3970", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000066"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: oldOwner, Source: "wallet_registration"})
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
	create := call(0, http.MethodPost, "/api/v1/wallet/campaigns", `"id":"campaign3970-old","name":"original","token_id":"token3970","scope":"public","budget_wei":"100","enabled":true`)
	if create.Code != http.StatusCreated {
		t.Fatalf("initial create: %d %s", create.Code, create.Body.String())
	}
	if _, err := raw.ExecContext(ctx, "UPDATE faucet_tokens SET owner_address=? WHERE id=?", newOwner.Hex(), "token3970"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ method, url, fields string }{
		{http.MethodPut, "/api/v1/wallet/campaigns/campaign3970-old", `"id":"campaign3970-old","name":"hijacked","token_id":"token3970","scope":"public","budget_wei":"999","enabled":true`},
		{http.MethodPost, "/api/v1/wallet/campaigns/campaign3970-old/disable", `"id":"campaign3970-old"`},
	} {
		denied := call(1, tc.method, tc.url, tc.fields)
		if denied.Code >= 200 && denied.Code < 300 {
			t.Fatalf("new owner hijacked historical campaign: %d %s", denied.Code, denied.Body.String())
		}
	}
	existing, err := db.GetCampaign(ctx, "campaign3970-old")
	if err != nil {
		t.Fatal(err)
	}
	if existing.OwnerAddress != oldOwner || existing.Name != "original" || !existing.Enabled || existing.BudgetWei.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("historical campaign modified: %+v", existing)
	}
	var count int
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action IN ('campaign_update','campaign_disable')", "campaign3970-old").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("unauthorized audit records: %d", count)
	}
	fresh := call(1, http.MethodPost, "/api/v1/wallet/campaigns", `"id":"campaign3970-new","name":"new","token_id":"token3970","scope":"public","budget_wei":"50","enabled":true`)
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
	if len(oldList) != 0 || len(newList) != 1 || newList[0].ID != "campaign3970-new" {
		t.Fatalf("historical owner isolation lost: old=%+v new=%+v", oldList, newList)
	}
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_create'", "campaign3970-new").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("new campaign creation audit count: %d", count)
	}
	// Disabled tokens must not authorize owner mutations even if the wallet
	// remains the stored token and campaign owner.
	if _, err := raw.ExecContext(ctx, "UPDATE faucet_tokens SET owner_address=?, enabled=0 WHERE id=?", oldOwner.Hex(), "token3970"); err != nil {
		t.Fatal(err)
	}
	// Iter3972: a disabled source token must also reject updates, even if
	// the destination token is the same token and the wallet still owns it.
	blockedUpdate := call(0, http.MethodPut, "/api/v1/wallet/campaigns/campaign3970-old", `"id":"campaign3970-old","name":"disabled-token-hijack","token_id":"token3970","scope":"public","budget_wei":"999","enabled":true`)
	if blockedUpdate.Code >= 200 && blockedUpdate.Code < 300 {
		t.Fatalf("disabled source token authorized update: %d %s", blockedUpdate.Code, blockedUpdate.Body.String())
	}
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'", "campaign3970-old").Scan(&count); err != nil || count != 0 {
		t.Fatalf("disabled source token produced update audit: count=%d err=%v", count, err)
	}
	// Iter4115: disabling is a risk-reducing operation. The current campaign
	// and token owner may disable a campaign even if its token is inactive;
	// an inactive token still cannot authorize updates or creation.
	blocked := call(0, http.MethodPost, "/api/v1/wallet/campaigns/campaign3970-old/disable", `"id":"campaign3970-old"`)
	if blocked.Code != http.StatusOK {
		t.Fatalf("current owner cannot disable inactive-token campaign: %d %s", blocked.Code, blocked.Body.String())
	}
	unchanged, err := db.GetCampaign(ctx, "campaign3970-old")
	if err != nil || unchanged.Enabled {
		t.Fatalf("inactive-token campaign not disabled: %+v %v", unchanged, err)
	}
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable'", "campaign3970-old").Scan(&count); err != nil || count != 1 {
		t.Fatalf("inactive-token disable audit: count=%d err=%v", count, err)
	}
	// A repeated disable must not create another audit.
	replayed := call(0, http.MethodPost, "/api/v1/wallet/campaigns/campaign3970-old/disable", `"id":"campaign3970-old"`)
	if replayed.Code >= 200 && replayed.Code < 300 {
		t.Fatalf("duplicate disable unexpectedly succeeded: %d", replayed.Code)
	}
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable'", "campaign3970-old").Scan(&count); err != nil || count != 1 {
		t.Fatalf("duplicate disable audit: count=%d err=%v", count, err)
	}
	// Iter3973: re-enabling the same token restores the legitimate owner's
	// ability to update the existing campaign, without changing its ownership.
	if _, err := raw.ExecContext(ctx, "UPDATE faucet_tokens SET enabled=1 WHERE id=?", "token3970"); err != nil {
		t.Fatal(err)
	}
	recovered := call(0, http.MethodPut, "/api/v1/wallet/campaigns/campaign3970-old", `"id":"campaign3970-old","name":"restored","token_id":"token3970","scope":"public","budget_wei":"120","enabled":true`)
	if recovered.Code < 200 || recovered.Code >= 300 {
		t.Fatalf("re-enabled token failed to restore update: %d %s", recovered.Code, recovered.Body.String())
	}
	updated, err := db.GetCampaign(ctx, "campaign3970-old")
	if err != nil || updated.Name != "restored" || updated.OwnerAddress != oldOwner || updated.BudgetWei.Cmp(big.NewInt(120)) != 0 {
		t.Fatalf("restored token update not durable: %+v %v", updated, err)
	}
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'", "campaign3970-old").Scan(&count); err != nil || count != 1 {
		t.Fatalf("restored update audit count=%d err=%v", count, err)
	}
	// Iter4116: exercise CAS through the real signed wallet HTTP request,
	// including an obsolete version and the absence of an audit on conflict.
	var version string
	if err := raw.QueryRowContext(ctx, "SELECT updated_at FROM campaigns WHERE id=?", "campaign3970-old").Scan(&version); err != nil {
		t.Fatal(err)
	}
	casFields := `"id":"campaign3970-old","name":"cas-updated","token_id":"token3970","scope":"public","budget_wei":"125","enabled":true,"expected_updated_at":"` + version + `"`
	casOK := call(0, http.MethodPut, "/api/v1/wallet/campaigns/campaign3970-old", casFields)
	if casOK.Code != http.StatusOK {
		t.Fatalf("CAS HTTP update: %d %s", casOK.Code, casOK.Body.String())
	}
	stale := call(0, http.MethodPut, "/api/v1/wallet/campaigns/campaign3970-old", casFields)
	if stale.Code != http.StatusConflict || !strings.Contains(stale.Body.String(), "campaign_version_conflict") {
		t.Fatalf("stale CAS HTTP response: %d %s", stale.Code, stale.Body.String())
	}
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'", "campaign3970-old").Scan(&count); err != nil || count != 2 {
		t.Fatalf("CAS HTTP audit count=%d err=%v", count, err)
	}
}
