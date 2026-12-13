package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAck2732RejectsLiveAndOrphanRPCMarker(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ack-rpc.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if first.broadcastLock != nil {
			first.releaseBroadcastProcessLock()
		}
		_ = first.Close()
	}()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	hash, raw, sender := signedFixture93(t, 73)
	id := "ack-rpc-2732"
	if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := first.PrepareSignedTransaction(ctx, id, hash, raw, 73, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := first.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err := second.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil || !strings.Contains(err.Error(), "RPC broadcast window") {
		t.Fatalf("Ack during RPC: %v", err)
	}
	var status string
	if err := second.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status %q: %v", status, err)
	}
	if err := first.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	// Iter2733: the same exclusion must survive the sender's death. A
	// durable orphan marker is not a live Go mutex; Ack must still refuse.
	if _, err := first.db.ExecContext(ctx, `INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,?,?)`, id, hash.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := second.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil || !strings.Contains(err.Error(), "RPC broadcast window") {
		t.Fatalf("Ack accepted orphan durable RPC marker: %v", err)
	}
	if err := second.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("orphan marker changed status %q: %v", status, err)
	}
	// The test deliberately does not authorize an ACK without the normal
	// chain/worker evidence; it only proves the extra exclusion boundary.
}
