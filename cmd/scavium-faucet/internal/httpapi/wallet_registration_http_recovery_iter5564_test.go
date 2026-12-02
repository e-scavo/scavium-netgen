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
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestWalletRegistration5564HTTPPendingConflictAndSignedRecovery(t *testing.T) {
	read := faucet.NewInMemoryReadService(configDefaults())
	registry := admin.NewInMemoryAdminService()
	handler := NewHandler(Dependencies{ReadService: read, AdminService: registry})
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	signed := func() map[string]any {
		c, e := read.CreateWalletChallenge(context.Background(), faucet.WalletChallengeRequest{Address: owner})
		if e != nil {
			t.Fatal(e)
		}
		sig, e := crypto.Sign(accounts.TextHash([]byte(c.Message)), key)
		if e != nil {
			t.Fatal(e)
		}
		return map[string]any{"owner_address": owner.Hex(), "token_id": "conflicted-5564", "symbol": "REG", "name": "Registration", "type": "erc20", "address": "0x3333333333333333333333333333333333333333", "decimals": 18, "amount_wei": "100", "wallet_challenge_id": c.ID, "wallet_signature": "0x" + hex.EncodeToString(sig)}
	}
	send := func(body map[string]any) *httptest.ResponseRecorder {
		payload, e := json.Marshal(body)
		if e != nil {
			t.Fatal(e)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/tokens/register", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	one := signed()
	if rec := send(one); rec.Code != http.StatusAccepted {
		t.Fatalf("initial HTTP %d: %s", rec.Code, rec.Body.String())
	}
	two := signed()
	if rec := send(two); rec.Code != http.StatusConflict {
		t.Fatalf("pending HTTP %d: %s", rec.Code, rec.Body.String())
	}
	two["token_id"] = "corrected-5564"
	if rec := send(two); rec.Code != http.StatusAccepted {
		t.Fatalf("corrected HTTP %d: %s", rec.Code, rec.Body.String())
	}
	if rec := send(two); rec.Code != http.StatusBadRequest {
		t.Fatalf("consumed proof HTTP %d: %s", rec.Code, rec.Body.String())
	}
	audit, err := registry.RecentAuditLog(context.Background(), 20)
	if err != nil || len(audit) != 2 {
		t.Fatalf("audits=%d err=%v", len(audit), err)
	}
}
