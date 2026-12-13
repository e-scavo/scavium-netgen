package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3895: reconciliation after a verified RPC handoff is performed in a
// different OS process, and a successor process cannot duplicate its commit.
func TestBroadcast3895HandoffReconcileSeparateProcesses(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "handoff-process.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 3895)
	const claim = "handoff-process-3895"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, hash, raw, 3895, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("3895")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		cmd := exec.Command(os.Args[0], "-test.run=^TestBroadcast3895Child$")
		cmd.Env = append(os.Environ(), "SCAVIUM_3895_CHILD=1", "SCAVIUM_3895_DB="+path, "SCAVIUM_3895_HASH="+hash.Hex(), fmt.Sprintf("SCAVIUM_3895_RUN=%d", i))
		out, e := cmd.CombinedOutput()
		if e != nil || !strings.Contains(string(out), fmt.Sprintf("RESOLVED_3895=%d", 1-i)) {
			t.Fatalf("child %d: %v %s", i, e, out)
		}
	}
	check, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	var status string
	var proofs, pending, barriers int
	if err = check.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = check.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err = check.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err = check.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || proofs != 1 || pending != 0 || barriers != 0 {
		t.Fatalf("status=%s proofs=%d pending=%d barriers=%d", status, proofs, pending, barriers)
	}
}

func TestBroadcast3895Child(t *testing.T) {
	if os.Getenv("SCAVIUM_3895_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_3895_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	hash := common.HexToHash(os.Getenv("SCAVIUM_3895_HASH"))
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("3895")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if os.Getenv("SCAVIUM_3895_CHAIN") == "31338" {
		rpc.chainID = 31338
	}
	fence, err := s.AcquireReconciliationFence(ctx, "operator-3895-"+os.Getenv("SCAVIUM_3895_RUN"), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if os.Getenv("SCAVIUM_3895_CHAIN") == "31338" {
		if err == nil || summary.Resolved != 0 {
			t.Fatalf("wrong chain not rejected: %+v %v", summary, err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatalf("unexpected broadcast: %d", rpc.sends)
	}
	fmt.Printf("RESOLVED_3895=%d\n", summary.Resolved)
}

// Iter3896: a wrong-chain RPC response from one process cannot poison the
// journal; a subsequent independent process on the signed chain can resolve it.
func TestBroadcast3896WrongChainProcessThenRecovery(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "handoff-wrong-chain.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 3896)
	const claim = "handoff-wrong-chain-3896"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, hash, raw, 3896, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("3895")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	for i, tc := range []struct{ chain, resolved string }{{"31338", "0"}, {"31337", "1"}, {"31337", "0"}} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestBroadcast3895Child$")
		cmd.Env = append(os.Environ(), "SCAVIUM_3895_CHILD=1", "SCAVIUM_3895_DB="+path, "SCAVIUM_3895_HASH="+hash.Hex(), "SCAVIUM_3895_CHAIN="+tc.chain, fmt.Sprintf("SCAVIUM_3895_RUN=%d", i))
		out, e := cmd.CombinedOutput()
		if e != nil || !strings.Contains(string(out), "RESOLVED_3895="+tc.resolved) {
			t.Fatalf("child %d: %v %s", i, e, out)
		}
		check, e := Open(path)
		if e != nil {
			t.Fatal(e)
		}
		var status string
		var proofs int
		if e = check.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); e != nil {
			t.Fatal(e)
		}
		if e = check.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); e != nil {
			t.Fatal(e)
		}
		check.Close()
		if i == 0 && (status != "sending" || proofs != 0) {
			t.Fatalf("wrong-chain child changed state: %s %d", status, proofs)
		}
		if i > 0 && (status != "confirmed" || proofs != 1) {
			t.Fatalf("recovery changed state: %s %d", status, proofs)
		}
	}
}
