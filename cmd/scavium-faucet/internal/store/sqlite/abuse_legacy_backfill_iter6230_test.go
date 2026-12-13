package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A successful UPDATE affected-row count is not proof of an unchanged audit
// record: an out-of-band trigger can modify it again before commit.
func TestAbuse6230BackfillRejectsTriggerSideEffects(t *testing.T) {
	for _, tc := range []struct{ name, trigger string }{
		{"revert_ip", `CREATE TRIGGER suspect_after_update AFTER UPDATE OF remote_ip ON abuse_signals BEGIN UPDATE abuse_signals SET remote_ip='2001:0DB8:0:0:0:0:0:0001' WHERE id=NEW.id; END;`},
		{"rewrite_sibling", `CREATE TRIGGER suspect_after_update AFTER UPDATE OF remote_ip ON abuse_signals BEGIN UPDATE abuse_signals SET score=score+1 WHERE id=2; END;`},
		{"rewrite_claim_id", `CREATE TRIGGER suspect_after_update AFTER UPDATE OF remote_ip ON abuse_signals BEGIN UPDATE abuse_signals SET claim_id='tampered' WHERE id=NEW.id; END;`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "side-effect.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			for i, ip := range []string{"2001:0DB8:0:0:0:0:0:0001", "192.0.2.2"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,score,created_at) VALUES ('captcha_failed',?,?, '2026-01-01T00:00:00Z')`, ip, i+3); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, tc.trigger); err != nil {
				t.Fatal(err)
			}
			if _, err := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 10, 2); err == nil {
				t.Fatal("normalizer committed with trigger-induced evidence rewrite")
			}
			var ip string
			var score int
			var claim string
			if err := s.db.QueryRowContext(ctx, `SELECT remote_ip,score,claim_id FROM abuse_signals WHERE id=1`).Scan(&ip, &score, &claim); err != nil {
				t.Fatal(err)
			}
			if ip != "2001:0DB8:0:0:0:0:0:0001" || score != 3 || claim != "" {
				t.Fatalf("page did not roll back: %s %d %q", ip, score, claim)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT score FROM abuse_signals WHERE id=2`).Scan(&score); err != nil {
				t.Fatal(err)
			}
			if score != 4 {
				t.Fatalf("sibling mutation committed: score=%d", score)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER suspect_after_update`); err != nil {
				t.Fatal(err)
			}
			page, err := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 10, 2)
			if err != nil || page.Updated != 1 {
				t.Fatalf("normal retry page=%+v err=%v", page, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=1`).Scan(&ip); err != nil {
				t.Fatal(err)
			}
			if !strings.EqualFold(ip, "2001:db8::1") {
				t.Fatalf("retry did not normalize: %s", ip)
			}
		})
	}
}
