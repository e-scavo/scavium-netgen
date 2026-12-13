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

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter3720-3721: exercise signed wallet challenge and atomic claim consumption through real HTTP, service and SQLite.
func TestClaim3720HTTPPersistentSQLiteWalletProofAndReplay(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "wallet-integration.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
	handler := NewHandler(Dependencies{ReadService: svc})
	send := func(path string, body any, idempotency string) (int, []byte) {
		t.Helper()
		payload, e := json.Marshal(body)
		if e != nil {
			t.Fatal(e)
		}
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		if idempotency != "" {
			req.Header.Set(idempotencyKeyHeader, idempotency)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.Bytes()
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	status, body := send("/api/v1/wallet/challenge", map[string]any{"address": address.Hex()}, "")
	if status != http.StatusCreated {
		t.Fatalf("challenge status=%d body=%s", status, body)
	}
	var challenge faucet.WalletChallengeResponse
	if err := json.Unmarshal(body, &challenge); err != nil {
		t.Fatal(err)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	claimBody := map[string]any{"address": address.Hex(), "token_id": "native", "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + common.Bytes2Hex(signature)}
	status, body = send("/api/v1/claim", claimBody, "wallet-3720-first")
	if status != http.StatusAccepted {
		t.Fatalf("first status=%d body=%s", status, body)
	}
	var first faucet.ClaimResponse
	if err := json.Unmarshal(body, &first); err != nil {
		t.Fatal(err)
	}
	status, body = send("/api/v1/claim", claimBody, "wallet-3720-first")
	if status != http.StatusAccepted {
		t.Fatalf("replay status=%d body=%s", status, body)
	}
	var replay faucet.ClaimResponse
	if err := json.Unmarshal(body, &replay); err != nil {
		t.Fatal(err)
	}
	if replay.ID != first.ID {
		t.Fatalf("replay changed ID %s -> %s", first.ID, replay.ID)
	}
	status, body = send("/api/v1/claim", claimBody, "wallet-3720-second")
	if status == http.StatusAccepted {
		t.Fatalf("consumed proof reused for new claim: %s", body)
	}
	stored, err := db.GetClaim(context.Background(), first.ID)
	if err != nil || stored.ID != first.ID {
		t.Fatalf("stored=%+v err=%v", stored, err)
	}
}

// Iter3722: an invalid signature must not consume a challenge; the correct signature can still succeed.
func TestClaim3722HTTPInvalidWalletSignatureDoesNotConsumeChallenge(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "invalid-wallet.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
	handler := NewHandler(Dependencies{ReadService: svc})
	send := func(path string, body any, idempotency string) (int, []byte) {
		t.Helper()
		payload, e := json.Marshal(body)
		if e != nil {
			t.Fatal(e)
		}
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		if idempotency != "" {
			req.Header.Set(idempotencyKeyHeader, idempotency)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.Bytes()
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	other, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	status, body := send("/api/v1/wallet/challenge", map[string]any{"address": address.Hex()}, "")
	if status != http.StatusCreated {
		t.Fatalf("challenge=%d %s", status, body)
	}
	var challenge faucet.WalletChallengeResponse
	if err := json.Unmarshal(body, &challenge); err != nil {
		t.Fatal(err)
	}
	wrong, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), other)
	if err != nil {
		t.Fatal(err)
	}
	req := map[string]any{"address": address.Hex(), "token_id": "native", "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + common.Bytes2Hex(wrong)}
	status, body = send("/api/v1/claim", req, "wallet-3722-invalid")
	if status == http.StatusAccepted {
		t.Fatalf("invalid signature accepted: %s", body)
	}
	valid, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	req["wallet_signature"] = "0x" + common.Bytes2Hex(valid)
	status, body = send("/api/v1/claim", req, "wallet-3722-valid")
	if status != http.StatusAccepted {
		t.Fatalf("valid signature after invalid rejected: %d %s", status, body)
	}
}
