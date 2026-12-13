package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3226: a trigger that installs a live reconciliation lease while the
// RPC marker is being deleted must not commit the authority transfer.
func TestBroadcast3226DeleteTriggerCannotInstallLiveFence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "handoff-fence.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 3226)
	const id = "handoff-fence-3226"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 3226, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	reader := &switchingBroadcastChain2742{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 105}, chainID: 31337}
	expiry := time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER install_fence_3226 AFTER DELETE ON broadcast_inflight BEGIN UPDATE reconciliation_fence SET generation=generation+1,owner='unexpected-operator',expires_at='`+expiry+`' WHERE id=1; END`); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("committed barrier release with concurrent live fence")
	}
	var barriers int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil || barriers != 1 {
		t.Fatalf("marker not rolled back: %d %v", barriers, err)
	}
	var owner string
	if err := s.db.QueryRowContext(ctx, `SELECT owner FROM reconciliation_fence WHERE id=1`).Scan(&owner); err != nil || owner != "" {
		t.Fatalf("fence trigger not rolled back: %q %v", owner, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER install_fence_3226`); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err != nil {
		t.Fatalf("safe retry: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil || barriers != 0 {
		t.Fatalf("barrier after safe retry: %d %v", barriers, err)
	}
}
