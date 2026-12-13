package httpapi

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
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
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestExtraordinary5395TwoKeyRolloverHTTPAndDurableFingerprint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rollover.db")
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
	primary, oldSecret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	next, newSecret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	deps := Dependencies{AdminService: admin.NewSQLiteReadAdminService(store), AdminToken: "admin-5395", ExtraordinaryRevocationStore: store, ExtraordinaryApproverKey: primary, ExtraordinaryApproverNextKey: next, ExtraordinaryChainID: 31337}
	owner := "0x1111111111111111111111111111111111111111"
	tokenAddress := "0x2222222222222222222222222222222222222222"
	initial := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano)
	invoke := func(id, nonce string, secret ed25519.PrivateKey, want int) {
		t.Helper()
		auth := revocationauthority.Authorization{TokenID: id, ChainID: 31337, ExpectedVersion: initial, CurrentAuthority: owner, Actor: "independent-approver-5395", Reason: "planned approved revocation", Nonce: nonce, IssuedAt: time.Now().UTC().Add(-time.Minute), ExpiresAt: time.Now().UTC().Add(time.Minute)}
		digest, err := revocationauthority.Digest(auth)
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(map[string]any{"approval": auth, "signature": hex.EncodeToString(ed25519.Sign(secret, digest[:]))})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer admin-5395")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		NewHandler(deps).ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("token=%s status=%d want=%d response=%s", id, rec.Code, want, rec.Body.String())
		}
	}
	create := func(id string) {
		t.Helper()
		_, err := inspection.Exec(`INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, id, "EX", "Example", "erc20", tokenAddress, 18, "1", "1", 1, "wallet_registration", "", owner, initial, initial)
		if err != nil {
			t.Fatal(err)
		}
		_, err = inspection.Exec(`INSERT INTO token_registrations(id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, id+"-reg", id, "EX", "Example", "erc20", tokenAddress, 18, "1", "1", owner, "approved", "verified_owner_onchain", "", "", "", initial, initial)
		if err != nil {
			t.Fatal(err)
		}
	}
	fingerprint := func(nonce string, key ed25519.PublicKey) {
		t.Helper()
		var stored string
		if err := inspection.QueryRow(`SELECT approver_key_sha256 FROM admin_extraordinary_token_revocations WHERE nonce=?`, nonce).Scan(&stored); err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(key)
		if stored != hex.EncodeToString(digest[:]) {
			t.Fatalf("nonce=%s key fingerprint mismatch", nonce)
		}
	}
	create("rotate5395old")
	invoke("rotate5395old", "old-5395", oldSecret, http.StatusOK)
	fingerprint("old-5395", primary)
	create("rotate5395next")
	invoke("rotate5395next", "next-5395", newSecret, http.StatusOK)
	fingerprint("next-5395", next)
	create("rotate5395wrong")
	roguePub, rogueSecret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_ = roguePub
	invoke("rotate5395wrong", "rogue-5395", rogueSecret, http.StatusForbidden)
	// The standby is never independently enabled if the active primary is absent.
	disabled := deps
	disabled.ExtraordinaryApproverKey = nil
	deps = disabled
	invoke("rotate5395wrong", "disabled-5395", newSecret, http.StatusServiceUnavailable)
	// Final promotion: only new key remains; an old signature no longer works.
	deps.ExtraordinaryApproverKey = next
	deps.ExtraordinaryApproverNextKey = nil
	invoke("rotate5395wrong", "old-after-5395", oldSecret, http.StatusForbidden)
	invoke("rotate5395wrong", "new-after-5395", newSecret, http.StatusOK)
	fingerprint("new-after-5395", next)
	// Nonces are durable even across key promotion and store reopen.
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	deps.ExtraordinaryRevocationStore = reopened
	invoke("rotate5395wrong", "new-after-5395", newSecret, http.StatusConflict)
	// A consumed nonce cannot be reused for a different verified token,
	// even after a signer rotation and after reopening the SQLite database.
	create("rotate5395noncecollision")
	invoke("rotate5395noncecollision", "next-5395", newSecret, http.StatusConflict)
	var stillEnabled int
	if err := inspection.QueryRow(`SELECT enabled FROM faucet_tokens WHERE id='rotate5395noncecollision'`).Scan(&stillEnabled); err != nil {
		t.Fatal(err)
	}
	if stillEnabled != 1 {
		t.Fatal("nonce replay modified a different token")
	}
	_ = context.Background()
}
