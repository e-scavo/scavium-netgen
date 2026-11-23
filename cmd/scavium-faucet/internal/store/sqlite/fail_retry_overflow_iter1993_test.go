package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter1993: corrupted retry counters cannot overflow a Go duration or
// authorize an unsigned transition; the original row remains untouched.
func TestFail1993RejectsOverflowingRetryCounter(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	past := formatTime(time.Now().UTC().Add(-time.Minute))
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,retry_count,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, "retry-1993", "0x0000000000000000000000000000000000001234", "1", "sending", int64(9223372036854775807), past, past)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Fail(ctx, "retry-1993", "retry", 3); err == nil {
		t.Fatal("overflowing retry counter accepted")
	}
	var status string
	var count int64
	if err := s.db.QueryRowContext(ctx, `SELECT status,retry_count FROM requests WHERE id='retry-1993'`).Scan(&status, &count); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || count != int64(9223372036854775807) {
		t.Fatalf("mutated corrupt row: %s %d", status, count)
	}
}
