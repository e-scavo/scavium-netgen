package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// An ACK response lost after commit must not be mistaken for a healthy
// durable ACK when its transaction lifecycle has been corrupted independently.
func TestAck3197RejectsContradictoryTransactionLifecycle(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack3197.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 97)
	id := "ack3197"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 97, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
		t.Fatalf("valid durable ACK: %v %v", ok, e)
	}
	for _, status := range []any{"failed", "confirmed", "queued", 123} {
		if _, err = s.db.ExecContext(ctx, `UPDATE transactions SET status=? WHERE request_id=?`, status, id); err != nil {
			t.Fatal(err)
		}
		if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
			t.Fatalf("contradictory status %v accepted: %v %v", status, ok, e)
		}
	}
	// Explicit sent is valid as well as the historical empty status.
	if _, err = s.db.ExecContext(ctx, `UPDATE transactions SET status='sent' WHERE request_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
		t.Fatalf("restored ACK: %v %v", ok, e)
	}
}
