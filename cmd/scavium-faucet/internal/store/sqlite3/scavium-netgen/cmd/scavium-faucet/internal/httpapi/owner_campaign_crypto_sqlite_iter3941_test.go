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

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// Real ECDSA personal_sign proof, persistent one-use challenge, HTTP mutation,
// admin service and SQLite campaign transaction in one end-to-end local test.
func TestOwnerCampaign3941SignedChallengeHTTPToSQLite(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "signed-campaign.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3941", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000001"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	challenge, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	base := `"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"` + challenge.ID + `","wallet_signature":"0x` + common.Bytes2Hex(sig) + `"`
	payload := `{` + base + `,"id":"campaign3941","name":"signed","token_id":"token3941","scope":"public","budget_wei":"100"}`
	send := func(body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		return rec
	}
	rec := send(payload)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create %d: %s", rec.Code, rec.Body.String())
	}
	c, err := db.GetCampaign(ctx, "campaign3941")
	if err != nil || c.Name != "signed" {
		t.Fatalf("campaign %+v err %v", c, err)
	}
	rec = send(payload)
	if rec.Code < 400 {
		t.Fatalf("challenge replay accepted %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := db.GetCampaign(ctx, "campaign3941"); err != nil {
		t.Fatal(err)
	}
	if !json.Valid(rec.Body.Bytes()) {
		t.Fatalf("invalid replay JSON: %s", rec.Body.String())
	}
}

// Invalid ECDSA signatures must not consume the persisted challenge; a valid
// signature can subsequently perform the mutation, but cannot be replayed.
func TestOwnerCampaign3942InvalidSignatureThenValid(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "signed-retry.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	wrongKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3942", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000002"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	challenge, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	send := func(keySignature string) *httptest.ResponseRecorder {
		t.Helper()
		body := `{"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"` + challenge.ID + `","wallet_signature":"` + keySignature + `","id":"campaign3942","name":"signed","token_id":"token3942","scope":"public","budget_wei":"100"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		return rec
	}
	wrong, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), wrongKey)
	if err != nil {
		t.Fatal(err)
	}
	rec := send("0x" + common.Bytes2Hex(wrong))
	if rec.Code < 400 {
		t.Fatalf("invalid signature accepted %d", rec.Code)
	}
	if _, err := db.GetCampaign(ctx, "campaign3942"); err == nil {
		t.Fatal("invalid signature created campaign")
	}
	correct, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	rec = send("0x" + common.Bytes2Hex(correct))
	if rec.Code != http.StatusCreated {
		t.Fatalf("valid signature %d: %s", rec.Code, rec.Body.String())
	}
	rec = send("0x" + common.Bytes2Hex(correct))
	if rec.Code < 400 {
		t.Fatalf("replay accepted %d", rec.Code)
	}
}
