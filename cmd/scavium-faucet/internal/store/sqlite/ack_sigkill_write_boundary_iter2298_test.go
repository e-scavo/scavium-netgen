package sqlite

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2298-2300: a separate process is SIGKILLed while its SQLite transaction
// contains a real, uncommitted acknowledgement write. Unlike an abort trigger,
// this exercises OS-process death with the WAL writer still holding its lock.
// The writes model the three durable boundaries, not an invocation of Ack.
func TestAck2298WriteBoundaryChild(t *testing.T) {
	if os.Getenv("SCAVIUM_ACK2298_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_ACK2298_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	claim := os.Getenv("SCAVIUM_ACK2298_CLAIM")
	now := time.Now().UTC().Format(time.RFC3339Nano)
	switch os.Getenv("SCAVIUM_ACK2298_STEP") {
	case "request":
		_, err = tx.ExecContext(ctx, `UPDATE requests SET status='sent',updated_at=? WHERE id=? AND status='sending'`, now, claim)
	case "transaction":
		_, err = tx.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,'0x2298','0x01','0x02','1','sent',?,?)`, claim, now, now)
	case "journal":
		_, err = tx.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=? AND resolved_at IS NULL`, now, claim)
	default:
		t.Fatal("unknown checkpoint")
	}
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(os.Getenv("SCAVIUM_ACK2298_READY"), []byte("uncommitted"), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		time.Sleep(time.Second)
	}
}

func TestAck2298To2300SIGKILLInsideUncommittedWriteBoundaries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires SIGKILL")
	}
	for _, step := range []string{"request", "transaction", "journal"} {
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
			token, err := s.AcquireReconciliationFence(ctx, "ack2298-successor-"+step, time.Minute)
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
			ready := filepath.Join(t.TempDir(), "checkpoint")
			logPath := filepath.Join(t.TempDir(), "child.log")
			logFile, err := os.Create(logPath)
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestAck2298WriteBoundaryChild$")
			cmd.Env = append(os.Environ(), "SCAVIUM_ACK2298_CHILD=1", "SCAVIUM_ACK2298_DB="+path, "SCAVIUM_ACK2298_CLAIM="+claim, "SCAVIUM_ACK2298_STEP="+step, "SCAVIUM_ACK2298_READY="+ready)
			cmd.Stdout, cmd.Stderr = logFile, logFile
			if err = cmd.Start(); err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(12 * time.Second)
			reached := false
			for time.Now().Before(deadline) {
				if _, e := os.Stat(ready); e == nil {
					reached = true
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			if !reached {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				_ = logFile.Close()
				output, _ := os.ReadFile(logPath)
				t.Fatalf("child checkpoint missing: %s", output)
			}
			if err = cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			if err = cmd.Wait(); err == nil {
				t.Fatal("child exited without SIGKILL")
			}
			_ = logFile.Close()
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			assertPendingWithoutProof320(t, reopened, claim)
			var unresolved int
			if err = reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil || unresolved != 1 {
				t.Fatalf("uncommitted journal leaked: %d %v", unresolved, err)
			}
			if err = reopened.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err != nil {
				t.Fatalf("Ack after real SIGKILL: %v", err)
			}
			var count int
			var status string
			var resolved sql.NullString
			if err = reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if err = reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err = reopened.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&resolved); err != nil {
				t.Fatal(err)
			}
			if count != 1 || status != "sent" || !resolved.Valid {
				t.Fatalf("incomplete recovery: tx=%d status=%q resolved=%v", count, status, resolved)
			}
		})
	}
}
