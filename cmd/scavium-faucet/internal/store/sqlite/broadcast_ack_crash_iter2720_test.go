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
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// Iter2720-2722: actual OS process death at the two sides of the atomic
// reconciliation commit. No RPC SendTransaction is invoked in this recovery
// path: the only permissible outcome is zero or one durable confirmation.
func TestBroadcast2720CommitCrashChild(t *testing.T) {
	stage := os.Getenv("SCAVIUM_2720_STAGE")
	if stage != "precommit" && stage != "postcommit" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2720_DB"))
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
	header := &types.Header{Number: big.NewInt(10)}
	proof := chain.SignedAttemptInspection{Hash: hash, BlockHash: header.Hash(), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), Confirmations: 3, BlockNumber: 10, GasUsed: 21000}
	hooked := context.WithValue(ctx, reconciliationCommitCheckpointKey2609{}, func(at string) {
		if at != stage {
			return
		}
		if err := os.WriteFile(os.Getenv("SCAVIUM_2720_READY"), []byte(at), 0600); err != nil {
			panic(err)
		}
		for {
			time.Sleep(time.Hour)
		}
	})
	// The parent SIGKILLs this child while suspended at the requested boundary.
	if err := s.ResolveConfirmedSignedAttemptFenced(hooked, "kill-2712", obs, *fence, proof); err != nil {
		t.Fatal(err)
	}
	t.Fatal("commit checkpoint was not reached")
}

func TestBroadcast2720SIGKILLBeforeAndAfterConfirmationCommit(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux SIGKILL/flock required")
	}
	for _, stage := range []string{"precommit", "postcommit"} {
		t.Run(stage, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "crash.db")
			setupReady := filepath.Join(dir, "setup-ready")
			setup := exec.Command(os.Args[0], "-test.run=^TestBroadcast2712SIGKILLChild$")
			setup.Env = append(os.Environ(), "SCAVIUM_2712_CHILD=1", "SCAVIUM_2712_DB="+path, "SCAVIUM_2712_READY="+setupReady)
			if err := setup.Start(); err != nil {
				t.Fatal(err)
			}
			waitFile2720(t, setupReady)
			if err := setup.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			_ = setup.Wait()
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
			header := &types.Header{Number: big.NewInt(10)}
			reader := chainReader2703{receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}, header: header, head: 12}
			if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err != nil {
				t.Fatal(err)
			}
			ready := filepath.Join(dir, "commit-ready")
			child := exec.Command(os.Args[0], "-test.run=^TestBroadcast2720CommitCrashChild$")
			child.Env = append(os.Environ(), "SCAVIUM_2720_STAGE="+stage, "SCAVIUM_2720_DB="+path, "SCAVIUM_2720_READY="+ready)
			if err := child.Start(); err != nil {
				t.Fatal(err)
			}
			waitFile2720(t, ready)
			if err := child.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			_ = child.Wait()
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			var status string
			var proofs, pending int
			if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='kill-2712'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id='kill-2712'`).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='kill-2712' AND resolved_at IS NULL`).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if stage == "precommit" && (status != "sending" || proofs != 0 || pending != 1) {
				t.Fatalf("precommit partial persistence: status=%s proofs=%d pending=%d", status, proofs, pending)
			}
			if stage == "postcommit" && (status != "confirmed" || proofs != 1 || pending != 0) {
				t.Fatalf("postcommit partial persistence: status=%s proofs=%d pending=%d", status, proofs, pending)
			}
			// Iter2722: a precommit crash must permit a fresh fenced resolution,
			// whereas a postcommit crash must remain terminal and non-replayable.
			if stage == "precommit" {
				// The crashed reconciler's lease must NOT be stolen while live.
				if _, err := reopened.AcquireReconciliationFence(ctx, "kill-2712", time.Minute); err == nil {
					t.Fatal("stole live reconciliation fence after precommit SIGKILL")
				}
				// Deterministically simulate lease expiry without sleeping for a minute.
				// This does not affect the non-expiring broadcast marker protocol.
				if _, err := reopened.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Minute).Format(time.RFC3339Nano)); err != nil {
					t.Fatal(err)
				}
				fence, err := reopened.AcquireReconciliationFence(ctx, "kill-2712", time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				_, err = reopened.db.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,1,1,0,?)`, "kill-2712", stored, fence.Generation, fence.Owner, time.Now().UTC().Format(time.RFC3339Nano))
				if err != nil {
					t.Fatal(err)
				}
				var obs int64
				if err := reopened.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations WHERE claim_id='kill-2712'`).Scan(&obs); err != nil {
					t.Fatal(err)
				}
				proof := chain.SignedAttemptInspection{Hash: hash, BlockHash: header.Hash(), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), Confirmations: 3, BlockNumber: 10, GasUsed: 21000}
				if err := reopened.ResolveConfirmedSignedAttemptFenced(ctx, "kill-2712", obs, *fence, proof); err != nil {
					t.Fatal(err)
				}
				if err := reopened.ResolveConfirmedSignedAttemptFenced(ctx, "kill-2712", obs, *fence, proof); err == nil {
					t.Fatal("duplicate commit accepted")
				}
			}
			var finalStatus string
			var finalProofs, finalPending int
			if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='kill-2712'`).Scan(&finalStatus); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id='kill-2712'`).Scan(&finalProofs); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='kill-2712' AND resolved_at IS NULL`).Scan(&finalPending); err != nil {
				t.Fatal(err)
			}
			if finalStatus != "confirmed" || finalProofs != 1 || finalPending != 0 {
				t.Fatalf("terminal restart: status=%s proofs=%d pending=%d", finalStatus, finalProofs, finalPending)
			}
		})
	}
}

func waitFile2720(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(12 * time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for child checkpoint %s", path)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
