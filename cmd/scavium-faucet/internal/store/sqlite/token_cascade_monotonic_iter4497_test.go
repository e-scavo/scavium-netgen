package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestToken4497DisableCascadeMonotonicFutureCampaign(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token4497"
	seedToken4459(t, s, id)
	future := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, formatTime(future), id+"-campaign"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key4497"); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"campaigns", "faucet_tokens"} {
		var stamp string
		target := id
		if table == "campaigns" {
			target = id + "-campaign"
		}
		if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM `+table+` WHERE id=?`, target).Scan(&stamp); err != nil {
			t.Fatal(err)
		}
		got, err := parseTime(stamp)
		if err != nil || !got.After(future) {
			t.Fatalf("%s version=%q err=%v", table, stamp, err)
		}
	}
	if err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key4497"); err != nil {
		t.Fatalf("replay: %v", err)
	}
}

func TestToken4498CascadeMultipleCampaignsAndRollback(t *testing.T) {
	for _, inject := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "rollback"}[inject], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "token4498"
			seedToken4459(t, s, id)
			future := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
			future2 := future.Add(48 * time.Hour)
			if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, formatTime(future), id+"-campaign"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,enabled,created_at,updated_at) VALUES(?,'Second',?,'public',1,?,?)`, id+"-second", id, formatTime(future), formatTime(future2)); err != nil {
				t.Fatal(err)
			}
			if inject {
				if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject4498 BEFORE INSERT ON admin_token_request_results BEGIN SELECT RAISE(ABORT,'rollback'); END`); err != nil {
					t.Fatal(err)
				}
			}
			err := s.DisableTokenWithAuditKey(ctx, id, "operator", "key4498")
			if inject && err == nil || !inject && err != nil {
				t.Fatalf("disable err=%v", err)
			}
			for _, target := range []string{id, id + "-campaign", id + "-second"} {
				table := "campaigns"
				if target == id {
					table = "faucet_tokens"
				}
				var enabled int
				var stamp string
				if err := s.db.QueryRowContext(ctx, `SELECT enabled,updated_at FROM `+table+` WHERE id=?`, target).Scan(&enabled, &stamp); err != nil {
					t.Fatal(err)
				}
				if inject {
					if enabled != 1 {
						t.Fatalf("rollback %s enabled=%d", target, enabled)
					}
				} else {
					got, err := parseTime(stamp)
					if enabled != 0 || err != nil || !got.After(future2) {
						t.Fatalf("cascade %s enabled=%d stamp=%q err=%v", target, enabled, stamp, err)
					}
				}
			}
			var receipts int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='key4498'`).Scan(&receipts); err != nil {
				t.Fatal(err)
			}
			if receipts != 0 && inject || receipts != 1 && !inject {
				t.Fatalf("receipts=%d", receipts)
			}
		})
	}
}
