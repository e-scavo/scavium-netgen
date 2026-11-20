package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestQueueChronology859RecoveryAndDequeue(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	// The lexical order is opposite the chronological order.
	for _, item := range []struct{ id, status, created string }{
		{"early", "received", "2026-01-01T13:00:00+03:00"},
		{"late", "received", "2026-01-01T11:00:00Z"},
	} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?, '0x0000000000000000000000000000000000000001','1',?,?,?)`, item.id, item.status, item.created, item.created)
		if err != nil {
			t.Fatal(err)
		}
	}
	if n, err := s.RecoverReceivedClaims(ctx, 1); err != nil || n != 1 {
		t.Fatalf("recovery: %d %v", n, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='early'`).Scan(&status); err != nil || status != "queued" {
		t.Fatalf("early status=%s err=%v", status, err)
	}
	// Add a second queued claim with an earlier actual timestamp.
	_, err := s.db.ExecContext(ctx, `UPDATE requests SET status='queued' WHERE id='late'`)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := s.DequeueBatch(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch) != 1 || batch[0].ID != "early" {
		t.Fatalf("dequeue chronological order: %+v", batch)
	}
}

func TestQueueChronology859StuckSendingAndBoundaries(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	for _, item := range []struct{ id, updated string }{
		{"older", time.Now().UTC().Add(-3 * time.Hour).Format(time.RFC3339)},
		{"newer", time.Now().UTC().Add(-2 * time.Hour).Format(time.RFC3339)},
		{"invalid", "not-a-date"},
	} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,'0x0000000000000000000000000000000000000001','1','sending','2026-01-01T00:00:00Z',?)`, item.id, item.updated)
		if err != nil {
			t.Fatal(err)
		}
	}
	// Iter1151: newer fail-closed inventory validation rejects malformed dates.
	if _, err := s.ListStuckSending(ctx, time.Hour, 10); err == nil {
		t.Fatal("malformed reservation timestamp must fail closed")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id='invalid'`, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	got, err := s.ListStuckSending(ctx, time.Hour, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "older" || got[1].ID != "newer" {
		t.Fatalf("stuck ordering and malformed exclusion: %+v", got)
	}
	if _, err := (*Store)(nil).ListStuckSending(ctx, time.Hour, 1); err == nil {
		t.Fatal("nil store accepted")
	}
	if _, err := s.ListStuckSending(nil, time.Hour, 1); err == nil {
		t.Fatal("nil context accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.ListStuckSending(canceled, time.Hour, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context: %v", err)
	}
}
