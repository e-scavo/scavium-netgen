package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A contradictory terminal transition during the RPC must not erase the
// recovery marker. Restoring the original journal permits clean completion.
func TestBroadcast2730EndRejectsResolvedJournalDuringRPC(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "end-journal.db"))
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
	hash, raw, sender := signedFixture93(t, 39)
	id := "end-journal-2730"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 39, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='confirmed' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.EndSignedBroadcast(ctx, id, hash); err == nil || !strings.Contains(err.Error(), "journal ownership") {
		t.Fatalf("contradictory journal accepted: %v", err)
	}
	var markers int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil || markers != 1 {
		t.Fatalf("marker lost: %d %v", markers, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	// Iter2731: independently reject a journal attempt marked resolved while
	// the request still says sending. Both halves must agree at release.
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.EndSignedBroadcast(ctx, id, hash); err == nil || !strings.Contains(err.Error(), "journal ownership") {
		t.Fatalf("resolved signed attempt accepted: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil || markers != 1 {
		t.Fatalf("marker lost after resolved attempt: %d %v", markers, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=NULL WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
