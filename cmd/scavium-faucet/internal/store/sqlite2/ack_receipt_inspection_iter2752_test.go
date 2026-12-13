package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"path/filepath"
	"testing"
)

// A response-lost ACK cannot be classified as uncommitted if its claim state
// is malformed or belongs to a lifecycle outside the ACK protocol.
func TestAck2752UnknownStatusFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack-2752.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := "ack-inspect-2752"
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','pending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.Address{}.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := s.InspectDurableAck2749(ctx, id, common.HexToHash("0x01")); err == nil || ok {
		t.Fatalf("unknown state accepted: %v %v", ok, err)
	}
	_, err = s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, id)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := s.InspectDurableAck2749(ctx, id, common.HexToHash("0x01")); err != nil || ok {
		t.Fatalf("sending without ack should be unresolved: %v %v", ok, err)
	}
}

// Iter2753: a pending signed attempt for a different hash is not evidence
// that the requested hash can safely be retried or considered absent.
func TestAck2753SendingJournalHashMismatchFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack-2753.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 83)
	id := "ack-inspect-2753"
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 83, sender, 31337); err != nil {
		t.Fatal(err)
	}
	wrong := common.HexToHash("0x03")
	if ok, err := s.InspectDurableAck2749(ctx, id, wrong); err == nil || ok {
		t.Fatalf("mismatched journal hash accepted: %v %v", ok, err)
	}
	if ok, err := s.InspectDurableAck2749(ctx, id, hash); err != nil || ok {
		t.Fatalf("valid unresolved journal: %v %v", ok, err)
	}
}
