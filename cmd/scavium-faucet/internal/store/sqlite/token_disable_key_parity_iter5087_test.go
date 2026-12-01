package sqlite

import (
	"context"
	"strings"
	"testing"
)

// A rejected replay key must never consume the token or publish a receipt.
// This exercises the direct durable writer, not only its HTTP/admin adapter.
func TestTokenDisable5087KeyBoundaryAtomicity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	seedToken4459(t, s, "token5087")
	for _, key := range []string{"", " leading", "trailing ", "a,b", "a\x00b", "a\nb", "a\u200bb", strings.Repeat("x", 129)} {
		if err := s.DisableTokenWithAuditKey(ctx, "token5087", "operator", key); err == nil {
			t.Fatalf("accepted invalid key %q", key)
		}
	}
	var enabled, receipts, audits int
	for _, q := range []struct {
		sql string
		out *int
	}{
		{`SELECT enabled FROM faucet_tokens WHERE id='token5087'`, &enabled},
		{`SELECT COUNT(*) FROM admin_token_request_results WHERE actor='operator'`, &receipts},
		{`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target='token5087'`, &audits},
	} {
		if err := s.db.QueryRowContext(ctx, q.sql).Scan(q.out); err != nil {
			t.Fatal(err)
		}
	}
	if enabled != 1 || receipts != 0 || audits != 0 {
		t.Fatalf("invalid keys mutated state: enabled=%d receipts=%d audits=%d", enabled, receipts, audits)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token5087", "operator", strings.Repeat("x", 128)); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token5087", "operator", strings.Repeat("x", 128)); err != nil {
		t.Fatal(err)
	}
}
