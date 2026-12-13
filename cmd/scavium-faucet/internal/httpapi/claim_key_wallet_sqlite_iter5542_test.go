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
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Invalid/repeated payout recovery keys must be rejected before a signed
// one-use challenge is consumed. A corrected request must commit atomically.
func TestClaim5542SignedWalletInvalidKeyRetrySQLite(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "claim-5542.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
	h := NewHandler(Dependencies{ReadService: svc})
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	send := func(route string, payload []byte, keys ...string) (int, []byte) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, route, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		for _, k := range keys {
			req.Header.Add(idempotencyKeyHeader, k)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.Bytes()
	}
	addressJSON, _ := json.Marshal(map[string]string{"address": address.Hex()})
	status, response := send("/api/v1/wallet/challenge", addressJSON)
	if status != http.StatusCreated {
		t.Fatalf("challenge %d: %s", status, response)
	}
	var challenge faucet.WalletChallengeResponse
	if err := json.Unmarshal(response, &challenge); err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	claimJSON, _ := json.Marshal(map[string]string{"address": address.Hex(), "token_id": "native", "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig)})
	for i, invalid := range [][]string{{"one", "two"}, {"bad,key"}, {"clé"}, {strings.Repeat("q", 129)}, {""}} {
		route := "/api/v1/claim"
		if i%2 == 1 {
			route = "/api/v1/faucet/claim"
		}
		status, body := send(route, claimJSON, invalid...)
		if status != http.StatusBadRequest || !bytes.Contains(body, []byte("invalid_request_key")) {
			t.Fatalf("invalid keys %q: HTTP %d %s", invalid, status, body)
		}
		claims, err := db.ListClaimsByAddress(ctx, address, 10)
		if err != nil || len(claims) != 0 {
			t.Fatalf("rejected signed request mutated claims=%d err=%v", len(claims), err)
		}
	}
	status, response = send("/api/v1/faucet/claim", claimJSON, "fixed-5542-key")
	if status != http.StatusAccepted {
		t.Fatalf("corrected signed claim %d: %s", status, response)
	}
	var first faucet.ClaimResponse
	if err := json.Unmarshal(response, &first); err != nil {
		t.Fatal(err)
	}
	status, response = send("/api/v1/claim", claimJSON, "fixed-5542-key")
	var replay faucet.ClaimResponse
	if status != http.StatusAccepted {
		t.Fatalf("idempotent replay %d: %s", status, response)
	}
	if err := json.Unmarshal(response, &replay); err != nil {
		t.Fatal(err)
	}
	if replay.ID != first.ID {
		t.Fatalf("replay changed claim: %s -> %s", first.ID, replay.ID)
	}
	status, response = send("/api/v1/claim", claimJSON, "different-5542-key")
	if status == http.StatusAccepted {
		t.Fatalf("one-use signed proof accepted twice: %s", response)
	}
	claims, err := db.ListClaimsByAddress(ctx, address, 10)
	if err != nil || len(claims) != 1 {
		t.Fatalf("single-claim contract failed claims=%d err=%v", len(claims), err)
	}
}
