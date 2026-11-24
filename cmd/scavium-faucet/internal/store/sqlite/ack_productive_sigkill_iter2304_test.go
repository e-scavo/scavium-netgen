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
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2304-2307: kill the actual production Ack invocation after each
// successful SQL write but before its transaction commits. The private context
// hook has no effect unless a test supplies it and does not change SQL order.
func TestAck2304CheckpointChild(t *testing.T) {
	if os.Getenv("SCAVIUM_ACK2304_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_ACK2304_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	wanted := os.Getenv("SCAVIUM_ACK2304_STEP")
	ctx := context.WithValue(context.Background(), ackWriteCheckpointKey2304{}, func(step string) {
		if step != wanted {
			return
		}
		if err := os.WriteFile(os.Getenv("SCAVIUM_ACK2304_READY"), []byte(step), 0600); err != nil {
			panic(err)
		}
		for {
			time.Sleep(time.Second)
		}
	})
	if err := s.Ack(ctx, os.Getenv("SCAVIUM_ACK2304_CLAIM"), domain.Transaction{Hash: common.HexToHash(os.Getenv("SCAVIUM_ACK2304_HASH"))}); err != nil {
		t.Fatal(err)
	}
	t.Fatal("Ack unexpectedly returned without hitting checkpoint")
}

func TestAck2304To2306SIGKILLInsideProductionAck(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires SIGKILL")
	}
	for _, step := range []string{"request", "transaction", "journal", "precommit"} {
		t.Run(step, func(t *testing.T) {
			path, claim := setupKilledWriter1085(t)
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
				t.Fatal(err)
			}
			token, err := s.AcquireReconciliationFence(ctx, "ack2304-successor-"+step, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseReconciliationFence(ctx, *token); err != nil {
				t.Fatal(err)
			}
			var hash string
			if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			ready := filepath.Join(t.TempDir(), "checkpoint")
			logPath := filepath.Join(t.TempDir(), "child.log")
			logFile, err := os.Create(logPath)
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestAck2304CheckpointChild$")
			cmd.Env = append(os.Environ(), "SCAVIUM_ACK2304_CHILD=1", "SCAVIUM_ACK2304_DB="+path, "SCAVIUM_ACK2304_CLAIM="+claim, "SCAVIUM_ACK2304_HASH="+hash, "SCAVIUM_ACK2304_STEP="+step, "SCAVIUM_ACK2304_READY="+ready)
			cmd.Stdout, cmd.Stderr = logFile, logFile
			if err = cmd.Start(); err != nil {
				t.Fatal(err)
			}
			reached := false
			for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); {
				if b, e := os.ReadFile(ready); e == nil && string(b) == step {
					reached = true
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			if !reached {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				_ = logFile.Close()
				b, _ := os.ReadFile(logPath)
				t.Fatalf("production Ack did not reach %s: %s", step, b)
			}
			if err = cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			if err = cmd.Wait(); err == nil {
				t.Fatal("child did not die from SIGKILL")
			}
			_ = logFile.Close()
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			var status string
			if err = reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("uncommitted Ack request leaked: %q", status)
			}
			var txCount, resolved int
			if err = reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&txCount); err != nil {
				t.Fatal(err)
			}
			if err = reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, claim).Scan(&resolved); err != nil {
				t.Fatal(err)
			}
			if txCount != 0 || resolved != 0 {
				t.Fatalf("partial Ack survived crash: transactions=%d resolved=%d", txCount, resolved)
			}
			if err = reopened.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err != nil {
				t.Fatalf("recovery Ack: %v", err)
			}
			assertAck2301Durable(t, reopened, claim)
			if err = reopened.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
				t.Fatal("duplicate Ack succeeded")
			}
			assertAck2301Durable(t, reopened, claim)
		})
	}
}
