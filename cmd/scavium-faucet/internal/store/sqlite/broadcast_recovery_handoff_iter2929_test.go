package sqlite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2929: simulate a crashed RPC sender, a separate recovery process, and a
// third process observing the durable ACK. This is an offline lifecycle test:
// canonical evidence is represented by the known signed fixture, NOT by an RPC.
func TestBroadcast2929SIGKILLRecoveryAckAndIndependentObserver(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux SIGKILL required")
	}
	path := filepath.Join(t.TempDir(), "rpc-recovery.db")
	ready := filepath.Join(t.TempDir(), "ready")
	child := exec.Command(os.Args[0], "-test.run=^TestBroadcast2915SIGKILLChild$")
	child.Env = append(os.Environ(), "SCAVIUM_2915_CHILD=yes", "SCAVIUM_2915_DB="+path, "SCAVIUM_2915_READY="+ready)
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("sender never entered RPC window")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err == nil {
		t.Fatal("sender did not die")
	}
	recovery := exec.Command(os.Args[0], "-test.run=^TestBroadcast2929RecoveryChild$")
	recovery.Env = append(os.Environ(), "SCAVIUM_2929_RECOVER=yes", "SCAVIUM_2929_DB="+path)
	if out, err := recovery.CombinedOutput(); err != nil {
		t.Fatalf("recovery failed: %v\n%s", err, out)
	}
	observer := exec.Command(os.Args[0], "-test.run=^TestBroadcast2929ObserverChild$")
	observer.Env = append(os.Environ(), "SCAVIUM_2929_OBSERVE=yes", "SCAVIUM_2929_DB="+path)
	if out, err := observer.CombinedOutput(); err != nil {
		t.Fatalf("observer failed: %v\n%s", err, out)
	}
}

func TestBroadcast2929RecoveryChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2929_RECOVER") != "yes" {
		return
	}
	ctx := context.Background()
	s, err := Open(os.Getenv("SCAVIUM_2929_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const id = "signed-rpc-killed-2915"
	var storedHash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	hash := common.HexToHash(storedHash)
	if _, err := s.AcquireReconciliationFence(ctx, "premature-recovery-2929", time.Minute); err == nil {
		t.Fatal("orphaned RPC window did not block reconciliation")
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("ACK accepted before RPC window resolution")
	}
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 11}, 3); err == nil {
		t.Fatal("insufficient confirmations released orphan barrier")
	}
	// Iter2930: a contradictory canonical header must not clear the crash barrier.
	wrongHeader := &types.Header{Number: big.NewInt(10), Extra: []byte("contradictory-block")}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: wrongHeader, head: 12}, 3); err == nil {
		t.Fatal("noncanonical receipt released crash barrier")
	}
	var retained int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=? AND tx_hash=?`, id, hash.Hex()).Scan(&retained); err != nil || retained != 1 {
		t.Fatalf("failed canonical proof changed marker: count=%d err=%v", retained, err)
	}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 12}, 3); err != nil {
		t.Fatalf("canonical offline recovery release: %v", err)
	}
	if ok, err := s.InspectDurableAck2749(ctx, id, hash); err != nil || ok {
		t.Fatalf("barrier clearance falsely implies ACK: %v %v", ok, err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("durable ACK: %v", err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("duplicate ACK accepted")
	}
}

func TestBroadcast2929ObserverChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2929_OBSERVE") != "yes" {
		return
	}
	ctx := context.Background()
	s, err := Open(os.Getenv("SCAVIUM_2929_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var storedHash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, "signed-rpc-killed-2915").Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	hash := common.HexToHash(storedHash)
	if ok, err := s.InspectDurableAck2749(ctx, "signed-rpc-killed-2915", hash); err != nil || !ok {
		t.Fatalf("ACK not durable after process handoff: %v %v", ok, err)
	}
	var markers, txs, unresolved int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM broadcast_inflight").Scan(&markers); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM transactions WHERE request_id=?", "signed-rpc-killed-2915").Scan(&txs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL", "signed-rpc-killed-2915").Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if markers != 0 || txs != 1 || unresolved != 0 {
		t.Fatalf("inconsistent handoff markers=%d tx=%d unresolved=%d", markers, txs, unresolved)
	}
	if err := s.AuthorizeSignedBroadcast(ctx, "signed-rpc-killed-2915", common.HexToHash(hash.Hex())); err == nil {
		t.Fatal("resolved signed payload reauthorized")
	}
}
