package sqlite

import (
	"context"
	"testing"
	"time"
)

// A read-only rate snapshot must reject the same SQLite storage-class
// corruption rejected by Allow. database/sql can Scan a BLOB containing
// RFC3339 bytes into a Go string, which is not sufficient ledger evidence.
func TestIter5749RateLimitSnapshotRejectsBlobChronology(t *testing.T) {
	for _, field := range []string{"created_at", "updated_at"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			key := "ip:5749"
			if decision, err := s.Allow(ctx, key, 1, time.Hour); err != nil || !decision.Allowed {
				t.Fatalf("setup: %+v %v", decision, err)
			}
			// Corrupt the SQLite type, not the timestamp text.
			if _, err := s.db.ExecContext(ctx, `UPDATE rate_limits SET `+field+`=CAST(`+field+` AS BLOB) WHERE limit_key=?`, key); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			if limited, _, err := s.RateLimitExceededAt(ctx, key, 1, time.Hour, now); err == nil {
				t.Fatalf("read-only eligibility accepted BLOB %s, limited=%v", field, limited)
			}
			if _, err := s.Allow(ctx, key, 1, time.Hour); err == nil {
				t.Fatalf("writer accepted BLOB %s", field)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT count FROM rate_limits WHERE limit_key=?`, key).Scan(&count); err != nil || count != 1 {
				t.Fatalf("corruption changed durable count: %d %v", count, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE rate_limits SET `+field+`=CAST(`+field+` AS TEXT) WHERE limit_key=?`, key); err != nil {
				t.Fatal(err)
			}
			if limited, _, err := s.RateLimitExceededAt(ctx, key, 1, time.Hour, time.Now().UTC()); err != nil || !limited {
				t.Fatalf("restored evidence invalid: %v %v", limited, err)
			}
		})
	}
}
