package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	faucetdb "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestReceipt5382EndToEndReadOnlyEvidence(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "receipts.db")
	store, err := faucetdb.Open(path)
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
	token := "receipt5382"
	initial := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano)
	if _, err = inspection.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, token, "RE", "Receipt", "erc20", "0x2222222222222222222222222222222222222222", 18, "1", "1", 1, "wallet_registration", "", owner, initial, initial); err != nil {
		t.Fatal(err)
	}
	if _, err = inspection.ExecContext(ctx, `INSERT INTO token_registrations(id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, "registration5382", token, "RE", "Receipt", "erc20", "0x2222222222222222222222222222222222222222", 18, "1", "1", owner, "approved", "verified_owner_onchain", "", "", "", initial, initial); err != nil {
		t.Fatal(err)
	}
	if _, err = inspection.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,enabled,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`, "campaign5382", "Campaign", token, "public", 1, initial, initial); err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a := revocationauthority.Authorization{TokenID: token, ChainID: 31337, ExpectedVersion: initial, CurrentAuthority: owner, Actor: "approver5382", Reason: "authorized testing", Nonce: "nonce5382", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	digest, err := revocationauthority.Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	fingerprint := sha256.Sum256(pub)
	if err = store.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, ed25519.Sign(priv, digest[:]), time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	args := []string{"--db", path, "--nonce", a.Nonce, "--expect-digest", hex.EncodeToString(digest[:]), "--expect-key-sha256", hex.EncodeToString(fingerprint[:]), "--expect-token-id", token, "--expect-chain-id", "31337"}
	check := func(args []string, wantOK bool) {
		t.Helper()
		var buf bytes.Buffer
		err := run(args, &buf)
		if (err == nil) != wantOK {
			t.Fatalf("wantOK=%t err=%v output=%s", wantOK, err, buf.String())
		}
		if !wantOK && buf.Len() != 0 {
			t.Fatalf("partial output on failure: %s", buf.String())
		}
		if wantOK && !strings.Contains(buf.String(), "receipt_consistent=true") {
			t.Fatalf("missing report: %s", buf.String())
		}
	}
	check(args, true)
	// 5384: canonical signed approval can be rechecked offline without
	// confusing historical database consistency with Ed25519 verification.
	approvalBytes, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	approvalFile := filepath.Join(t.TempDir(), "approval.json")
	if err := os.WriteFile(approvalFile, approvalBytes, 0600); err != nil {
		t.Fatal(err)
	}
	signedArgs := append(append([]string(nil), args...), "--approval", approvalFile, "--public-key", hex.EncodeToString(pub), "--signature", hex.EncodeToString(ed25519.Sign(priv, digest[:])))
	var signedOutput bytes.Buffer
	if err := run(signedArgs, &signedOutput); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(signedOutput.String(), "signature_verified=true") {
		t.Fatalf("missing archival signature confirmation: %s", signedOutput.String())
	}
	badSignedArgs := append([]string(nil), signedArgs...)
	badSignedArgs[len(badSignedArgs)-1] = strings.Repeat("0", ed25519.SignatureSize*2)
	check(badSignedArgs, false)
	badJSON := append([]byte(`{"token_id":"other",`), approvalBytes[1:]...)
	if err := os.WriteFile(approvalFile, badJSON, 0600); err != nil {
		t.Fatal(err)
	}
	check(signedArgs, false)
	if err := os.WriteFile(approvalFile, approvalBytes, 0600); err != nil {
		t.Fatal(err)
	}
	// Independent expectations are mandatory; none can be copied implicitly from receipt.
	for _, index := range []int{5, 7, 9, 11} {
		changed := append([]string(nil), args...)
		changed[index] = "wrong"
		check(changed, false)
	}
	check(append(append([]string(nil), args...), "--db", path), false)
	alias := filepath.Join(filepath.Dir(path), "alias.db")
	if err := os.Symlink(path, alias); err != nil {
		t.Fatal(err)
	}
	changed := append([]string(nil), args...)
	changed[1] = alias
	check(changed, false)
	// 5391: an alternate hardlink to the same SQLite inode would address
	// different journal/WAL sidecar names. Reject both spellings.
	hardlink := filepath.Join(filepath.Dir(path), "hardlink.db")
	if err := os.Link(path, hardlink); err != nil {
		t.Fatal(err)
	}
	check(args, false)
	hardArgs := append([]string(nil), args...)
	hardArgs[1] = hardlink
	check(hardArgs, false)
	if err := os.Remove(hardlink); err != nil {
		t.Fatal(err)
	}
	check(args, true)
	if _, err := inspection.ExecContext(ctx, `UPDATE admin_audit_logs SET detail='missing signed evidence' WHERE action='token_disable_extraordinary' AND target=?`, token); err != nil {
		t.Fatal(err)
	}
	check(args, false)
	if _, err := inspection.ExecContext(ctx, `UPDATE admin_audit_logs SET detail=(SELECT 'dependent_campaigns_disabled=1;approval_sha256='||approval_digest||';approver_key_sha256='||approver_key_sha256||';nonce_hex='||lower(hex(nonce))||';reason_hex=616263' FROM admin_extraordinary_token_revocations WHERE nonce=?) WHERE action='token_disable_extraordinary' AND target=?`, a.Nonce, token); err != nil {
		t.Fatal(err)
	}
	check(args, true)
	// 5389: a syntactically sound receipt is not enough to prove the
	// signed reason. An independent signed archive must reject tampering.
	check(signedArgs, false)
	if _, err := inspection.ExecContext(ctx, `UPDATE admin_audit_logs SET detail=(SELECT 'dependent_campaigns_disabled=1;approval_sha256='||approval_digest||';approver_key_sha256='||approver_key_sha256||';nonce_hex='||lower(hex(nonce))||';reason_hex='||lower(hex(?)) FROM admin_extraordinary_token_revocations WHERE nonce=?) WHERE action='token_disable_extraordinary' AND target=?`, a.Reason, a.Nonce, token); err != nil {
		t.Fatal(err)
	}
	check(signedArgs, true)
	// 5388: canonical audit grammar must reject appended or repeated
	// metadata even if all expected strings appear somewhere in the row.
	for _, suffix := range []string{";approval_sha256=" + hex.EncodeToString(digest[:]), ";nonce_hex=00", ";extra=1"} {
		if _, err := inspection.ExecContext(ctx, `UPDATE admin_audit_logs SET detail=detail||? WHERE action='token_disable_extraordinary' AND target=?`, suffix, token); err != nil {
			t.Fatal(err)
		}
		check(args, false)
		if _, err := inspection.ExecContext(ctx, `UPDATE admin_audit_logs SET detail=substr(detail,1,length(detail)-?) WHERE action='token_disable_extraordinary' AND target=?`, len(suffix), token); err != nil {
			t.Fatal(err)
		}
		check(signedArgs, true)
	}
	if _, err := inspection.ExecContext(ctx, `UPDATE campaigns SET enabled=1 WHERE id='campaign5382'`); err != nil {
		t.Fatal(err)
	}
	check(args, false)
}
