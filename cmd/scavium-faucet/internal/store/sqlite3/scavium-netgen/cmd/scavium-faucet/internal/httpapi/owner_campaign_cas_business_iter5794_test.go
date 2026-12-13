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

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestIter5794StaleUnkeyedCASDoesNotBurnOwnerWalletProof(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "owner-cas-5794.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5794", Symbol: "T", Name: "Owner", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005794"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	svc := admin.NewSQLiteReadAdminService(db)
	camp, err := svc.CreateOwnerCampaign(ctx, owner, admin.CampaignRequest{ID: "campaign5794", Name: "Initial", TokenID: "token5794", Scope: "public", Enabled: true}, owner.Hex())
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
	payload := func(version string) string {
		t.Helper()
		b, err := json.Marshal(map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig), "id": camp.ID, "name": "Updated", "token_id": "token5794", "scope": "public", "enabled": true, "expected_updated_at": version})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	stale := sendOwner5500(t, read, svc, http.MethodPut, "/api/v1/wallet/campaigns/campaign5794", payload("2025-01-01T00:00:00Z"), nil)
	if stale.Code != http.StatusConflict {
		t.Fatalf("stale status=%d body=%s", stale.Code, stale.Body)
	}
	if _, err := db.GetWalletChallenge(ctx, challenge.ID, owner, time.Now()); err != nil {
		t.Fatalf("stale CAS burned proof: %v", err)
	}
	good := sendOwner5500(t, read, svc, http.MethodPut, "/api/v1/wallet/campaigns/campaign5794", payload(camp.UpdatedAt.In(time.FixedZone("offset+02", 2*60*60)).Format(time.RFC3339Nano)), nil)
	if good.Code != http.StatusOK {
		t.Fatalf("current CAS status=%d body=%s", good.Code, good.Body)
	}
}
