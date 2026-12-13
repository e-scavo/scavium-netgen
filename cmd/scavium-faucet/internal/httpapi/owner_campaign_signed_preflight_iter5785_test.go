package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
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

// A real signature must survive a deterministic capability rejection and
// authorize a subsequent supported atomic operation exactly once.
func TestIter5785SignedOwnerChallengeSurvivesUnsupportedAdapterAndIsSingleUse(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "owner-capability-5785.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	tokenID := "owner-token-5785"
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
		ID: tokenID, Symbol: "OW", Name: "Owner", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x0000000000000000000000000000000000005785"),
		Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	challenge, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{
		"owner_address": owner.Hex(), "wallet_challenge_id": challenge.ID,
		"wallet_signature": "0x" + common.Bytes2Hex(sig), "id": "campaign5785",
		"name": "Signed campaign", "token_id": tokenID, "scope": "public", "budget_wei": "10",
		"enabled": true, "request_key": "owner-key5785",
	})
	if err != nil {
		t.Fatal(err)
	}
	failed := sendOwner5500(t, read, admin.NewInMemoryAdminService(), http.MethodPost, "/api/v1/wallet/campaigns", string(payload), nil)
	if failed.Code != http.StatusServiceUnavailable {
		t.Fatalf("unsupported status=%d body=%s", failed.Code, failed.Body)
	}
	if _, err := db.GetWalletChallenge(ctx, challenge.ID, owner, time.Now()); err != nil {
		t.Fatalf("proof consumed on unsupported operation: %v", err)
	}
	good := sendOwner5500(t, read, admin.NewSQLiteReadAdminService(db), http.MethodPost, "/api/v1/wallet/campaigns", string(payload), nil)
	if good.Code != http.StatusCreated {
		t.Fatalf("supported status=%d body=%s", good.Code, good.Body)
	}
	if _, err := db.GetWalletChallenge(ctx, challenge.ID, owner, time.Now()); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("committed proof unexpectedly reusable: %v", err)
	}
	replay := sendOwner5500(t, read, admin.NewSQLiteReadAdminService(db), http.MethodPost, "/api/v1/wallet/campaigns", string(payload), nil)
	if replay.Code != http.StatusUnauthorized {
		t.Fatalf("consumed proof replay=%d %s", replay.Code, replay.Body)
	}
	campaigns, err := db.ListCampaignsByOwner(ctx, owner, 10, 0)
	if err != nil || len(campaigns) != 1 || campaigns[0].ID != "campaign5785" {
		t.Fatalf("expected exactly one owner campaign, n=%d err=%v", len(campaigns), err)
	}
}
