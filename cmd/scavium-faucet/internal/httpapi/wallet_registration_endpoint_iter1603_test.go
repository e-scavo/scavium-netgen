package httpapi

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// TestWalletRegistrationHTTP1603 proves the public HTTP endpoint accepts a
// signed wallet challenge and rejects replay without creating another entry.
func TestWalletRegistrationHTTP1603(t *testing.T) {
	read := faucet.NewInMemoryReadService(configDefaults())
	handler := NewHandler(Dependencies{ReadService: read})
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	challenge, err := read.CreateWalletChallenge(context.Background(), faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"owner_address": owner.Hex(), "token_id": "http1603", "symbol": "HT", "name": "HTTP token", "type": "erc20", "address": "0x3333333333333333333333333333333333333333", "decimals": 18, "amount_wei": "100", "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + hex.EncodeToString(signature)}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/tokens/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		want := http.StatusAccepted
		if i == 1 {
			want = http.StatusBadRequest
		}
		if rec.Code != want {
			t.Fatalf("attempt %d status %d want %d: %s", i, rec.Code, want, rec.Body.String())
		}
	}
}

// TestWalletRegistrationHTTPGuards1604 ensures registration cannot bypass
// HTTP method, content type, or configured wallet-origin restrictions.
func TestWalletRegistrationHTTPGuards1604(t *testing.T) {
	handler := NewHandler(Dependencies{ReadService: faucet.NewInMemoryReadService(configDefaults()), WalletAllowedOrigins: []string{"https://wallet.example"}})
	cases := []struct {
		name, method, origin, contentType string
		want                              int
	}{
		{"method", http.MethodGet, "https://wallet.example", "application/json", http.StatusMethodNotAllowed},
		{"origin", http.MethodPost, "https://other.example", "application/json", http.StatusForbidden},
		{"content-type", http.MethodPost, "https://wallet.example", "text/plain", http.StatusUnsupportedMediaType},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/v1/wallet/tokens/register", bytes.NewBufferString("{}"))
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Content-Type", tc.contentType)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status %d want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}
