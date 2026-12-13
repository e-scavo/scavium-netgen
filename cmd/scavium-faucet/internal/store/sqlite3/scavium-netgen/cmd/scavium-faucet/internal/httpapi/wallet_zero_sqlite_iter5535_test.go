package httpapi

import (
	"bytes"
	"database/sql"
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
)

func TestWallet5535ZeroAddressCannotCreateSQLiteChallenge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wallet-5535.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := faucet.NewPersistentReadServiceWithClock(config.Config{}, s, s, s, func() time.Time { return time.Now().UTC() })
	h := NewHandler(Dependencies{ReadService: svc})
	post := func(addr string, want int) []byte {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"address": addr})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/challenge", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		out := httptest.NewRecorder()
		h.ServeHTTP(out, req)
		if out.Code != want {
			t.Fatalf("address=%s status=%d want=%d body=%s", addr, out.Code, want, out.Body.String())
		}
		return out.Body.Bytes()
	}
	zero := "0x0000000000000000000000000000000000000000"
	bad := post(zero, http.StatusBadRequest)
	if !strings.Contains(string(bad), "invalid_address") {
		t.Fatalf("bad response: %s", bad)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM wallet_challenges`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("zero address wrote challenge: %d %v", count, err)
	}
	valid := "0x1111111111111111111111111111111111111111"
	var result faucet.WalletChallengeResponse
	if err := json.Unmarshal(post(valid, http.StatusCreated), &result); err != nil || result.ID == "" || !strings.EqualFold(result.Address, valid) {
		t.Fatalf("valid challenge %+v %v", result, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM wallet_challenges`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("valid address did not persist exactly once: %d %v", count, err)
	}
}
