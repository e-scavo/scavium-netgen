package sqlite

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
)

func TestExtraordinaryAudit5365DelimiterSafeEvidence(t *testing.T) {
	s, pub, priv, a, _, now := setupExtraordinary5344(t)
	a.Reason = "incident;nonce=forged;approval_sha256=forged"
	a.Nonce = "nonce;reason=forged"
	digest, err := revocationauthority.Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	sig := ed25519.Sign(priv, digest[:])
	if err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, a, sig, now); err != nil {
		t.Fatal(err)
	}
	var detail string
	if err := s.db.QueryRow(`SELECT detail FROM admin_audit_logs WHERE target=? AND action='token_disable_extraordinary'`, a.TokenID).Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail, ";nonce_hex="+hex.EncodeToString([]byte(a.Nonce))) || !strings.Contains(detail, ";reason_hex="+hex.EncodeToString([]byte(a.Reason))) || !strings.Contains(detail, ";approval_sha256="+hex.EncodeToString(digest[:])) {
		t.Fatalf("audit evidence missing or malformed: %q", detail)
	}
	if strings.Contains(detail, ";nonce=forged") || strings.Contains(detail, ";reason=forged") {
		t.Fatalf("audit field injection: %q", detail)
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM admin_extraordinary_token_revocations WHERE nonce=?`, a.Nonce).Scan(&count); err != nil || count != 1 {
		t.Fatalf("nonce ledger count=%d err=%v", count, err)
	}
}
