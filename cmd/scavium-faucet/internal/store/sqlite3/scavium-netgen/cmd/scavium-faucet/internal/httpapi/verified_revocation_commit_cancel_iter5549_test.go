package httpapi

import (
	"bytes"
	"context"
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
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type revocationCommitCancel5549 struct {
	*sqlite.Store
	cancel context.CancelFunc
}

func (s revocationCommitCancel5549) RevokeVerifiedTokenWithApproval5343(ctx context.Context, chainID uint64, key ed25519.PublicKey, a revocationauthority.Authorization, signature []byte, now time.Time) error {
	err := s.Store.RevokeVerifiedTokenWithApproval5343(ctx, chainID, key, a, signature, now)
	if err == nil {
		s.cancel()
	}
	return err
}

// A store may commit the approval, disable the token and cancel the request
// before returning. Do not advertise a live HTTP success in that case; do not
// attempt rollback or allow a replay of the consumed nonce either.
func TestVerifiedRevocation5549CancellationAfterDurableCommit(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "revocation5549.db")
	store, err := testfixture.Open(t, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	inspection, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer inspection.Close()
	owner := "0x1111111111111111111111111111111111111111"
	token := "verified5549"
	contract := "0x2222222222222222222222222222222222222222"
	initial := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano)
	if _, err := inspection.Exec(`INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, token, "RV", "Revocation", "erc20", contract, 18, "1", "1", 1, "wallet_registration", "", owner, initial, initial); err != nil {
		t.Fatal(err)
	}
	if _, err := inspection.Exec(`INSERT INTO token_registrations(id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, "registration5549", token, "RV", "Revocation", "erc20", contract, 18, "1", "1", owner, "approved", "verified_owner_onchain", "", "", "", initial, initial); err != nil {
		t.Fatal(err)
	}
	if _, err := inspection.Exec(`INSERT INTO campaigns(id,name,token_id,scope,enabled,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`, "campaign5549", "Campaign", token, "public", 1, initial, initial); err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	approval := revocationauthority.Authorization{TokenID: token, ChainID: 31337, ExpectedVersion: initial, CurrentAuthority: owner, Actor: "officer5549", Reason: "independent incident approval", Nonce: "nonce5549", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	digest, err := revocationauthority.Digest(approval)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{"approval": approval, "signature": hex.EncodeToString(ed25519.Sign(priv, digest[:]))})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	deps := Dependencies{AdminService: admin.NewSQLiteReadAdminService(store), AdminToken: "admin5549", ExtraordinaryRevocationStore: revocationCommitCancel5549{Store: store, cancel: cancel}, ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337}
	invoke := func(handler http.Handler, reqCtx context.Context) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(payload)).WithContext(reqCtx)
		req.Header.Set("Authorization", "Bearer admin5549")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	rec := invoke(NewHandler(deps), ctx)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("after-commit cancel status=%d body=%s", rec.Code, rec.Body.String())
	}
	var enabled, campaign, nonce, audit int
	for _, q := range []struct {
		sql string
		out *int
	}{
		{`SELECT enabled FROM faucet_tokens WHERE id='verified5549'`, &enabled},
		{`SELECT enabled FROM campaigns WHERE id='campaign5549'`, &campaign},
		{`SELECT COUNT(*) FROM admin_extraordinary_token_revocations WHERE nonce='nonce5549'`, &nonce},
		{`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable_extraordinary' AND target='verified5549'`, &audit},
	} {
		if err := inspection.QueryRow(q.sql).Scan(q.out); err != nil {
			t.Fatal(err)
		}
	}
	if enabled != 0 || campaign != 0 || nonce != 1 || audit != 1 {
		t.Fatalf("committed state token=%d campaign=%d nonce=%d audit=%d", enabled, campaign, nonce, audit)
	}
	deps.ExtraordinaryRevocationStore = store
	rec = invoke(NewHandler(deps), context.Background())
	if rec.Code != http.StatusConflict {
		t.Fatalf("replay status=%d body=%s", rec.Code, rec.Body.String())
	}
}
