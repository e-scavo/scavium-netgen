package sqlite

import (
	"context"
	"testing"
	"time"
)

// A previously disabled dependent campaign can carry a newer version than
// the token. The next disable must be newer than that version or its freshly
// committed keyed receipt cannot be replayed (and fails closed immediately).
func TestTokenDisable5101PriorDisabledCampaignFutureVersion(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		name := "unkeyed"
		if keyed {
			name = "keyed"
		}
		t.Run(name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "token5101"
			seedToken4459(t, s, id)
			future := formatTime(time.Now().UTC().Add(48 * time.Hour))
			_, err := s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=0, updated_at=? WHERE token_id=?`, future, id)
			if err != nil {
				t.Fatal(err)
			}
			if keyed {
				err = s.DisableTokenWithAuditKey(ctx, id, "operator", "key5101")
			} else {
				err = s.DisableTokenWithAudit(ctx, id, "operator")
			}
			if err != nil {
				t.Fatal(err)
			}
			var tokenAt, campaignAt string
			if err = s.db.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id=?`, id).Scan(&tokenAt); err != nil {
				t.Fatal(err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE token_id=?`, id).Scan(&campaignAt); err != nil {
				t.Fatal(err)
			}
			tokenVersion, e1 := parseTime(tokenAt)
			campaignVersion, e2 := parseTime(campaignAt)
			if e1 != nil || e2 != nil || !tokenVersion.After(campaignVersion) {
				t.Fatalf("token version %s must exceed old disabled campaign %s: %v %v", tokenAt, campaignAt, e1, e2)
			}
			if keyed {
				if err = s.DisableTokenWithAuditKey(ctx, id, "operator", "key5101"); err != nil {
					t.Fatalf("new receipt cannot replay: %v", err)
				}
			}
		})
	}
}
