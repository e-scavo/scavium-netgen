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

	"github.com/ethereum/go-ethereum/common"
)

// A client can lose the HTTP response after the claim was committed. Repeating
// the exact request with its original browser key must return the same durable
// claim, never a second reservation. The JavaScript 6393 test covers key reuse.
func TestPublicClaimRetry6395HTTPPersistedResponseLost(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "claim-retry.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitIPPerHour: 100, RateLimitAddrPerDay: 100, CooldownSeconds: 3600}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
	server := httptest.NewServer(NewHandler(Dependencies{ReadService: svc}))
	defer server.Close()
	address := "0x1111111111111111111111111111111111111111"
	post := func(addr, key string) (int, faucet.ClaimResponse) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"address": addr, "token_id": "native"})
		request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL+"/api/v1/claim", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Idempotency-Key", key)
		response, err := server.Client().Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		var result faucet.ClaimResponse
		if response.StatusCode == http.StatusAccepted {
			if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}
		} else {
			var issue map[string]any
			_ = json.NewDecoder(response.Body).Decode(&issue)
			t.Logf("claim returned HTTP %d: %+v", response.StatusCode, issue)
		}
		return response.StatusCode, result
	}
	code, created := post(address, "web-6395-stable")
	if code != http.StatusAccepted || created.ID == "" {
		t.Fatalf("first status=%d claim=%+v", code, created)
	}
	// The browser never received the response. A retry must reuse the key.
	code, replayed := post(address, "web-6395-stable")
	if code != http.StatusAccepted || created.ID != replayed.ID {
		t.Fatalf("retry status=%d first=%s again=%s", code, created.ID, replayed.ID)
	}
	// Changing address with the same key is never a replay of the same identity.
	code, _ = post("0x2222222222222222222222222222222222222222", "web-6395-stable")
	if code == http.StatusAccepted {
		t.Fatal("same key accepted for different address")
	}
	claims, err := db.ListClaimsByAddress(context.Background(), common.HexToAddress(address), 10)
	if err != nil || len(claims) != 1 || claims[0].ID != created.ID {
		t.Fatalf("ledger rows=%d err=%v", len(claims), err)
	}
}
