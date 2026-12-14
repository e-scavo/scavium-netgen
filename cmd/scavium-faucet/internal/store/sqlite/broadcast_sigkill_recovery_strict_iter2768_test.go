package sqlite

import (
	"bytes"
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
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// Iter2718: exercise the real process-death boundary through the terminal
// fenced confirmation commit, not merely through recovery-marker deletion.
// The RPC is never rebroadcast by this path; a second resolution must fail.
func TestBroadcast2768SIGKILLStrictChainRecoveryToDurableConfirmation(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires SIGKILL and flock")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "ack.db")
	// Seed only the migrated schema. The child still creates, signs and
	// persists the broadcast barrier before the parent may send SIGKILL.
	if _, err := cloneDurableTestSchema6568_1(dir, filepath.Base(path)); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(dir, "ready")
	cmd := exec.Command(os.Args[0], "-test.run=^TestBroadcast2712SIGKILLChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_2712_CHILD=1", "SCAVIUM_2712_DB="+path, "SCAVIUM_2712_READY="+ready)
	var childOutput bytes.Buffer
	cmd.Stdout, cmd.Stderr = &childOutput, &childOutput
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	childReaped := false
	defer func() {
		if !childReaped {
			_ = cmd.Process.Kill()
			<-finished
		}
	}()
	// The child, not the parent, persists the signed broadcast marker.
	exited, readyErr := waitFor2915SignedWindow(ready, finished, 30*time.Second)
	if readyErr != nil {
		if !exited {
			_ = cmd.Process.Kill()
			<-finished
		}
		childReaped = true
		t.Fatalf("signed broadcast readiness: %v\\nchild output:\\n%s", readyErr, childOutput.String())
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	var stored string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id='kill-2712'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	hash := common.HexToHash(stored)
	var signedChainID int64
	if err := s.db.QueryRowContext(ctx, `SELECT chain_id FROM signed_transaction_attempts WHERE claim_id='kill-2712'`).Scan(&signedChainID); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	reader := &switchingBroadcastChain2742{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, chainID: signedChainID}
	if err := s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("recovered while child live")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	waitErr := <-finished
	childReaped = true
	if waitErr == nil {
		t.Fatal("expected SIGKILL")
	}
	reader.chainID = signedChainID + 1
	if err := s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("wrong chain accepted after SIGKILL")
	}
	reader.chainID = signedChainID
	// Iter2769: a matching network is not enough. The recovered process must
	// also observe a canonical successful receipt with sufficient finality.
	reader.receipt = nil
	if err := s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("missing receipt released orphan barrier")
	}
	reader.receipt = receipt
	reader.head = 11
	if err := s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("insufficient confirmations released orphan barrier")
	}
	reader.head = 12
	if err := s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "kill-2712", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,1,1,0,?)`, "kill-2712", stored, fence.Generation, fence.Owner, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	var obs int64
	if err := s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations WHERE claim_id='kill-2712'`).Scan(&obs); err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: hash, BlockHash: header.Hash(), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), Confirmations: 3, BlockNumber: 10, GasUsed: 21000}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, "kill-2712", obs, *fence, proof); err != nil {
		t.Fatal(err)
	}
	var status string
	var pending, confirmations, markers int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='kill-2712'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='kill-2712' AND resolved_at IS NULL`).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id='kill-2712'`).Scan(&confirmations); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || pending != 0 || confirmations != 1 || markers != 0 {
		t.Fatalf("status=%s pending=%d confirmations=%d markers=%d", status, pending, confirmations, markers)
	}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, "kill-2712", obs, *fence, proof); err == nil {
		t.Fatal("duplicate confirmation")
	}
	// Iter2719: a fresh SQLite connection must observe the committed terminal
	// transition, not a half-ACK or an accidentally reusable broadcast marker.
	restarted, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	var persistedStatus string
	var persistedProofs, persistedPending int
	if err := restarted.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='kill-2712'`).Scan(&persistedStatus); err != nil {
		t.Fatal(err)
	}
	if err := restarted.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id='kill-2712'`).Scan(&persistedProofs); err != nil {
		t.Fatal(err)
	}
	if err := restarted.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='kill-2712' AND resolved_at IS NULL`).Scan(&persistedPending); err != nil {
		t.Fatal(err)
	}
	if persistedStatus != "confirmed" || persistedProofs != 1 || persistedPending != 0 {
		t.Fatalf("restart: status=%s proofs=%d pending=%d", persistedStatus, persistedProofs, persistedPending)
	}
	if err := restarted.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("recovery repeated after terminal commit")
	}
}
