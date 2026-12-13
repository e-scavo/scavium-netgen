package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// The browser EIP-1193 flow added in 6352/6366 uses these unmodified HTTP
// contracts. This test crosses a real local HTTP listener and a real SQLite
// file, not just a mocked JavaScript fetch callback or in-memory service.
func TestWebWallet6372SignedClaimHTTPAndSQLiteRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wallet-web-6372.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
	server := httptest.NewServer(NewHandler(Dependencies{ReadService: svc}))
	defer server.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	post := func(path string, data any, idempotency string) (int, []byte) {
		t.Helper()
		payload, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL+path, bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if idempotency != "" {
			req.Header.Set("Idempotency-Key", idempotency)
		}
		response, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		var body bytes.Buffer
		if _, err = body.ReadFrom(response.Body); err != nil {
			t.Fatal(err)
		}
		return response.StatusCode, body.Bytes()
	}
	status, body := post("/api/v1/wallet/challenge", map[string]string{"address": address.Hex()}, "")
	if status != http.StatusCreated {
		t.Fatalf("challenge HTTP %d: %s", status, body)
	}
	var challenge faucet.WalletChallengeResponse
	if err := json.Unmarshal(body, &challenge); err != nil {
		t.Fatal(err)
	}
	if challenge.Address != address.Hex() {
		t.Fatalf("unexpected challenge address %+v", challenge)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	claim := map[string]string{"address": address.Hex(), "token_id": "native", "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + common.Bytes2Hex(signature)}
	status, body = post("/api/v1/claim", claim, "browser-6372-once")
	if status != http.StatusAccepted {
		t.Fatalf("signed claim HTTP %d: %s", status, body)
	}
	var created faucet.ClaimResponse
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == "" {
		t.Fatal("missing claim ID")
	}
	status, body = post("/api/v1/claim", claim, "browser-6372-once")
	if status != http.StatusAccepted {
		t.Fatalf("idempotent repeat HTTP %d: %s", status, body)
	}
	var repeated faucet.ClaimResponse
	if err := json.Unmarshal(body, &repeated); err != nil {
		t.Fatal(err)
	}
	if repeated.ID != created.ID {
		t.Fatalf("idempotency mismatch %q %q", created.ID, repeated.ID)
	}
	status, body = post("/api/v1/claim", claim, "browser-6372-replay")
	if status == http.StatusAccepted {
		t.Fatalf("one-time signed proof replay unexpectedly accepted: %s", body)
	}
	server.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	claims, err := reopened.ListClaimsByAddress(context.Background(), address, 10)
	if err != nil || len(claims) != 1 || claims[0].ID != created.ID {
		t.Fatalf("persistent claim list=%+v err=%v", claims, err)
	}
}
