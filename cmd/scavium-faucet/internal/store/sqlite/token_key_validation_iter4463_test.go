package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

func TestToken4463DirectStoreRejectsAmbiguousKeys(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	seedToken4459(t, s, "token4463")
	for _, key := range []string{" key", "key ", "two words", "bad,key", "bad\nkey", "nonascii-é", strings.Repeat("a", 129)} {
		if err := s.DisableTokenWithAuditKey(ctx, "token4463", "operator", key); err == nil {
			t.Errorf("disable accepted %q", key)
		}
		if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, domain.FaucetTokenCatalogEntry{ID: "token4463"}, "operator", key); err == nil {
			t.Errorf("update accepted %q", key)
		}
		if _, err := s.CreateFaucetTokenWithAuditKey(ctx, domain.FaucetTokenCatalogEntry{ID: "new4463"}, "operator", key); err == nil {
			t.Errorf("create accepted %q", key)
		}
	}
	var enabled, receipts, audits int
	for _, q := range []struct {
		sql  string
		dest *int
	}{
		{`SELECT enabled FROM faucet_tokens WHERE id='token4463'`, &enabled},
		{`SELECT COUNT(*) FROM admin_token_request_results`, &receipts},
		{`SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4463'`, &audits},
	} {
		if err := s.db.QueryRowContext(ctx, q.sql).Scan(q.dest); err != nil {
			t.Fatal(err)
		}
	}
	if enabled != 1 || receipts != 0 || audits != 0 {
		t.Fatalf("side effects: enabled=%d receipts=%d audits=%d", enabled, receipts, audits)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token4463", "operator", "valid-4463"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token4463", "operator", "valid-4463"); err != nil {
		t.Fatal(err)
	}
}
