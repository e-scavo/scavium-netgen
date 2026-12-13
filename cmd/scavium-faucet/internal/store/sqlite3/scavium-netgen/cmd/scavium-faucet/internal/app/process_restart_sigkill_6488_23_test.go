package app

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"syscall"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"

	"github.com/ethereum/go-ethereum/common"
)

const px54Paid6488_23 = "process-restart-paid-6488-23"
const px54Ambiguous6488_23 = "process-restart-ambiguous-6488-23"

// This subprocess runs the real app startup recovery, worker recovery preflight
// and production worker loop against a migrated temporary SQLite database.
// A sender that panics on ANY broadcast turns replay into a hard failure.
// The parent deliberately kills it with SIGKILL after a successful poll.
func TestPX54Process6488_23Child(t *testing.T) {
	if os.Getenv("SCAVIUM_PX54_6488_23_CHILD") != "1" {
		return
	}
	ctx := context.Background()
	s, err := sqlite.Open(os.Getenv("SCAVIUM_PX54_6488_23_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.ChainID, cfg.MinConfirmations, cfg.WorkerEnabled = 31337, 3, true
	rpc := emptyCanonicalRPC474{}
	if os.Getenv("SCAVIUM_PX54_6488_23_EXPECT_BLOCK") == "1" {
		if err := liveStartupRecovery475(ctx, cfg, s, rpc); err == nil || !strings.Contains(err.Error(), "sending reservation") {
			t.Fatalf("independent successor must reject distinct unknown sending reservation; err=%v", err)
		}
		fmt.Println("PX54_6488_23_BLOCKED")
		return
	}
	if err := liveStartupRecovery475(ctx, cfg, s, rpc); err != nil {
		t.Fatal(err)
	}
	canonical, err := liveRecoveryCallback472(cfg, s, rpc)
	if err != nil {
		t.Fatal(err)
	}
	poll := liveWorkerRecoveryPreflight2782(cfg, s, rpc, canonical)
	if err := poll(ctx); err != nil {
		t.Fatal(err)
	}
	ready := os.Getenv("SCAVIUM_PX54_6488_23_READY")
	done := false
	w := worker.New(s, panicSender6488_22{}, worker.Config{
		BatchSize: 10, MaxRetries: 3, PollInterval: 5 * time.Millisecond,
	}, nil).WithConfirmedRecovery422(func(c context.Context) error {
		if err := poll(c); err != nil {
			return err
		}
		if !done {
			pending, err := s.DequeueBatch(c, 10)
			if err != nil {
				return err
			}
			if len(pending) != 0 {
				return fmt.Errorf("replay batch after subprocess startup: %+v", pending)
			}
			if err := os.WriteFile(ready, []byte("preflight-and-empty-queue"), 0600); err != nil {
				return err
			}
			done = true
		}
		return nil
	})
	if err := w.Run(ctx); err != nil {
		t.Fatal(err)
	}
	t.Fatal("worker loop ended unexpectedly")
}

func TestPX54Process6488_23ActualSIGKILLSuccessorsNoReplay(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux process SIGKILL")
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "process-restart.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	sender := common.HexToAddress("0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4")
	now := time.Now().UTC().Add(-time.Hour)
	recipients := []common.Address{
		common.HexToAddress("0xDd8889b868eDb8f11559f408AeCF923fbf78429A"),
		common.HexToAddress("0x17B7f716Ad269fA2aeCBBe0ED3fB858f892A0639"),
	}
	quarantineIDs := []string{"process-restart-q1-6488-23", "process-restart-q2-6488-23"}
	for i, addr := range recipients {
		id := quarantineIDs[i]
		if _, err := s.CreateClaim(ctx, domain.Claim{
			ID: id, Address: addr, TokenID: "native", AmountWei: big.NewInt(1),
			Status: domain.ClaimStatusSending, CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			t.Fatal(err)
		}
		if err := s.QuarantineUnknownSending6488_16(ctx, sqlite.OperatorSendingQuarantine6488_16{
			ClaimID: id, Recipient: addr.Hex(), SenderAddress: sender.Hex(), ChainID: 31337,
			OriginalUpdatedAt: now.Format(time.RFC3339Nano), OperatorID: "sigkill-acceptance",
			EvidenceSHA256: strings.Repeat("a", 64), BackupSHA256: strings.Repeat("b", 64),
		}); err != nil {
			t.Fatal(err)
		}
	}
	paidTo := common.HexToAddress("0xC59cb44013B6671fe4d11A4257053d944Caa5aBB")
	if _, err := s.CreateClaim(ctx, domain.Claim{
		ID: px54Paid6488_23, Address: paidTo, TokenID: "native", AmountWei: big.NewInt(42),
		Status: domain.ClaimStatusQueued, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	dequeued, err := s.DequeueBatch(ctx, 10)
	if err != nil || len(dequeued) != 1 || dequeued[0].ID != px54Paid6488_23 {
		t.Fatalf("dequeue included quarantines: %+v, %v", dequeued, err)
	}
	txHash := common.HexToHash("0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497")
	txNow := time.Now().UTC()
	if err := s.Ack(ctx, px54Paid6488_23, domain.Transaction{
		Hash: txHash, From: sender, To: paidTo, ValueWei: big.NewInt(42),
		Status: domain.ClaimStatusSent, CreatedAt: txNow, UpdatedAt: txNow,
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmObservedTransaction642(ctx, px54Paid6488_23, txHash, 8980223, 21000); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	baseEnv := append(os.Environ(), "SCAVIUM_PX54_6488_23_CHILD=1", "SCAVIUM_PX54_6488_23_DB="+path)
	for n := 0; n < 3; n++ {
		ready := filepath.Join(t.TempDir(), fmt.Sprintf("ready-%d", n))
		logPath := filepath.Join(t.TempDir(), "child.log")
		log, err := os.Create(logPath)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(executable, "-test.run=^TestPX54Process6488_23Child$", "-test.timeout=20s")
		cmd.Env = append(baseEnv, "SCAVIUM_PX54_6488_23_READY="+ready)
		cmd.Stdout, cmd.Stderr = log, log
		if err := cmd.Start(); err != nil {
			_ = log.Close()
			t.Fatal(err)
		}
		reached := false
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
			if b, err := os.ReadFile(ready); err == nil && string(b) == "preflight-and-empty-queue" {
				reached = true
				break
			}
			// Detect child process failure immediately instead of waiting for timeout.
			if err := cmd.Process.Signal(syscall.Signal(0)); err != nil {
				break
			}
			time.Sleep(25 * time.Millisecond)
		}
		if !reached {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			_ = log.Close()
			output, _ := os.ReadFile(logPath)
			t.Fatalf("SIGKILL cycle %d did not complete startup/poll: %s", n, output)
		}
		// Force OS-level crash without clean Close() or graceful cancellation.
		time.Sleep(75 * time.Millisecond)
		if err := cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); err == nil {
			t.Fatal("expected SIGKILL exit")
		}
		_ = log.Close()
		reopened, err := sqlite.Open(path)
		if err != nil {
			t.Fatalf("crash %d cannot reopen sqlite: %v", n, err)
		}
		c, err := reopened.GetClaim(ctx, px54Paid6488_23)
		if err != nil || c.Status != domain.ClaimStatusConfirmed {
			t.Fatalf("crash %d mutated confirmed payout: %+v %v", n, c, err)
		}
		// A SIGKILL may leave a *durable* reconciliation fence live. This is
		// expected fail-closed behavior until the original lease expires;
		// querying the queue with DequeueBatch would be rejected by that fence.
		// Instead inspect durable states read-only and emulate passage of lease
		// time ONLY in this temporary test DB before starting the successor.
		readDB, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
		if err != nil {
			t.Fatal(err)
		}
		var candidates int
		err = readDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status IN ('queued','sending')`).Scan(&candidates)
		_ = readDB.Close()
		if err != nil || candidates != 0 {
			t.Fatalf("crash %d durable replay candidates=%d err=%v", n, candidates, err)
		}
		if q, err := reopened.OperatorQuarantineCount6488_16(ctx); err != nil || q != 2 {
			t.Fatalf("crash %d quarantine count=%d err=%v", n, q, err)
		}
		for i, addr := range recipients {
			c, err := reopened.GetClaim(ctx, quarantineIDs[i])
			if err != nil || c.Status != domain.ClaimStatusPaused {
				t.Fatalf("crash %d quarantine drift: %+v %v", n, c, err)
			}
			blocked, err := reopened.RecipientQuarantined6488_16(ctx, addr)
			if err != nil || !blocked {
				t.Fatalf("crash %d quarantine block lost: %v %v", n, blocked, err)
			}
		}
		db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
		if err != nil {
			t.Fatal(err)
		}
		var hash, state string
		var block int64
		var txCount int
		err = db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, px54Paid6488_23).Scan(&txCount)
		if err == nil {
			err = db.QueryRowContext(ctx, `SELECT tx_hash,status,block_number FROM transactions WHERE request_id=?`, px54Paid6488_23).Scan(&hash, &state, &block)
		}
		_ = db.Close()
		if err != nil || txCount != 1 || !strings.EqualFold(hash, txHash.Hex()) || state != "confirmed" || block != 8980223 {
			t.Fatalf("crash %d persisted tx changed %s %s %d err=%v", n, hash, state, block, err)
		}
		if err := reopened.Close(); err != nil {
			t.Fatal(err)
		}
		// Test-only expiry simulates passage of time after SIGKILL; no real
		// service state or signer lease is modified by this test.
		testDB, err := sql.Open("sqlite", "file:"+path)
		if err != nil {
			t.Fatal(err)
		}
		var owner, expiry string
		if err := testDB.QueryRowContext(ctx, `SELECT owner,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&owner, &expiry); err != nil {
			_ = testDB.Close()
			t.Fatal(err)
		}
		if owner != "" {
			_, err = testDB.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano))
		} else if expiry != "1970-01-01T00:00:00Z" {
			err = fmt.Errorf("invalid unowned fence expiry: %s", expiry)
		}
		_ = testDB.Close()
		if err != nil {
			t.Fatalf("crash %d expire test-only fence: %v", n, err)
		}
	}
	// Distinct ambiguous reservation is not covered by historical decisions.
	ambiguous, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ambiguous.CreateClaim(ctx, domain.Claim{
		ID:      px54Ambiguous6488_23,
		Address: common.HexToAddress("0x1111111111111111111111111111111111111111"),
		TokenID: "native", AmountWei: big.NewInt(1), Status: domain.ClaimStatusSending,
		CreatedAt: txNow, UpdatedAt: txNow,
	}); err != nil {
		t.Fatal(err)
	}
	if err := ambiguous.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, "-test.run=^TestPX54Process6488_23Child$", "-test.timeout=20s")
	cmd.Env = append(baseEnv, "SCAVIUM_PX54_6488_23_EXPECT_BLOCK=1")
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "PX54_6488_23_BLOCKED") {
		t.Fatalf("successor did not fail closed on new ambiguous reservation: %v %s", err, output)
	}
	check, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	if c, err := check.GetClaim(ctx, px54Ambiguous6488_23); err != nil || c.Status != domain.ClaimStatusSending {
		t.Fatalf("ambiguous claim changed: %+v %v", c, err)
	}
	if c, err := check.GetClaim(ctx, px54Paid6488_23); err != nil || c.Status != domain.ClaimStatusConfirmed {
		t.Fatalf("old confirmed claim changed: %+v %v", c, err)
	}
	if count, err := check.OperatorQuarantineCount6488_16(ctx); err != nil || count != 2 {
		t.Fatalf("blocked successor modified quarantines: count=%d err=%v", count, err)
	}
}
