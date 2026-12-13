package httpapi

import (
	"context"
	"encoding/json"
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

func TestIter5793SignedProofSurvivesBusinessRejectionAndCannotEnumerateWithoutSignature(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "owner-business-5793.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	sign := func() (string, string) {
		t.Helper()
		challenge, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return challenge.ID, "0x" + common.Bytes2Hex(sig)
	}
	payload := func(challenge, sig, id string) string {
		t.Helper()
		b, err := json.Marshal(map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": challenge, "wallet_signature": sig, "id": id, "name": "owner campaign", "token_id": "token5793", "scope": "public", "budget_wei": "10", "enabled": true})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	challenge, sig := sign()
	original := payload(challenge, sig, "campaign5793")
	failed := sendOwner5500(t, read, svc, http.MethodPost, "/api/v1/wallet/campaigns", original, nil)
	if failed.Code != http.StatusBadRequest {
		t.Fatalf("missing token %d %s", failed.Code, failed.Body)
	}
	if _, err := db.GetWalletChallenge(ctx, challenge, owner, time.Now()); err != nil {
		t.Fatalf("preflight burned challenge: %v", err)
	}
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5793", Symbol: "T", Name: "Owner", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005793"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	good := sendOwner5500(t, read, svc, http.MethodPost, "/api/v1/wallet/campaigns", original, nil)
	if good.Code != http.StatusCreated {
		t.Fatalf("retry after token added %d %s", good.Code, good.Body)
	}
	duplicateChallenge, duplicateSig := sign()
	duplicate := sendOwner5500(t, read, svc, http.MethodPost, "/api/v1/wallet/campaigns", payload(duplicateChallenge, duplicateSig, "campaign5793"), nil)
	if duplicate.Code != http.StatusBadRequest {
		t.Fatalf("duplicate %d %s", duplicate.Code, duplicate.Body)
	}
	if _, err := db.GetWalletChallenge(ctx, duplicateChallenge, owner, time.Now()); err != nil {
		t.Fatalf("duplicate burned challenge: %v", err)
	}
	invalid := sendOwner5500(t, read, svc, http.MethodPost, "/api/v1/wallet/campaigns", payload(duplicateChallenge, "0x00", "campaign5793"), nil)
	invalidOther := sendOwner5500(t, read, svc, http.MethodPost, "/api/v1/wallet/campaigns", payload(duplicateChallenge, "0x00", "unknown5793"), nil)
	if invalid.Code != http.StatusUnauthorized || invalidOther.Code != http.StatusUnauthorized || invalid.Body.String() != invalidOther.Body.String() {
		t.Fatalf("authorization oracle: existing=%d %s missing=%d %s", invalid.Code, invalid.Body, invalidOther.Code, invalidOther.Body)
	}
	second := sendOwner5500(t, read, svc, http.MethodPost, "/api/v1/wallet/campaigns", payload(duplicateChallenge, duplicateSig, "campaign5793b"), nil)
	if second.Code != http.StatusCreated {
		t.Fatalf("new campaign after duplicate %d %s", second.Code, second.Body)
	}
	rows, err := db.ListCampaignsByOwner(ctx, owner, 10, 0)
	if err != nil || len(rows) != 2 {
		t.Fatalf("campaign rows=%d err=%v", len(rows), err)
	}
}
