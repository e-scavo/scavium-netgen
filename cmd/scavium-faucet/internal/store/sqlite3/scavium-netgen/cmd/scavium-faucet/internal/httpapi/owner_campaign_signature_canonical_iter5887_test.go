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

func TestIter5887HTTPHighSWalletProofPreservesChallengeThenCanonicalCommit(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "owner5887.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pk, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(pk.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5887", Symbol: "OWN", Name: "Owner", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005887"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	challenge, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), pk)
	if err != nil {
		t.Fatal(err)
	}
	malleable := append([]byte(nil), canonical...)
	high := new(big.Int).Sub(crypto.S256().Params().N, new(big.Int).SetBytes(malleable[32:64]))
	high.FillBytes(malleable[32:64])
	malleable[64] ^= 1
	send := func(sig []byte) int {
		t.Helper()
		data, err := json.Marshal(map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig), "id": "campaign5887", "name": "signed", "token_id": "token5887", "scope": "public", "budget_wei": "10", "enabled": true, "request_key": "key5887"})
		if err != nil {
			t.Fatal(err)
		}
		rec := sendOwner5500(t, read, svc, http.MethodPost, "/api/v1/wallet/campaigns", string(data), nil)
		return rec.Code
	}
	if code := send(malleable); code != http.StatusUnauthorized {
		t.Fatalf("high-S HTTP status=%d; expected 401", code)
	}
	if _, err := db.GetWalletChallenge(ctx, challenge.ID, owner, time.Now()); err != nil {
		t.Fatalf("high-S HTTP consumed challenge: %v", err)
	}
	if _, err := db.GetCampaign(ctx, "campaign5887"); err == nil {
		t.Fatal("high-S HTTP mutated campaign")
	}
	if code := send(canonical); code != http.StatusCreated {
		t.Fatalf("canonical HTTP status=%d; expected 201", code)
	}
	if code := send(canonical); code != http.StatusUnauthorized {
		t.Fatalf("consumed proof HTTP status=%d; expected 401", code)
	}
}
