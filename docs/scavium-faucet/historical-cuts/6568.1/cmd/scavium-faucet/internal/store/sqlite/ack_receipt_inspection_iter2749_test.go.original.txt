package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestAck2749InspectCommittedAndInterrupted(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ack.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 79)
	id := "ack-inspect-2749"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 79, sender, 31337); err != nil {
		t.Fatal(err)
	}
	ok, err := s.InspectDurableAck2749(ctx, id, hash)
	if err != nil || ok {
		t.Fatalf("premature ack: %v %v", ok, err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ok, err = s.InspectDurableAck2749(ctx, id, hash)
	if err != nil || !ok {
		t.Fatalf("lost response not verified: %v %v", ok, err)
	}
	wrong, _, _ := signedFixture93(t, 80)
	if ok, err = s.InspectDurableAck2749(ctx, id, wrong); err == nil || ok {
		t.Fatalf("wrong hash accepted: %v %v", ok, err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE transactions SET tx_hash=? WHERE request_id=?`, wrong.Hex(), id); err != nil {
		t.Fatal(err)
	}
	if ok, err = s.InspectDurableAck2749(ctx, id, hash); err == nil || ok {
		t.Fatalf("corrupt transaction accepted: %v %v", ok, err)
	}
}

// Iter2751: readback must not interpret inconsistent journal or competing
// ownership as a valid response-lost ACK.
func TestAck2751ReadbackRejectsContradictoryJournal(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "ack-2751.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 81)
	id := "ack-inspect-2751"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 81, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:00Z' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.InspectDurableAck2749(ctx, id, hash); err == nil || ok {
		t.Fatalf("premature resolution accepted: %v %v", ok, err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=NULL WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=CAST(tx_hash AS BLOB) WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.InspectDurableAck2749(ctx, id, hash); err == nil || ok {
		t.Fatalf("blob journal accepted: %v %v", ok, err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=? WHERE claim_id=?`, hash.Hex(), id); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.InspectDurableAck2749(ctx, id, hash); err != nil || !ok {
		t.Fatalf("valid ACK not restored: %v %v", ok, err)
	}
}
