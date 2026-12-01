package sqlite

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
)

// Fingerprint binds the durable receipt and audit to the exact independent
// public key used for signature verification, without storing private material.
func TestExtraordinaryKeyFingerprint5369ReceiptAuditAndRotation(t *testing.T) {
	s, originalPub, _, approval, signature, now := setupExtraordinary5344(t)
	ctx := context.Background()
	replacementPub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	// A rotated or incorrectly configured verifier must not consume the nonce.
	if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, replacementPub, approval, signature, now); !errors.Is(err, revocationauthority.ErrInvalidSignature) {
		t.Fatalf("rotated key wrongly accepted old signature: %v", err)
	}
	assertNoExtraordinaryWrites5345(t, s)
	if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, originalPub, approval, signature, now); err != nil {
		t.Fatal(err)
	}
	expected := sha256.Sum256(originalPub)
	expectedHex := hex.EncodeToString(expected[:])
	var got string
	if err := s.db.QueryRowContext(ctx, `SELECT approver_key_sha256 FROM admin_extraordinary_token_revocations WHERE nonce=?`, approval.Nonce).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != expectedHex {
		t.Fatalf("durable approver fingerprint=%s expected=%s", got, expectedHex)
	}
	var detail string
	if err := s.db.QueryRowContext(ctx, `SELECT detail FROM admin_audit_logs WHERE target=? AND action='token_disable_extraordinary'`, approval.TokenID).Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail, ";approver_key_sha256="+expectedHex) {
		t.Fatalf("audit does not bind verifier key: %s", detail)
	}
	// The immutability trigger must cover the fingerprint too.
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_extraordinary_token_revocations SET approver_key_sha256=? WHERE nonce=?`, strings.Repeat("0", 64), approval.Nonce); err == nil {
		t.Fatal("durable key fingerprint modified")
	}
	// New installations can read legacy receipts, which had no recorded key.
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_extraordinary_token_revocations(nonce,approval_digest,token_id,actor,signed_version,result_version,chain_id,created_at) VALUES('legacy-fingerprint5369','old-digest','legacy-token','old-actor','old-version','old-result','31337','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	var legacy string
	if err := s.db.QueryRowContext(ctx, `SELECT approver_key_sha256 FROM admin_extraordinary_token_revocations WHERE nonce='legacy-fingerprint5369'`).Scan(&legacy); err != nil {
		t.Fatal(err)
	}
	if legacy != "" {
		t.Fatalf("legacy receipt fabricated key identity: %q", legacy)
	}
}

// A controlled rotation replaces the trusted key on the next process start;
// previously consumed receipts must retain their original key identity.
func TestExtraordinaryKeyRotation5371ReopenDoesNotRewriteReceipts(t *testing.T) {
	s, oldPublic, _, first, firstSignature, now := setupExtraordinary5344(t)
	ctx := context.Background()
	if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, oldPublic, first, firstSignature, now); err != nil {
		t.Fatal(err)
	}
	// A separate verified token is approved after the rotation.
	if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) SELECT 'extra5371',symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,1,source,metadata,owner_address,created_at,updated_at FROM faucet_tokens WHERE id='extra5344'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=1 WHERE id='extra5371'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations SELECT 'reg5371','extra5371',symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE id='reg5344'`); err != nil {
		t.Fatal(err)
	}
	var file string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&file); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	newPublic, newPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	next := first
	next.TokenID = "extra5371"
	next.Nonce = "nonce5371"
	// The re-enable fixture changes updated_at via the canonical SQLite trigger.
	if err := restarted.db.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id='extra5371'`).Scan(&next.ExpectedVersion); err != nil {
		t.Fatal(err)
	}
	d, err := revocationauthority.Digest(next)
	if err != nil {
		t.Fatal(err)
	}
	newSignature := ed25519.Sign(newPrivate, d[:])
	if err := restarted.RevokeVerifiedTokenWithApproval5343(ctx, 31337, oldPublic, next, newSignature, now); !errors.Is(err, revocationauthority.ErrInvalidSignature) {
		t.Fatalf("stale key accepted new signature: %v", err)
	}
	if err := restarted.RevokeVerifiedTokenWithApproval5343(ctx, 31337, newPublic, next, newSignature, now); err != nil {
		t.Fatal(err)
	}
	oldFingerprint := sha256.Sum256(oldPublic)
	newFingerprint := sha256.Sum256(newPublic)
	for _, tc := range []struct{ nonce, want string }{{first.Nonce, hex.EncodeToString(oldFingerprint[:])}, {next.Nonce, hex.EncodeToString(newFingerprint[:])}} {
		var got string
		if err := restarted.db.QueryRowContext(ctx, `SELECT approver_key_sha256 FROM admin_extraordinary_token_revocations WHERE nonce=?`, tc.nonce).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Fatalf("nonce %s fingerprint=%s want=%s", tc.nonce, got, tc.want)
		}
	}
}
