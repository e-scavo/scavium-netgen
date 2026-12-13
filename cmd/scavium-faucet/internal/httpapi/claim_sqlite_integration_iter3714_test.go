package httpapi

import (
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
)

// Iter3714: exercise the real HTTP -> persistent service -> SQLite path.
func TestClaim3714HTTPPersistentSQLiteIdempotencyAndAccounting(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "claim-integration.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(10)}}, DailyBudgetWei: big.NewInt(10), RateLimitAddrPerDay: 100}
	service := faucet.NewPersistentReadServiceWithClock(cfg, store, store, store, func() time.Time { return time.Now().UTC() })
	handler := NewHandler(Dependencies{ReadService: service})
	send := func(address, key, token string) (int, faucet.ClaimResponse, string) {
		t.Helper()
		body := `{"address":"` + address + `","token_id":"` + token + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(idempotencyKeyHeader, key)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		var response faucet.ClaimResponse
		if rec.Code == http.StatusAccepted {
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
		}
		return rec.Code, response, rec.Body.String()
	}
	addr := "0x52908400098527886E0F7030069857D2E4169EE7"
	status, first, body := send(addr, "http-sqlite-3714", "native")
	if status != http.StatusAccepted {
		t.Fatalf("first status=%d body=%s", status, body)
	}
	status, retry, body := send(addr, "http-sqlite-3714", "native")
	if status != http.StatusAccepted || retry.ID != first.ID {
		t.Fatalf("retry status=%d first=%s retry=%s body=%s", status, first.ID, retry.ID, body)
	}
	status, _, body = send(addr, "http-sqlite-3714", " native")
	if status != http.StatusBadRequest {
		t.Fatalf("noncanonical replay status=%d body=%s", status, body)
	}
	stored, err := store.GetClaim(context.Background(), first.ID)
	if err != nil || stored.ID != first.ID {
		t.Fatalf("stored=%+v err=%v", stored, err)
	}
	// Iter3715: a second accepted address consumes the same daily budget;
	// the third distinct address must not bypass the SQLite accounting cap.
	secondAddress := "0x8617E340B3D01FA5F11F306F4090FD50E238070D"
	status, _, body = send(secondAddress, "http-sqlite-3715-b", "native")
	if status != http.StatusAccepted {
		t.Fatalf("second address status=%d body=%s", status, body)
	}
	thirdAddress := "0xde709f2102306220921060314715629080e2fb77"
	status, _, body = send(thirdAddress, "http-sqlite-3715-c", "native")
	if status == http.StatusAccepted {
		t.Fatalf("third address exceeded daily budget: %s", body)
	}
	claims, err := store.ListClaimsByAddress(context.Background(), stored.Address, 20)
	if err != nil || len(claims) != 1 {
		t.Fatalf("claims=%d err=%v", len(claims), err)
	}
}
