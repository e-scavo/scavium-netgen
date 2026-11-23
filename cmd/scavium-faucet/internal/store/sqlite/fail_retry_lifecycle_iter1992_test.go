package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter1992: canonical retry scheduling must retain both the 30-second
// backoff and terminal dead-letter semantics across consecutive attempts.
func TestFail1992RetryAndTerminalDeadline(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	past := formatTime(time.Now().UTC().Add(-time.Minute))
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?)`, "retry-1992", "0x0000000000000000000000000000000000001234", "1", "sending", past, past)
	if err != nil {
		t.Fatal(err)
	}
	before := time.Now().UTC()
	if err := s.Fail(ctx, "retry-1992", "first", 2); err != nil {
		t.Fatal(err)
	}
	var raw, status string
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT next_attempt_at,status,retry_count FROM requests WHERE id='retry-1992'`).Scan(&raw, &status, &count); err != nil {
		t.Fatal(err)
	}
	deadline, err := parseTime(raw)
	if err != nil || raw != formatTime(deadline) || status != "queued" || count != 1 || deadline.Before(before.Add(30*time.Second)) || deadline.After(time.Now().UTC().Add(31*time.Second)) {
		t.Fatalf("bad retry: %q %s %d %v", raw, status, count, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id='retry-1992'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Fail(ctx, "retry-1992", "terminal", 2); err != nil {
		t.Fatal(err)
	}
	var next any
	if err := s.db.QueryRowContext(ctx, `SELECT next_attempt_at,status,retry_count FROM requests WHERE id='retry-1992'`).Scan(&next, &status, &count); err != nil {
		t.Fatal(err)
	}
	if next != nil || status != "failed" || count != 2 {
		t.Fatalf("bad terminal: %v %s %d", next, status, count)
	}
}
