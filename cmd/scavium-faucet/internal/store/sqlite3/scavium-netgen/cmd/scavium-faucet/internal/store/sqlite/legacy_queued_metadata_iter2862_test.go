package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestLegacy2862QueuedMetadataStorageFailClosed(t *testing.T) {
	for _, column := range []string{"reason", "token_id", "token_symbol", "campaign_id", "invitation_code"} {
		t.Run(column, func(t *testing.T) {
			s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/queue.db")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			ctx := context.Background()
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at) VALUES('eligible-2862','0x1234567890123456789012345678901234567890','1','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,next_attempt_at) VALUES('deferred-2862','0x1234567890123456789012345678901234567890','1','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','2099-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			// The column names are fixed test literals, never untrusted inputs.
			_, err = s.db.ExecContext(ctx, `UPDATE requests SET `+column+`=CAST('evidence' AS BLOB) WHERE id='deferred-2862'`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.DequeueBatch(ctx, 1); err == nil || !strings.Contains(err.Error(), "queued chronology") {
				t.Fatalf("accepted BLOB metadata: %v", err)
			}
			var sending int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sending); err != nil || sending != 0 {
				t.Fatalf("partial reservation %d: %v", sending, err)
			}
		})
	}
}
