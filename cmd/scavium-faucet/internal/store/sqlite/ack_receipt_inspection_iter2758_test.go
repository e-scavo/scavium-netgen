package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter2758-2759: crash markers must bind to the same signed hash; even
// an apparently harmless pending ACK must not hide contradictory RPC evidence.
func TestAck2758BarrierHashBindingAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ack-barrier.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 88)
	id := "ack-barrier-2758"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 88, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES (1,?,?)`, id, "0x1234"); err != nil {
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
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
		t.Fatalf("mismatched barrier accepted: %v %v", ok, e)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET tx_hash=?`, hash.Hex()); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || ok {
		t.Fatalf("matching unresolved barrier rejected: %v %v", ok, e)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET tx_hash=CAST(tx_hash AS BLOB)`); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
		t.Fatalf("blob barrier accepted: %v %v", ok, e)
	}
}

// Iter2759: clearing a crash marker is not itself an ACK. A later durable
// ACK is independently committed and remains verifiable after reopening.
func TestAck2759BarrierClearThenAckDurableAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ack-barrier-clear.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 89)
	id := "ack-barrier-2759"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 89, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES (1,?,?)`, id, hash.Hex()); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || ok {
		t.Fatalf("unresolved RPC barrier should not prove ACK: %v %v", ok, e)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("ACK succeeded while RPC barrier remains")
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM broadcast_inflight WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	// This direct deletion is a controlled fixture, not a production recovery
	// instruction. Production must verify canonical chain evidence first.
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || ok {
		t.Fatalf("barrier clearance misread as ACK: %v %v", ok, e)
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
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
		t.Fatalf("durable ACK lost across reopen: %v %v", ok, e)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("duplicate ACK accepted after reopen")
	}
}
