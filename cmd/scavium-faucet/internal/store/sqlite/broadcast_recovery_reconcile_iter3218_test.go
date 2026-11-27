package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3218: release of a stranded broadcast barrier is not an ACK. A separate
// canonical reconciliation must resolve the signed journal exactly once.
func TestBroadcast3218StrictReleaseThenCanonicalReconciliation(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "handoff.db")
	s, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 3218)
	const id = "handoff-3218"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 3218, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	reader := &switchingBroadcastChain2742{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 105}, chainID: 1}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("wrong network released barrier")
	}
	reader.chainID = 31337
	reader.chainReader2703.head = 101
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("immature receipt released barrier")
	}
	reader.chainReader2703.head = 105
	// Iter3223: the durable RPC marker excludes even a fresh reconciliation
	// lease. Releasing the barrier transfers authority; it does not grant a
	// lease or resolve the journal on behalf of a new worker.
	if lease, leaseErr := s.AcquireReconciliationFence(ctx, "reconciler-3223", time.Minute); leaseErr == nil {
		_ = s.ReleaseReconciliationFence(ctx, *lease)
		t.Fatal("reconciliation lease acquired while RPC marker was stranded")
	}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err != nil {
		t.Fatal(err)
	}
	// Iter3224: after the verified handoff, reconciliation may acquire its
	// own lease. The lease must be explicitly released before the legacy
	// unfenced reconciliation fixture proceeds.
	lease, leaseErr := s.AcquireReconciliationFence(ctx, "reconciler-3224", time.Minute)
	if leaseErr != nil {
		t.Fatalf("handoff did not unlock reconciliation authority: %v", leaseErr)
	}
	if err = s.ReleaseReconciliationFence(ctx, *lease); err != nil {
		t.Fatal(err)
	}
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("premature ACK %q %v", status, err)
	}
	// Impl26/3221: authority transfer must survive a full process-style
	// SQLite close/reopen before reconciliation. A released marker is not a
	// committed ACK, and the signed journal must remain unresolved.
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	var unresolved, barriers int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("signed journal after restart=%d %v", unresolved, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil || barriers != 0 {
		t.Fatalf("RPC barrier after restart=%d %v", barriers, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("premature ACK after restart %q %v", status, err)
	}
	chainRPC := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: receipt}
	// Iter3219: after the barrier is released, the journal still cannot be
	// resolved by a different chain or a noncanonical receipt.
	chainRPC.chainID = 1
	if _, err = s.ReconcileConfirmedSignedTransactions(ctx, chainRPC, 3); err == nil {
		t.Fatal("wrong-chain reconciliation accepted after release")
	}
	chainRPC.chainID = 31337
	chainRPC.receipt.BlockHash = common.HexToHash("0xbadbeef")
	if _, err = s.ReconcileConfirmedSignedTransactions(ctx, chainRPC, 3); err == nil {
		t.Fatal("noncanonical reconciliation accepted after release")
	}
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("unsafe resolution %q %v", status, err)
	}
	chainRPC.receipt.BlockHash = header.Hash()
	first, err := s.ReconcileConfirmedSignedTransactions(ctx, chainRPC, 3)
	if err != nil || first.Resolved != 1 {
		t.Fatalf("reconcile %+v %v", first, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("missing confirmation %q %v", status, err)
	}
	second, err := s.ReconcileConfirmedSignedTransactions(ctx, chainRPC, 3)
	if err != nil || second.Inspected != 0 {
		t.Fatalf("duplicate reconciliation %+v %v", second, err)
	}
	var remaining int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("barrier=%d %v", remaining, err)
	}
	if hash == (common.Hash{}) {
		t.Fatal("invalid fixture")
	}
}
