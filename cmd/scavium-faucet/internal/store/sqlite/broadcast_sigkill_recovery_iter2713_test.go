package sqlite

import (
	"context"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2713-2715: a real killed broadcaster leaves a durable marker; a distinct
// process may transfer ownership only after canonical successful evidence.
// Neither this recovery transition nor fencing may fabricate an ACK or resend.
func TestBroadcast2713SIGKILLVerifiedRecoveryHandoff(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux flock and SIGKILL")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "recovery.db")
	ready := filepath.Join(dir, "ready")
	cmd := exec.Command(os.Args[0], "-test.run=^TestBroadcast2712SIGKILLChild$")
	// The child may be running 100+ schema upgrades under concurrent test load.
	// Capture any startup failure rather than reporting only a missing marker.
	startupLog, logErr := os.CreateTemp(t.TempDir(), "subprocess-*.log")
	if logErr != nil {
		t.Fatal(logErr)
	}
	defer startupLog.Close()
	cmd.Stdout, cmd.Stderr = startupLog, startupLog
	cmd.Env = append(os.Environ(), "SCAVIUM_2712_CHILD=1", "SCAVIUM_2712_DB="+path, "SCAVIUM_2712_READY="+ready)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(45 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			output, _ := os.ReadFile(startupLog.Name())
			t.Fatalf("child not ready: child output: %s", output)
		}
		time.Sleep(20 * time.Millisecond)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	var storedHash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, "kill-2712").Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	hash := common.HexToHash(storedHash)
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	good := chainReader2703{receipt: receipt, header: header, head: 12}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, good, 3); err == nil {
		t.Fatal("live broadcaster allowed recovery")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("expected killed process")
	}
	// Iter2714: neither a missing receipt nor insufficient confirmations is
	// evidence that permits releasing a stranded marker.
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{head: 12}, 3); err == nil {
		t.Fatal("missing receipt released marker")
	}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 11}, 3); err == nil {
		t.Fatal("weak receipt released marker")
	}
	// Iter2717: after SIGKILL, a malformed marker must not be silently
	// normalized by SQLite or deleted based on earlier chain evidence.
	if _, err := s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET claim_id=CAST(claim_id AS BLOB) WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, good, 3); err == nil {
		t.Fatal("BLOB marker identity authorized recovery")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET claim_id=? WHERE id=1`, "kill-2712"); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, good, 3); err != nil {
		t.Fatal(err)
	}
	// Iter2715: ownership transfer is single-use and journal remains pending.
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, good, 3); err == nil {
		t.Fatal("duplicate release succeeded")
	}
	var barriers, pending, acks int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM requests WHERE id='kill-2712' AND status='sent'`).Scan(&acks); err != nil {
		t.Fatal(err)
	}
	if barriers != 0 || pending != 1 || acks != 0 {
		t.Fatalf("barriers=%d pending=%d acked=%d", barriers, pending, acks)
	}
	if _, err := s.AcquireReconciliationFence(ctx, "kill-2712", time.Minute); err != nil {
		t.Fatalf("handoff to fenced reconciliation: %v", err)
	}
}
