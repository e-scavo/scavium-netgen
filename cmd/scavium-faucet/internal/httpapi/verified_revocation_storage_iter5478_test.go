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

// A storage failure must be distinguishable from a durable nonce/state
// conflict even when it happens after a legitimate signed approval crosses
// the real HTTP router. It must not consume the approval or create an audit.
func TestVerifiedRevocation5478StorageReadFailureReturnsUnavailable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "failed-read5478.db")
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
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	approval := revocationauthority.Authorization{
		TokenID: "unavailable5478", ChainID: 31337, ExpectedVersion: now.Add(-time.Hour).Format(time.RFC3339Nano),
		CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "security-officer5478",
		Reason: "incident response", Nonce: "nonce5478", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
	}
	digest, err := revocationauthority.Digest(approval)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{"approval": approval, "signature": hex.EncodeToString(ed25519.Sign(priv, digest[:]))})
	if err != nil {
		t.Fatal(err)
	}
	// 5480: preserve a real verified registration across a transient schema
	// outage so the exact same independent approval can be retried after
	// recovery. Both tables and their triggers are restored within this test.
	initial := approval.ExpectedVersion
	if _, err := inspection.Exec(`INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		approval.TokenID, "EX", "Example", "erc20", "0x2222222222222222222222222222222222222222", 18, "1", "1", 1, "wallet_registration", "", approval.CurrentAuthority, initial, initial); err != nil {
		t.Fatal(err)
	}
	if _, err := inspection.Exec(`INSERT INTO token_registrations(id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		"registration5478", approval.TokenID, "EX", "Example", "erc20", "0x2222222222222222222222222222222222222222", 18, "1", "1", approval.CurrentAuthority, "approved", "verified_owner_onchain", "", "", "", initial, initial); err != nil {
		t.Fatal(err)
	}
	// Make the storage read fail rather than simply return sql.ErrNoRows.
	if _, err := inspection.Exec(`ALTER TABLE faucet_tokens RENAME TO unavailable_tokens_5480`); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5478",
		ExtraordinaryRevocationStore: store, ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer admin5478")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable || !bytes.Contains(rec.Body.Bytes(), []byte("extraordinary_revocation_unavailable")) {
		t.Fatalf("storage failure response=%d %s", rec.Code, rec.Body.String())
	}
	var receipts, audits int
	if err := inspection.QueryRow(`SELECT COUNT(*) FROM admin_extraordinary_token_revocations`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err := inspection.QueryRow(`SELECT COUNT(*) FROM admin_audit_logs`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if receipts != 0 || audits != 0 {
		t.Fatalf("unexpected durable mutation receipts=%d audits=%d", receipts, audits)
	}
	// 5480: recovery must not force a new approval or produce a replay
	// conflict: the failed request never reached nonce consumption.
	if _, err := inspection.Exec(`ALTER TABLE unavailable_tokens_5480 RENAME TO faucet_tokens`); err != nil {
		t.Fatal(err)
	}
	retry := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(payload))
	retry.Header.Set("Authorization", "Bearer admin5478")
	retry.Header.Set("Content-Type", "application/json")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, retry)
	if result.Code != http.StatusOK {
		t.Fatalf("retry after recovery=%d body=%s", result.Code, result.Body.String())
	}
	if err := inspection.QueryRow(`SELECT COUNT(*) FROM admin_extraordinary_token_revocations`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err := inspection.QueryRow(`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable_extraordinary'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 || audits != 1 {
		t.Fatalf("non-atomic retry receipts=%d audits=%d", receipts, audits)
	}
}
