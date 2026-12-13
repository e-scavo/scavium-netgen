package httpapi

import (
	"bytes"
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

// A temporary SQLite outage when creating a wallet challenge must be
// recoverable; no phantom issued challenge should enter the durable store.
// Once recovered, the challenge must work in the signed token-registration
// endpoint and its replay must fail, keeping the complete wallet API usable.
func TestWalletChallenge5493SQLiteOutageRecoveryAndSignedRegistration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wallet5493.db")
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
	handler := NewHandler(Dependencies{ReadService: read})
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	requestBody, _ := json.Marshal(map[string]string{"address": owner.Hex()})
	post := func(path string, data []byte, want int) []byte {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s got HTTP %d wanted %d: %s", path, rec.Code, want, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	if _, err := inspection.Exec(`ALTER TABLE wallet_challenges RENAME TO unavailable_wallet_challenges_5493`); err != nil {
		t.Fatal(err)
	}
	unavailable := string(post("/api/v1/wallet/challenge", requestBody, http.StatusServiceUnavailable))
	if !strings.Contains(unavailable, "wallet_challenge_unavailable") || strings.Contains(strings.ToLower(unavailable), "sqlite") {
		t.Fatalf("bad unavailable contract: %s", unavailable)
	}
	var count int
	if err := inspection.QueryRow(`SELECT COUNT(*) FROM unavailable_wallet_challenges_5493`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("outage left %d phantom challenges", count)
	}
	if _, err := inspection.Exec(`ALTER TABLE unavailable_wallet_challenges_5493 RENAME TO wallet_challenges`); err != nil {
		t.Fatal(err)
	}
	var challenge faucet.WalletChallengeResponse
	if err := json.Unmarshal(post("/api/v1/wallet/challenge", requestBody, http.StatusCreated), &challenge); err != nil {
		t.Fatal(err)
	}
	if challenge.ID == "" || challenge.Message == "" {
		t.Fatalf("bad challenge: %+v", challenge)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	signed, _ := json.Marshal(map[string]any{
		"owner_address": owner.Hex(), "token_id": "test5493", "symbol": "T5493", "name": "Registration",
		"type": "erc20", "address": "0x2222222222222222222222222222222222222222", "decimals": 18,
		"amount_wei": "1", "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + hex.EncodeToString(signature),
	})
	post("/api/v1/wallet/tokens/register", signed, http.StatusAccepted)
	post("/api/v1/wallet/tokens/register", signed, http.StatusBadRequest)
	if err := inspection.QueryRow(`SELECT COUNT(*) FROM token_registrations WHERE token_id='test5493'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("signed retry created %d registration rows", count)
	}
}
