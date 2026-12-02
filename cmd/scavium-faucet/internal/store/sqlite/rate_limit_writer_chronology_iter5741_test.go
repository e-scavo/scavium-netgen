package sqlite

import (
	"context"
	"testing"
	"time"
)

// A durable quota writer must reject the same out-of-bucket chronology that
// the read-only Wallet eligibility snapshot already rejects. Otherwise a
// corrupt row could still be incremented and allow a new request to proceed.
func TestIter5741RateLimitWriterRejectsOutOfBucketEvidence(t *testing.T) {
	for _, field := range []string{"both-before-bucket", "created-before-bucket"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.Allow(ctx, "ip:5741", 3, 24*time.Hour); err != nil {
				t.Fatal(err)
			}
			var start string
			if err := s.db.QueryRowContext(ctx, `SELECT window_start FROM rate_limits WHERE limit_key='ip:5741'`).Scan(&start); err != nil {
				t.Fatal(err)
			}
			old := formatTime(time.Now().UTC().Add(-48 * time.Hour))
			// Make the chronology consistently historical so that neither a
			// parse error nor updated_at < created_at masks the bucket fault.
			if _, err := s.db.ExecContext(ctx, `UPDATE rate_limits SET created_at=?,updated_at=? WHERE limit_key='ip:5741'`, old, old); err != nil {
				t.Fatal(err)
			}
			if field == "created-before-bucket" {
				// Even with an otherwise valid updated_at, created_at is
				// outside the bucket and must not authorize more requests.
				if _, err := s.db.ExecContext(ctx, `UPDATE rate_limits SET updated_at=? WHERE limit_key='ip:5741'`, formatTime(time.Now().UTC())); err != nil {
					t.Fatal(err)
				}
			}
			before := 0
			if err := s.db.QueryRowContext(ctx, `SELECT count FROM rate_limits WHERE limit_key='ip:5741'`).Scan(&before); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Allow(ctx, "ip:5741", 3, 24*time.Hour); err == nil {
				t.Fatalf("writer accepted %s outside bucket starting %s", field, start)
			}
			var after int
			if err := s.db.QueryRowContext(ctx, `SELECT count FROM rate_limits WHERE limit_key='ip:5741'`).Scan(&after); err != nil {
				t.Fatal(err)
			}
			if after != before {
				t.Fatalf("rejected writer changed counter: %d -> %d", before, after)
			}
		})
	}
}
