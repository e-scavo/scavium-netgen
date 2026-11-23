package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter1991: a successful unsigned retry must not create a timestamp that
// the recovery inventory subsequently rejects as noncanonical.
func TestFail1991PersistsCanonicalRetryDeadline(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC().Add(-time.Minute))
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?)`, "retry-1991", "0x0000000000000000000000000000000000001234", "1", "sending", now, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Fail(ctx, "retry-1991", "retry", 3); err != nil {
		t.Fatal(err)
	}
	var raw, status string
	var retries int
	if err := s.db.QueryRowContext(ctx, `SELECT next_attempt_at,status,retry_count FROM requests WHERE id=?`, "retry-1991").Scan(&raw, &status, &retries); err != nil {
		t.Fatal(err)
	}
	parsed, err := parseTime(raw)
	if err != nil || raw != formatTime(parsed) {
		t.Fatalf("noncanonical retry deadline %q: %v", raw, err)
	}
	if status != "queued" || retries != 1 {
		t.Fatalf("wrong retry transition: %s %d", status, retries)
	}
}
