package sqlite

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// Iter2442-2443: both retry and terminal failed-send releases must roll back
// when cancellation arrives after SQL postconditions but before Commit.
// The next independent operation must see the original sending reservation.
func TestFail2443CanceledPrecommitIndependentRecovery(t *testing.T) {
	for _, maxRetries := range []int{1, 3} {
		t.Run(fmt.Sprintf("maxRetries=%d", maxRetries), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := fmt.Sprintf("fail-cancel-2443-%d", maxRetries)
			past := formatTime(time.Now().UTC().Add(-time.Minute))
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?)`, id, "0x0000000000000000000000000000000000001234", "1", "sending", past, past); err != nil {
				t.Fatal(err)
			}
			canceled, cancel := context.WithCancel(ctx)
			defer cancel()
			reached := false
			checkpoint := context.WithValue(canceled, failPrecommitCheckpointKey2443{}, func() { reached = true; cancel() })
			err := s.Fail(checkpoint, id, "timeout", maxRetries)
			if !reached || !errors.Is(err, context.Canceled) {
				t.Fatalf("checkpoint=%v err=%v", reached, err)
			}
			var status string
			var retries int
			var reason string
			if err := s.db.QueryRowContext(ctx, `SELECT status,retry_count,COALESCE(reason,'') FROM requests WHERE id=?`, id).Scan(&status, &retries, &reason); err != nil {
				t.Fatal(err)
			}
			if status != "sending" || retries != 0 || reason != "" {
				t.Fatalf("partial release: %s retries=%d reason=%q", status, retries, reason)
			}
			if err := s.Fail(ctx, id, "timeout", maxRetries); err != nil {
				t.Fatalf("successor retry: %v", err)
			}
			expected := "queued"
			if maxRetries == 1 {
				expected = "failed"
			}
			if err := s.db.QueryRowContext(ctx, `SELECT status,retry_count FROM requests WHERE id=?`, id).Scan(&status, &retries); err != nil {
				t.Fatal(err)
			}
			if status != expected || retries != 1 {
				t.Fatalf("successor status=%s retries=%d", status, retries)
			}
		})
	}
}
