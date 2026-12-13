package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestLegacy2863QueuedClaimControlCharactersFailClosed(t *testing.T) {
	for _, bad := range []string{"embedded\nnewline", "embedded\ttab", "embedded\x00nul", "embedded\x7fdel"} {
		t.Run(strings.ReplaceAll(bad, "\n", "newline"), func(t *testing.T) {
			s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/queue.db")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"eligible-2863", bad} {
				retry := ""
				if id == bad {
					retry = "2099-01-01T00:00:00Z"
				}
				_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,next_attempt_at) VALUES(?, '0x1234567890123456789012345678901234567890','1','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',NULLIF(?,''))`, id, retry)
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err = s.DequeueBatch(ctx, 1); err == nil || !strings.Contains(err.Error(), "queued chronology") {
				t.Fatalf("accepted control-character claim ID: %v", err)
			}
			var sending int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sending); err != nil || sending != 0 {
				t.Fatalf("partial reservation: %d %v", sending, err)
			}
		})
	}
}

func TestLegacy2864QueuedInvalidUTF8IdentityFailClosed(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/queue.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at) VALUES('eligible-2864','0x1234567890123456789012345678901234567890','1','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,next_attempt_at) VALUES(CAST(X'626164FF6964' AS TEXT),'0x1234567890123456789012345678901234567890','1','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','2099-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.DequeueBatch(ctx, 1); err == nil || !strings.Contains(err.Error(), "queued chronology") {
		t.Fatalf("accepted invalid UTF-8 claim ID: %v", err)
	}
	var sending int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sending); err != nil || sending != 0 {
		t.Fatalf("partial reservation: %d %v", sending, err)
	}
}
