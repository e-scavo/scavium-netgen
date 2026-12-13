package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A trigger may create a new durable RPC marker after the initial ACK gate.
// The entire ACK, including that trigger, must roll back atomically.
func TestAck2744TriggerCreatedRPCMarkerRollsBack(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack-trigger.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 74)
	id := "ack-trigger-2744"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 74, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack_rpc_2744 AFTER UPDATE OF status ON requests WHEN NEW.status='sent' BEGIN INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,NEW.id,'`+hash.Hex()+`'); END`); err != nil {
		t.Fatal(err)
	}
	err = s.Ack(ctx, id, domain.Transaction{Hash: hash})
	if err == nil || !strings.Contains(err.Error(), "RPC broadcast window created") {
		t.Fatalf("trigger-injected RPC marker accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("request status %q: %v", status, err)
	}
	var markers, pending, transactions int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, id).Scan(&transactions); err != nil {
		t.Fatal(err)
	}
	if markers != 0 || pending != 1 || transactions != 0 {
		t.Fatalf("rollback markers=%d pending=%d transactions=%d", markers, pending, transactions)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack_rpc_2744`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("normal ACK after trigger removal: %v", err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("duplicate ACK accepted")
	}
}

// Iter2745: a marker injected at the journal-resolution boundary must also
// roll back the request, transaction and journal as a single unit.
func TestAck2745JournalTriggerCreatedRPCMarkerRollsBack(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack-journal-trigger.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 75)
	id := "ack-trigger-2745"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 75, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack_rpc_2745 AFTER UPDATE OF resolved_at ON signed_transaction_attempts WHEN NEW.resolved_at IS NOT NULL BEGIN INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,NEW.claim_id,NEW.tx_hash); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil || !strings.Contains(err.Error(), "RPC broadcast window created") {
		t.Fatalf("journal trigger injected RPC marker accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status %q: %v", status, err)
	}
	var markerCount, unresolved, txCount int
	for _, check := range []struct {
		query string
		out   *int
	}{
		{`SELECT count(*) FROM broadcast_inflight`, &markerCount},
		{`SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='ack-trigger-2745' AND resolved_at IS NULL`, &unresolved},
		{`SELECT count(*) FROM transactions WHERE request_id='ack-trigger-2745'`, &txCount},
	} {
		if err := s.db.QueryRowContext(ctx, check.query).Scan(check.out); err != nil {
			t.Fatal(err)
		}
	}
	if markerCount != 0 || unresolved != 1 || txCount != 0 {
		t.Fatalf("rollback marker=%d unresolved=%d transactions=%d", markerCount, unresolved, txCount)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack_rpc_2745`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("ACK after removing trigger: %v", err)
	}
}
