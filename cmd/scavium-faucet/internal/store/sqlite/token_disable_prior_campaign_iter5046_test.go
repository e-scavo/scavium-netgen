package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A previously disabled campaign is not counted in the new cascade, but its
// persisted history must still be coherent before a receipt is replayed.
func TestTokenDisable5046PriorDisabledCampaignChronology(t *testing.T) {
	for _, mutation := range []struct{ name, sql string }{
		{"invalid_creation", `UPDATE campaigns SET created_at='invalid' WHERE id='prior5046'`},
		{"creation_after_update", `UPDATE campaigns SET created_at='2099-01-01T00:00:00Z' WHERE id='prior5046'`},
		{"invalid_update", `UPDATE campaigns SET updated_at='invalid' WHERE id='prior5046'`},
	} {
		t.Run(mutation.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := formatTime(time.Now().UTC())
			if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token5046','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('prior5046','Prior','token5046','public',0,?,?)`, now, now); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5046", "admin", "key5046"); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5046", "admin", "key5046"); err != nil {
				t.Fatalf("baseline replay: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, mutation.sql); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableTokenWithAuditKey(ctx, "token5046", "admin", "key5046"); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
				t.Fatalf("expected state conflict: %v", err)
			}
		})
	}
}
