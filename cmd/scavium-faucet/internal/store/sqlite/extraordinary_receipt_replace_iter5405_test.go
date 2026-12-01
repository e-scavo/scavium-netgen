package sqlite

import (
	"context"
	"testing"
)

// A durable consumed nonce cannot be replaced even when SQLite's default
// recursive_triggers setting does not invoke DELETE triggers for REPLACE.
func TestExtraordinary5405ReceiptCannotBeReplaced(t *testing.T) {
	s, pub, _, a, sig, now := setupExtraordinary5344(t)
	ctx := context.Background()
	if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, sig, now); err != nil {
		t.Fatal(err)
	}
	var oldDigest string
	if err := s.db.QueryRowContext(ctx, "SELECT approval_digest FROM admin_extraordinary_token_revocations WHERE nonce=?", a.Nonce).Scan(&oldDigest); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO admin_extraordinary_token_revocations(nonce,approval_digest,token_id,actor,signed_version,result_version,chain_id,created_at) VALUES (?,?,?,?,?,?,?,?)`, a.Nonce, "forged", a.TokenID, "forged", a.ExpectedVersion, a.ExpectedVersion, "31337", a.ExpectedVersion); err == nil {
		t.Fatal("INSERT OR REPLACE bypassed immutable receipt")
	}
	var current string
	if err := s.db.QueryRowContext(ctx, "SELECT approval_digest FROM admin_extraordinary_token_revocations WHERE nonce=?", a.Nonce).Scan(&current); err != nil {
		t.Fatal(err)
	}
	if current != oldDigest {
		t.Fatalf("receipt digest changed: %q -> %q", oldDigest, current)
	}
}
