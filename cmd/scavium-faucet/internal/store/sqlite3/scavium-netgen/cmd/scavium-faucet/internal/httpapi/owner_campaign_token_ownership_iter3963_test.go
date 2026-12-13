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

// PX5.3: ownership is checked at the SQLite mutation boundary, not only when
// issuing the wallet challenge. Token reassignment invalidates an old owner's
// otherwise valid signature without persisting an unauthorized campaign/audit.
func TestOwnerCampaign3963TokenReassignmentRejectsOldOwner(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ownership.db")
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
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3963", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000063"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: oldOwner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	send := func(keyIndex int, id string) *httptest.ResponseRecorder {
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
		body := `{"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"` + ch.ID + `","wallet_signature":"0x` + common.Bytes2Hex(sig) + `","id":"` + id + `","name":"test","token_id":"token3963","scope":"public","budget_wei":"100","enabled":true}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		return rec
	}
	if _, err := raw.ExecContext(ctx, "UPDATE faucet_tokens SET owner_address=? WHERE id=?", newOwner.Hex(), "token3963"); err != nil {
		t.Fatal(err)
	}
	denied := send(0, "campaign3963-denied")
	if denied.Code >= 200 && denied.Code < 300 {
		t.Fatalf("previous owner accepted after reassignment: %d %s", denied.Code, denied.Body.String())
	}
	var count int
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM campaigns WHERE id=?", "campaign3963-denied").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("unauthorized campaign persisted")
	}
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=?", "campaign3963-denied").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("unauthorized audit persisted")
	}
	accepted := send(1, "campaign3963-accepted")
	if accepted.Code != http.StatusCreated {
		t.Fatalf("new owner create: %d %s", accepted.Code, accepted.Body.String())
	}
	campaigns, err := svc.ListOwnerCampaigns(ctx, newOwner, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(campaigns) != 1 || campaigns[0].ID != "campaign3963-accepted" {
		t.Fatalf("unexpected new owner campaigns: %+v", campaigns)
	}
	oldCampaigns, err := svc.ListOwnerCampaigns(ctx, oldOwner, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(oldCampaigns) != 0 {
		t.Fatalf("old owner sees campaigns: %+v", oldCampaigns)
	}
}

// A token ownership transfer must revoke the previous wallet's ability to
// update or disable campaigns already created against that token.
func TestOwnerCampaign3964TransferRevokesExistingCampaignMutations(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "transfer.db")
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
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	other, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	newOwner := crypto.PubkeyToAddress(other.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3964", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000064"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	send := func(method, path, fields string) *httptest.ResponseRecorder {
		t.Helper()
		ch, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		body := `{"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"` + ch.ID + `","wallet_signature":"0x` + common.Bytes2Hex(sig) + `",` + fields + `}`
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		if method == http.MethodPost && path == "/api/v1/wallet/campaigns" {
			handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		} else {
			handleWalletOwnerCampaignDispatch(proof, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
		}
		return rec
	}
	create := send(http.MethodPost, "/api/v1/wallet/campaigns", `"id":"campaign3964","name":"original","token_id":"token3964","scope":"public","budget_wei":"100","enabled":true`)
	if create.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	if _, err := raw.ExecContext(ctx, "UPDATE faucet_tokens SET owner_address=? WHERE id=?", newOwner.Hex(), "token3964"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ method, path, fields string }{
		{http.MethodPut, "/api/v1/wallet/campaigns/campaign3964", `"id":"campaign3964","name":"hijacked","token_id":"token3964","scope":"public","budget_wei":"999","enabled":true`},
		{http.MethodPost, "/api/v1/wallet/campaigns/campaign3964/disable", `"id":"campaign3964"`},
	} {
		rec := send(tc.method, tc.path, tc.fields)
		if rec.Code >= 200 && rec.Code < 300 {
			t.Fatalf("old owner mutation after transfer accepted: %s %d", tc.path, rec.Code)
		}
	}
	campaign, err := db.GetCampaign(ctx, "campaign3964")
	if err != nil {
		t.Fatal(err)
	}
	if campaign.Name != "original" || !campaign.Enabled || campaign.BudgetWei.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("mutation after transfer: %+v", campaign)
	}
	var count int
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action IN ('campaign_update','campaign_disable')", "campaign3964").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("unauthorized audit rows: %d", count)
	}
}
