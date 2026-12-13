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
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestVerifiedRevocation5353EndToEndHTTPAndSQLite(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "verified5353.db")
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
	token := "verified5353"
	initial := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano)
	if _, err = inspection.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, token, "EX", "Example", "erc20", "0x2222222222222222222222222222222222222222", 18, "1", "1", 1, "wallet_registration", "", owner, initial, initial); err != nil {
		t.Fatal(err)
	}
	if _, err = inspection.ExecContext(ctx, `INSERT INTO token_registrations(id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, "registration5353", token, "EX", "Example", "erc20", "0x2222222222222222222222222222222222222222", 18, "1", "1", owner, "approved", "verified_owner_onchain", "", "", "", initial, initial); err != nil {
		t.Fatal(err)
	}
	if _, err = inspection.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,enabled,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`, "campaign5353", "Campaign", token, "public", 1, initial, initial); err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	approval := revocationauthority.Authorization{TokenID: token, ChainID: 31337, ExpectedVersion: initial, CurrentAuthority: owner, Actor: "independent-approver-5353", Reason: "emergency authorization", Nonce: "nonce5353", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	digest, err := revocationauthority.Digest(approval)
	if err != nil {
		t.Fatal(err)
	}
	signature := hex.EncodeToString(ed25519.Sign(priv, digest[:]))
	payload, err := json.Marshal(map[string]any{"approval": approval, "signature": signature})
	if err != nil {
		t.Fatal(err)
	}
	deps := Dependencies{AdminService: admin.NewSQLiteReadAdminService(store), AdminToken: "admin5353", AdminRoleTokens: map[admin.Role]string{admin.RoleViewer: "viewer5353", admin.RoleOperator: "operator5353"}, ExtraordinaryRevocationStore: store, ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337}
	endpoint := "/api/v1/admin/verified-revocation"
	call := func(d Dependencies, tokenName, method string, body []byte, contentType string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, endpoint, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tokenName)
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		rec := httptest.NewRecorder()
		NewHandler(d).ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("role=%s method=%s status=%d want=%d response=%s", tokenName, method, rec.Code, want, rec.Body.String())
		}
	}
	call(deps, "viewer5353", http.MethodPost, payload, "application/json", http.StatusForbidden)
	call(deps, "operator5353", http.MethodPost, payload, "application/json", http.StatusForbidden)
	call(deps, "admin5353", http.MethodGet, nil, "", http.StatusMethodNotAllowed)
	call(deps, "admin5353", http.MethodPost, []byte(`{`), "application/json", http.StatusBadRequest)
	call(deps, "admin5353", http.MethodPost, []byte(`{"approval":{},"signature":"00","unexpected":"must-reject"}`), "application/json", http.StatusBadRequest)
	if !bytes.Contains(payload, []byte(`"expected_version"`)) || bytes.Contains(payload, []byte(`"ExpectedVersion"`)) {
		t.Fatalf("noncanonical approval JSON: %s", payload)
	}
	// 5359: duplicate signed fields and duplicate top-level members must
	// be rejected before the durable nonce can be consumed.
	call(deps, "admin5353", http.MethodPost, []byte(`{"approval":{},"approval":{},"signature":"00"}`), "application/json", http.StatusBadRequest)
	duplicateNonce := bytes.Replace(payload, []byte(`"nonce":"nonce5353"`), []byte(`"nonce":"nonce5353","nonce":"different"`), 1)
	if bytes.Equal(duplicateNonce, payload) {
		t.Fatal("fixture did not contain signed nonce")
	}
	call(deps, "admin5353", http.MethodPost, duplicateNonce, "application/json", http.StatusBadRequest)
	duplicateSignature := bytes.Replace(payload, []byte(`"signature":"`), []byte(`"signature":"00","signature":"`), 1)
	call(deps, "admin5353", http.MethodPost, duplicateSignature, "application/json", http.StatusBadRequest)
	call(deps, "admin5353", http.MethodPost, payload, "text/plain", http.StatusUnsupportedMediaType)
	// Iter5454: the HTTP cancellation barrier and the SQLite transaction
	// must both preserve an unused nonce; the legitimate retry still works.
	canceledCtx, cancelRequest := context.WithCancel(ctx)
	cancelRequest()
	canceledReq := httptest.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload)).WithContext(canceledCtx)
	canceledReq.Header.Set("Authorization", "Bearer admin5353")
	canceledReq.Header.Set("Content-Type", "application/json")
	canceledResult := httptest.NewRecorder()
	NewHandler(deps).ServeHTTP(canceledResult, canceledReq)
	if canceledResult.Code != http.StatusServiceUnavailable {
		t.Fatalf("canceled HTTP revocation status=%d body=%s", canceledResult.Code, canceledResult.Body.String())
	}
	disabled := deps
	disabled.ExtraordinaryApproverKey = nil
	call(disabled, "admin5353", http.MethodPost, payload, "application/json", http.StatusServiceUnavailable)
	wrongChain := deps
	wrongChain.ExtraordinaryChainID = 1
	call(wrongChain, "admin5353", http.MethodPost, payload, "application/json", http.StatusForbidden)
	badSignature := strings.Replace(string(payload), signature, strings.Repeat("0", len(signature)), 1)
	call(deps, "admin5353", http.MethodPost, []byte(badSignature), "application/json", http.StatusForbidden)
	var count int
	if err := inspection.QueryRowContext(ctx, "SELECT count(*) FROM admin_extraordinary_token_revocations").Scan(&count); err != nil || count != 0 {
		t.Fatalf("premature durable nonce count=%d err=%v", count, err)
	}
	call(deps, "admin5353", http.MethodPost, payload, "application/json", http.StatusOK)
	call(deps, "admin5353", http.MethodPost, payload, "application/json", http.StatusConflict)
	var enabled, campaignEnabled int
	if err := inspection.QueryRowContext(ctx, "SELECT enabled FROM faucet_tokens WHERE id=?", token).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if err := inspection.QueryRowContext(ctx, "SELECT enabled FROM campaigns WHERE id='campaign5353'").Scan(&campaignEnabled); err != nil {
		t.Fatal(err)
	}
	if err := inspection.QueryRowContext(ctx, "SELECT count(*) FROM admin_extraordinary_token_revocations").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 || campaignEnabled != 0 || count != 1 {
		t.Fatalf("token=%d campaign=%d nonce=%d", enabled, campaignEnabled, count)
	}
	var extraordinaryAudit int
	if err := inspection.QueryRowContext(ctx, "SELECT count(*) FROM admin_audit_logs WHERE action='token_disable_extraordinary' AND target=?", token).Scan(&extraordinaryAudit); err != nil {
		t.Fatal(err)
	}
	if extraordinaryAudit != 1 {
		t.Fatalf("extraordinary audit=%d", extraordinaryAudit)
	}
	// 5355: re-opening the durable store must never reset nonce replay fences.
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	deps.ExtraordinaryRevocationStore = reopened
	call(deps, "admin5353", http.MethodPost, payload, "application/json", http.StatusConflict)
}
