package httpapi

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
)

// 5402: the HTTP entrypoint must keep the entire approval durable and
// unconsumed if the previously verified ERC20 identity no longer matches.
func TestExtraordinary5402HTTPVerifiedRegistrationIdentity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "verified-asset.db")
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
	owner := "0x1111111111111111111111111111111111111111"
	contract := "0x2222222222222222222222222222222222222222"
	at := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano)
	if _, err := inspection.Exec(`INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, "asset5402", "SC", "Scavium", "erc20", contract, 18, "1", "1", 1, "wallet_registration", "", owner, at, at); err != nil {
		t.Fatal(err)
	}
	if _, err := inspection.Exec(`INSERT INTO token_registrations(id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, "reg5402", "asset5402", "SC", "Scavium", "erc20", contract, 6, "1", "1", owner, "approved", "verified_owner_onchain", "", "", "", at, at); err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a := revocationauthority.Authorization{TokenID: "asset5402", ChainID: 31337, ExpectedVersion: at, CurrentAuthority: owner, Actor: "independent-5402", Reason: "approved emergency", Nonce: "nonce5402", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	digest, err := revocationauthority.Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"approval": a, "signature": hex.EncodeToString(ed25519.Sign(priv, digest[:]))})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Dependencies{AdminService: admin.NewSQLiteReadAdminService(store), AdminToken: "admin5402", ExtraordinaryRevocationStore: store, ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337})
	call := func(want int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer admin5402")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("HTTP=%d want=%d body=%s", rec.Code, want, rec.Body.String())
		}
	}
	call(http.StatusConflict)
	var count, enabled int
	if err := inspection.QueryRow(`SELECT COUNT(*) FROM admin_extraordinary_token_revocations`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err := inspection.QueryRow(`SELECT enabled FROM faucet_tokens WHERE id='asset5402'`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if count != 0 || enabled != 1 {
		t.Fatalf("rejected authorization mutated state: nonce=%d enabled=%d", count, enabled)
	}
	if _, err := inspection.Exec(`UPDATE token_registrations SET decimals=18 WHERE id='reg5402'`); err != nil {
		t.Fatal(err)
	}
	call(http.StatusOK)
	call(http.StatusConflict)
}
