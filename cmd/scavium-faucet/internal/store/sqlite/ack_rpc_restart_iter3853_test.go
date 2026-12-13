package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A durable in-flight broadcast fence survives closing every SQLite handle.
// A restarted process cannot turn a signed payout into sent until the fence
// has been reconciled; reopening the database is never reconciliation.
func TestAck3853RestartCannotBypassOrphanRPCFence(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart-rpc-fence.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 73)
	id := "rpc-fence-3853"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 73, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,?,?)`, id, hash.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	err = restarted.Ack(ctx, id, domain.Transaction{Hash: hash})
	if err == nil || !strings.Contains(err.Error(), "RPC broadcast window") {
		t.Fatalf("restart bypassed durable RPC fence: %v", err)
	}
	var status string
	if err = restarted.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("unexpected claim status %q: %v", status, err)
	}
	var n int
	if err = restarted.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, id).Scan(&n); err != nil || n != 0 {
		t.Fatalf("ACK left transaction despite rollback: count=%d err=%v", n, err)
	}
}

// The global RPC fence also excludes ACK of an unrelated claim: clearing a
// different payout must not race an unresolved broadcast in another process.
func TestAck3854UnrelatedOrphanRPCFenceBlocksAck(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "global-rpc-fence.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 74)
	id := "ack-other-3854"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 74, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'other-unresolved-3854',?)`, hash.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	err = restarted.Ack(ctx, id, domain.Transaction{Hash: hash})
	if err == nil || !strings.Contains(err.Error(), "RPC broadcast window") {
		t.Fatalf("unrelated orphan RPC fence bypassed: %v", err)
	}
	var status string
	if err = restarted.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("unexpected claim status %q: %v", status, err)
	}
}
