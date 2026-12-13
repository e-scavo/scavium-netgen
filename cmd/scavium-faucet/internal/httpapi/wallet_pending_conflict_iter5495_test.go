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

// A second independent owner-signed request for a token already under review
// is a durable business conflict, not a temporary SQLite outage. Its distinct
// one-use challenge must remain available for a corrected registration.
func TestWalletRegistration5495PendingConflictPreservesChallenge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pending5495.db")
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
	request := func(url string, payload []byte, want int) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("HTTP %s=%d want %d response=%s", url, rec.Code, want, rec.Body.String())
		}
		return rec.Body.String()
	}
	signChallenge := func() string {
		t.Helper()
		c, err := read.CreateWalletChallenge(context.Background(), faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(c.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return `"wallet_challenge_id":"` + c.ID + `","wallet_signature":"0x` + hex.EncodeToString(sig) + `"`
	}
	part := func(id string, proof string) []byte {
		t.Helper()
		src := `{"owner_address":"` + owner.Hex() + `","token_id":"` + id + `","symbol":"T5495","name":"Registration","type":"erc20","address":"0x2222222222222222222222222222222222222222","decimals":18,"amount_wei":"1",` + proof + `}`
		var x any
		if err := json.Unmarshal([]byte(src), &x); err != nil {
			t.Fatal(err)
		}
		return []byte(src)
	}
	const url = "/api/v1/wallet/tokens/register"
	request(url, part("original5495", signChallenge()), http.StatusAccepted)
	proof2 := signChallenge()
	conflict := request(url, part("original5495", proof2), http.StatusConflict)
	if !strings.Contains(conflict, "token_registration_conflict") || !strings.Contains(conflict, "token_registration_pending") || strings.Contains(conflict, "sqlite") {
		t.Fatalf("bad conflict response: %s", conflict)
	}
	request(url, part("corrected5495", proof2), http.StatusAccepted)
	request(url, part("corrected5495", proof2), http.StatusBadRequest)
	var count int
	if err := inspection.QueryRow(`SELECT COUNT(*) FROM token_registrations WHERE token_id IN ('original5495','corrected5495')`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("got %d registrations, want exactly 2", count)
	}
	if err := inspection.QueryRow(`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_submit'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("got %d audits, want exactly 2", count)
	}
}
