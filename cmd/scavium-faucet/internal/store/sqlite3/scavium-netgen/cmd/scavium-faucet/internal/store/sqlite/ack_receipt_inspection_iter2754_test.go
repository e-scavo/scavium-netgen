package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// A BLOB resolved_at is not a valid durable terminal ACK even if SQLite
// considers the value non-NULL. It must not be classified as unresolved either.
func TestAck2754RejectsNonTextResolution(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack2754.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 84)
	id := "ack2754"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 84, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=x'323032362D30312D30315430303A30303A30305A' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
		t.Fatalf("invalid pending resolution: %v %v", ok, e)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=NULL WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=CAST(resolved_at AS BLOB) WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
		t.Fatalf("invalid terminal resolution: %v %v", ok, e)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=CAST(resolved_at AS TEXT) WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
		t.Fatalf("restored ACK: %v %v", ok, e)
	}
}
