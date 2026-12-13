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

// A transaction that loses the token's enabled-state CAS is a 409 and must
// preserve the approval nonce for a legitimate retry once the state conflict
// disappears. The test crosses the actual role-authenticated HTTP router.
func TestVerifiedRevocation5484LostCASHTTPConflictAndRetry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cas5484.db")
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
	at := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano)
	owner := "0x1111111111111111111111111111111111111111"
	token := "token5484"
	addr := "0x2222222222222222222222222222222222222222"
	if _, err := inspection.Exec(`INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, token, "CAS", "CAS", "erc20", addr, 18, "1", "1", 1, "wallet_registration", "", owner, at, at); err != nil {
		t.Fatal(err)
	}
	if _, err := inspection.Exec(`INSERT INTO token_registrations(id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, "reg5484", token, "CAS", "CAS", "erc20", addr, 18, "1", "1", owner, "approved", "verified_owner_onchain", "", "", "", at, at); err != nil {
		t.Fatal(err)
	}
	if _, err := inspection.Exec(`INSERT INTO campaigns(id,name,token_id,scope,enabled,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`, "camp5484", "Campaign", token, "public", 1, at, at); err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a := revocationauthority.Authorization{TokenID: token, ChainID: 31337, ExpectedVersion: at, CurrentAuthority: owner, Actor: "officer5484", Reason: "approved emergency", Nonce: "nonce5484", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	digest, err := revocationauthority.Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"approval": a, "signature": hex.EncodeToString(ed25519.Sign(priv, digest[:]))})
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Dependencies{AdminService: admin.NewSQLiteReadAdminService(store), AdminToken: "admin5484", ExtraordinaryRevocationStore: store, ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337})
	invoke := func(want int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer admin5484")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("got HTTP %d want %d: %s", rec.Code, want, rec.Body.String())
		}
	}
	assertState := func(wantEnabled, wantNonce, wantAudit int) {
		t.Helper()
		var enabled, campaign, nonce, audit int
		for _, item := range []struct {
			query string
			ptr   *int
		}{
			{`SELECT enabled FROM faucet_tokens WHERE id='token5484'`, &enabled},
			{`SELECT enabled FROM campaigns WHERE id='camp5484'`, &campaign},
			{`SELECT COUNT(*) FROM admin_extraordinary_token_revocations WHERE nonce='nonce5484'`, &nonce},
			{`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable_extraordinary' AND target='token5484'`, &audit},
		} {
			if err := inspection.QueryRow(item.query).Scan(item.ptr); err != nil {
				t.Fatal(err)
			}
		}
		if enabled != wantEnabled || campaign != wantEnabled || nonce != wantNonce || audit != wantAudit {
			t.Fatalf("mutations token=%d campaign=%d nonce=%d audit=%d", enabled, campaign, nonce, audit)
		}
	}
	// 5486: corrupt persisted chronology has the same durable conflict
	// semantics as a lost CAS, and cannot consume a signed approval.
	for _, testcase := range []struct{ corrupt, repair string }{
		{`UPDATE faucet_tokens SET created_at='invalid-5486' WHERE id='token5484'`, `UPDATE faucet_tokens SET created_at=? WHERE id='token5484'`},
		{`UPDATE campaigns SET updated_at='invalid-5486' WHERE id='camp5484'`, `UPDATE campaigns SET updated_at=? WHERE id='camp5484'`},
	} {
		if _, err := inspection.Exec(testcase.corrupt); err != nil {
			t.Fatal(err)
		}
		invoke(http.StatusConflict)
		assertState(1, 0, 0)
		if _, err := inspection.Exec(testcase.repair, at); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := inspection.Exec(`CREATE TRIGGER avoid_extraordinary_cas_5484 BEFORE UPDATE OF enabled ON faucet_tokens WHEN NEW.enabled=0 BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	invoke(http.StatusConflict)
	assertState(1, 0, 0)
	if _, err := inspection.Exec(`DROP TRIGGER avoid_extraordinary_cas_5484`); err != nil {
		t.Fatal(err)
	}
	invoke(http.StatusOK)
	assertState(0, 1, 1)
	invoke(http.StatusConflict)
	assertState(0, 1, 1)
}
