package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A durable receipt is a proof of a specific state transition, not merely a
// cache hit. Corruption of the stored result or of a dependent campaign's
// version must fail with the same typed conflict as other stale replay proofs.
func TestTokenDisableReceiptIntegrity5030(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate string
	}{
		{"result-corrupted", `UPDATE admin_token_request_results SET result_json='{"status":"unknown"}' WHERE request_key='key5030'`},
		{"receipt-timestamp-corrupted", `UPDATE admin_token_request_results SET created_at='not-a-time' WHERE request_key='key5030'`},
		{"campaign-timestamp-corrupted", `UPDATE campaigns SET updated_at='not-a-time' WHERE id='campaign5030'`},
		{"campaign-timestamp-noncanonical", `UPDATE campaigns SET updated_at='2026-01-01T00:00:00.000000000Z' WHERE id='campaign5030'`},
		{"campaign-created-after-revocation", `UPDATE campaigns SET created_at='2099-01-01T00:00:00Z' WHERE id='campaign5030'`},
		{"campaign-created-invalid", `UPDATE campaigns SET created_at='invalid' WHERE id='campaign5030'`},
		{"token-created-after-revocation", `UPDATE faucet_tokens SET created_at='2099-01-01T00:00:00Z' WHERE id='token5030'`},
		{"token-created-invalid", `UPDATE faucet_tokens SET created_at='invalid' WHERE id='token5030'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := formatTime(time.Now().UTC())
			if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token5030','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('campaign5030','Campaign','token5030','public',1,?,?)`, now, now); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5030", "admin", "key5030"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutate); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5030", "admin", "key5030"); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
				t.Fatalf("want typed replay state conflict, got %v", err)
			}
		})
	}
}
