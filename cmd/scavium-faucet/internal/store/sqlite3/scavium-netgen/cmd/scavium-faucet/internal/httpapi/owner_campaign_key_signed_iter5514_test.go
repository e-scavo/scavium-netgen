package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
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

// A malformed replay key is a request preflight error. It must not consume
// a signed wallet challenge or persist any campaign, audit or replay record.
func TestOwnerCampaign5514SQLiteInvalidReplayKeyKeepsSignedChallenge(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "owner-key-5514.db")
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
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(privateKey.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
		ID: "token5514", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x0000000000000000000000000000000000005514"),
		Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	challenge, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), privateKey)
	if err != nil {
		t.Fatal(err)
	}
	post := func(key string) *httptest.ResponseRecorder {
		t.Helper()
		payload, _ := json.Marshal(map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": challenge.ID,
			"wallet_signature": "0x" + common.Bytes2Hex(sig), "id": "campaign5514", "name": "signed", "token_id": "token5514",
			"scope": "public", "budget_wei": "100", "enabled": true, "request_key": key})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", strings.NewReader(string(payload)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handleWalletOwnerCampaigns(read, svc, "", nil)(rec, req)
		return rec
	}
	invalid := post("bad,key")
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid: %d %s", invalid.Code, invalid.Body)
	}
	var n int
	for _, query := range []string{
		`SELECT COUNT(*) FROM campaigns WHERE id='campaign5514'`,
		`SELECT COUNT(*) FROM admin_audit_logs WHERE target='campaign5514'`,
		`SELECT COUNT(*) FROM owner_campaign_request_results WHERE request_key='bad,key'`,
	} {
		if err := raw.QueryRowContext(ctx, query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("invalid key persisted %d rows: %s", n, query)
		}
	}
	accepted := post("valid5514")
	if accepted.Code != http.StatusCreated {
		t.Fatalf("retry: %d %s", accepted.Code, accepted.Body)
	}
	replay := post("valid5514")
	if replay.Code != http.StatusUnauthorized {
		t.Fatalf("replay: %d %s", replay.Code, replay.Body)
	}
	for _, query := range []string{
		`SELECT COUNT(*) FROM campaigns WHERE id='campaign5514'`,
		`SELECT COUNT(*) FROM admin_audit_logs WHERE target='campaign5514'`,
		`SELECT COUNT(*) FROM owner_campaign_request_results WHERE request_key='valid5514'`,
	} {
		if err := raw.QueryRowContext(ctx, query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("expected one committed row got %d: %s", n, query)
		}
	}
}
