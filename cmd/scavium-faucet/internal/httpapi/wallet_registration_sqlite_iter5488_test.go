package httpapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
)

// Wallet preflight storage failures must remain retryable without consuming
// the signed one-use challenge. Retry after schema recovery must persist once.
func TestWalletRegistration5488SQLiteOutageAndSignedRetry(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "registration5488.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	inspection, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer inspection.Close()
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, store, store, store, func() time.Time { return time.Now().UTC() })
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	challenge, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{
		"owner_address": owner.Hex(), "token_id": "registration5488", "symbol": "RG", "name": "Registration",
		"type": "erc20", "address": "0x2222222222222222222222222222222222222222", "decimals": 18,
		"amount_wei": "1", "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + hex.EncodeToString(sig),
	})
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Dependencies{ReadService: read})
	call := func(want int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/tokens/register", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("HTTP %d want %d response=%s", rec.Code, want, rec.Body.String())
		}
		if want == http.StatusServiceUnavailable {
			if !strings.Contains(rec.Body.String(), "token_registration_unavailable") || strings.Contains(strings.ToLower(rec.Body.String()), "sqlite") || strings.Contains(rec.Body.String(), "reason") {
				t.Fatalf("storage detail disclosed: %s", rec.Body.String())
			}
		}
	}
	// Catalog query fails before wallet challenge consumption.
	if _, err := inspection.Exec(`ALTER TABLE faucet_tokens RENAME TO unavailable_tokens_5488`); err != nil {
		t.Fatal(err)
	}
	call(http.StatusServiceUnavailable)
	for _, query := range []string{`SELECT COUNT(*) FROM token_registrations`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_submit'`} {
		var count int
		if err := inspection.QueryRow(query).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("unexpected registration mutation (%s): %d", query, count)
		}
	}
	if _, err := inspection.Exec(`ALTER TABLE unavailable_tokens_5488 RENAME TO faucet_tokens`); err != nil {
		t.Fatal(err)
	}
	call(http.StatusAccepted)
	call(http.StatusBadRequest)
	var count int
	if err := inspection.QueryRow(`SELECT COUNT(*) FROM token_registrations WHERE token_id='registration5488'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("retry created %d registration rows", count)
	}
}
