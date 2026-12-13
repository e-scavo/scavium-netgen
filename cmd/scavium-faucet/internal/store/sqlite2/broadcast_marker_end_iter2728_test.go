package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A corrupted marker must never be cleared by SQLite's implicit affinity
// conversions, even if its printed value appears to match the owner.
func TestBroadcast2728EndRejectsAlteredMarkerStorageClass(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "end-marker.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s.broadcastLock != nil {
			s.releaseBroadcastProcessLock()
		}
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	hash, raw, sender := signedFixture93(t, 38)
	id := "end-marker-2728"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 38, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET claim_id=CAST(claim_id AS BLOB)`); err != nil {
		t.Fatal(err)
	}
	if err := s.EndSignedBroadcast(ctx, id, hash); err == nil || !strings.Contains(err.Error(), "storage class") {
		t.Fatalf("corrupt marker was released: %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("barrier lost: %d %v", n, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET claim_id=CAST(claim_id AS TEXT)`); err != nil {
		t.Fatal(err)
	}
	// Iter2729: the hash column is independently vulnerable to BLOB/TEXT
	// equivalence; neither column may authorize a coerced delete.
	if _, err := s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET tx_hash=CAST(tx_hash AS BLOB)`); err != nil {
		t.Fatal(err)
	}
	if err := s.EndSignedBroadcast(ctx, id, hash); err == nil || !strings.Contains(err.Error(), "storage class") {
		t.Fatalf("BLOB hash marker was released: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET tx_hash=CAST(tx_hash AS TEXT)`); err != nil {
		t.Fatal(err)
	}
	if err := s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
