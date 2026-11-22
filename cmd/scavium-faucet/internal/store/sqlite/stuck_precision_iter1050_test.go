package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestStuckPrecision1050ExcludesFutureSubmillisecond(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	// An updated_at in the future must not be treated as stuck even when
	// SQLite julianday rounds it to the same millisecond as the cutoff.
	// Iter1752: the old 2ms margin expired under race instrumentation and
	// could make this test pass or fail depending on scheduler latency.
	// Use a stable future instant; the submillisecond ordering case is
	// independently covered by TestStuckPrecision1050OldestWithinMillisecond.
	future := time.Now().UTC().Add(2 * time.Second)
	old := time.Now().UTC().Add(-time.Second)
	for _, entry := range []struct {
		id string
		at time.Time
	}{{"future1050", future}, {"old1050", old}} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,'0x0000000000000000000000000000000000000001','1','sending',?,?)`, entry.id, formatTime(entry.at), formatTime(entry.at))
		if err != nil {
			t.Fatal(err)
		}
	}
	// Iter1715: strict recovery integrity now rejects a future timestamp
	// globally rather than silently excluding it from a LIMIT page.
	if got, err := s.ListStuckSending(ctx, 0, 1); err == nil || len(got) != 0 {
		t.Fatalf("future reservation accepted: %+v %v", got, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id='future1050'`, formatTime(old), formatTime(old)); err != nil {
		t.Fatal(err)
	}
	got, err := s.ListStuckSending(ctx, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "future1050" {
		t.Fatalf("unexpected stuck candidates: %+v", got)
	}
	if _, err = s.ListStuckSending(ctx, -time.Second, 1); err == nil {
		t.Fatal("negative stuck age accepted")
	}
}

func TestStuckPrecision1050OldestWithinMillisecond(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	// Both timestamps share the same SQLite millisecond bucket, but the
	// lexicographically smaller ID is newer than the other claim.
	for _, entry := range []struct {
		id string
		at time.Time
	}{{"a-newer1050", base.Add(600 * time.Microsecond)}, {"z-older1050", base.Add(100 * time.Microsecond)}} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,'0x0000000000000000000000000000000000000001','1','sending',?,?)`, entry.id, formatTime(entry.at), formatTime(entry.at))
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListStuckSending(ctx, time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "z-older1050" {
		t.Fatalf("oldest full precision candidate: %+v", got)
	}
}
