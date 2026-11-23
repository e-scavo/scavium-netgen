package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter1978: metadata BLOBs can be silently coerced by Scan. All unsigned
// reservations must be checked even when corrupt rows fall outside LIMIT.
func TestStuckSending1978RejectsBlobMetadataOutsidePage(t *testing.T) {
	for _, column := range []string{"token_id", "token_symbol", "campaign_id", "invitation_code"} {
		t.Run(column, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"a-valid", "z-blob"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?, '0x0000000000000000000000000000000000001234', '1', 'sending', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z')`, id); err != nil {
					t.Fatal(err)
				}
			}
			// Column is drawn from a fixed test-only whitelist, not user input.
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+column+` = CAST('legacy' AS BLOB) WHERE id='z-blob'`); err != nil {
				t.Fatal(err)
			}
			claims, err := s.ListStuckSending(ctx, time.Hour, 1)
			if err == nil || !strings.Contains(err.Error(), "invalid SQLite storage types") || claims != nil {
				t.Fatalf("accepted corrupt metadata: claims=%v err=%v", claims, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+column+` = 'legacy' WHERE id='z-blob'`); err != nil {
				t.Fatal(err)
			}
			claims, err = s.ListStuckSending(ctx, time.Hour, 1)
			if err != nil || len(claims) != 1 || claims[0].ID != "a-valid" {
				t.Fatalf("repaired metadata rejected: claims=%v err=%v", claims, err)
			}
		})
	}
}
