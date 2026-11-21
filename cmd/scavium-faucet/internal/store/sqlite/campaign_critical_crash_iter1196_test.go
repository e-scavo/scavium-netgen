package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A separate OS process dies while holding an uncommitted SQLite write on the
// actual signed claim created by the authorized ERC20 campaign lifecycle.
func TestCampaign1196UncommittedWriterChild(t *testing.T) {
	if os.Getenv("SCAVIUM_1196_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1196_DB"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "crash-writer-1196", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := os.Getenv("SCAVIUM_1196_CLAIM")
	result, err := tx.ExecContext(ctx, `UPDATE requests SET status='confirmed' WHERE id=? AND status='sending'`, id)
	if err != nil {
		t.Fatal(err)
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		t.Fatalf("write rows=%d err=%v", n, err)
	}
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("uncommitted state=%q err=%v", status, err)
	}
	if marker := os.Getenv("SCAVIUM_1202_KILL_MARKER"); marker != "" {
		if err := os.WriteFile(marker, []byte(strconv.FormatInt(token.Generation, 10)), 0600); err != nil {
			t.Fatal(err)
		}
		for {
			time.Sleep(time.Second)
		} // parent sends SIGKILL while write transaction is open
	}
	fmt.Printf("CAMPAIGN1196_UNCOMMITTED:%d\n", token.Generation)
	_ = os.Stdout.Sync()
	os.Exit(0) // deliberate crash with open transaction; no commit/rollback
}

func crashCampaign1196UncommittedWriter(t *testing.T, s *Store, path, id string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign1196UncommittedWriterChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1196_CHILD=yes", "SCAVIUM_1196_DB="+path, "SCAVIUM_1196_CLAIM="+id)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "CAMPAIGN1196_UNCOMMITTED:") {
		t.Fatalf("critical writer child err=%v output=%s", err, out)
	}
	ctx := context.Background()
	marker := "CAMPAIGN1196_UNCOMMITTED:"
	pos := strings.Index(string(out), marker)
	if pos < 0 {
		t.Fatalf("missing fence generation: %s", out)
	}
	rest := strings.TrimSpace(strings.SplitN(string(out[pos+len(marker):]), "\n", 2)[0])
	oldGeneration, err := strconv.ParseInt(rest, 10, 64)
	if err != nil {
		t.Fatalf("invalid crashed fence generation %q: %v", rest, err)
	}
	claim, err := s.GetClaim(ctx, id)
	if err != nil || string(claim.Status) != "sending" {
		t.Fatalf("uncommitted write leaked: %+v err=%v", claim, err)
	}
	if count, err := s.UnresolvedSignedTransactionCount(ctx); err != nil || count != 1 {
		t.Fatalf("journal after crash count=%d err=%v", count, err)
	}
	if token, err := s.AcquireReconciliationFence(ctx, "early-1196", time.Minute); err == nil {
		_ = s.ReleaseReconciliationFence(ctx, *token)
		t.Fatal("crashed lease prematurely released")
	}
	// Test-only expiration; avoids a minute-long wait while retaining the actual
	// durable lease acquisition and generation transition semantics.
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "successor-1196", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	// Iter1199: a process that retained the previous generation must not
	// renew or release the successor's live lease, even with the same owner.
	stale := ReconciliationFence{Generation: oldGeneration, Owner: "crash-writer-1196"}
	if renewed, err := s.RenewReconciliationFence(ctx, stale, time.Minute); err == nil {
		t.Fatalf("stale generation renewed successor lease: %+v", renewed)
	}
	if err := s.ReleaseReconciliationFence(ctx, stale); err == nil {
		t.Fatal("stale generation released successor lease")
	}
	if _, err := s.AcquireReconciliationFence(ctx, "third-writer-1199", time.Minute); err == nil {
		t.Fatal("stale release exposed successor lease")
	}
	if token.Generation <= oldGeneration {
		t.Fatalf("successor did not advance fence generation: old=%d new=%d", oldGeneration, token.Generation)
	}
	// Iter1200: the successor still owns the lease after both stale operations.
	renewed, err := s.RenewReconciliationFence(ctx, *token, time.Minute)
	if err != nil || renewed == nil || renewed.Generation != token.Generation {
		t.Fatalf("successor renewal after stale attempts: token=%+v err=%v", renewed, err)
	}
	token = renewed
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
}

func TestCampaign1196AuthorizedClaimCrashDuringSQLiteWriteThenRecover(t *testing.T) {
	t.Setenv("SCAVIUM_1196_CRASH_WRITE", "yes")
	TestCampaign1186AuthorizedClaimRecoveredBySeparateProcess(t)
}
func TestCampaign1197PendingThenCrashDuringSQLiteWriteThenRecover(t *testing.T) {
	t.Setenv("SCAVIUM_1196_CRASH_WRITE", "yes")
	TestCampaign1187PendingProcessThenConfirmedProcess(t)
}

// Iter1202: unlike the os.Exit case, the parent sends an actual SIGKILL while
// the child owns an uncommitted write transaction and a durable fence.
func killCampaign1202UncommittedWriter(t *testing.T, s *Store, path, id string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("SIGKILL requires Unix")
	}
	marker := filepath.Join(t.TempDir(), "writer-ready")
	// Capture child failures instead of reporting every startup failure as a timeout.
	childLog := filepath.Join(t.TempDir(), "writer-child.log")
	logFile, err := os.Create(childLog)
	if err != nil {
		t.Fatal(err)
	}
	defer logFile.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign1196UncommittedWriterChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1196_CHILD=yes", "SCAVIUM_1196_DB="+path, "SCAVIUM_1196_CLAIM="+id, "SCAVIUM_1202_KILL_MARKER="+marker)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(12 * time.Second)
	var raw []byte
	for time.Now().Before(deadline) {
		var readErr error
		raw, readErr = os.ReadFile(marker)
		if readErr == nil && len(raw) > 0 {
			break
		}
		// A child that has already exited cannot reach the checkpoint.
		// Report its diagnostic output immediately rather than misclassifying
		// the failure as a twelve-second scheduling timeout.
		if signalErr := cmd.Process.Signal(syscall.Signal(0)); signalErr != nil {
			_ = logFile.Sync()
			output, _ := os.ReadFile(childLog)
			t.Fatalf("writer exited before uncommitted checkpoint: signal=%v marker=%v output=%q", signalErr, readErr, string(output))
		}
		time.Sleep(20 * time.Millisecond)
	}
	if len(raw) == 0 {
		// Preserve the original failure and surface the child test diagnostics.
		// A child may have failed before creating the marker (schema, fence, SQL).
		_ = logFile.Sync()
		output, _ := os.ReadFile(childLog)
		t.Fatalf("writer never reached uncommitted checkpoint (child pid=%d, output=%q)", cmd.Process.Pid, string(output))
	}
	generation, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("child unexpectedly exited without SIGKILL")
	}
	ctx := context.Background()
	claim, err := s.GetClaim(ctx, id)
	if err != nil || string(claim.Status) != "sending" {
		t.Fatalf("SIGKILL leaked uncommitted status: %+v %v", claim, err)
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("journal after SIGKILL: %d %v", count, err)
	}
	if token, err := s.AcquireReconciliationFence(ctx, "premature-1202", time.Minute); err == nil {
		_ = s.ReleaseReconciliationFence(ctx, *token)
		t.Fatal("SIGKILL unexpectedly released lease")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "successor-1202", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if token.Generation <= generation {
		t.Fatalf("generation not advanced %d -> %d", generation, token.Generation)
	}
	stale := ReconciliationFence{Generation: generation, Owner: "crash-writer-1196"}
	if err := s.ReleaseReconciliationFence(ctx, stale); err == nil {
		t.Fatal("stale SIGKILL owner released successor")
	}
	// Iter1205: stale recovery must not write the actual ERC20 claim journal,
	// even when canonical simulated receipt evidence would otherwise suffice.
	if os.Getenv("SCAVIUM_1205_STALE_RESOLUTION") == "yes" {
		var hash string
		if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
			t.Fatal(err)
		}
		header := &types.Header{Number: big.NewInt(100)}
		rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
		if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 2, stale); err == nil {
			t.Fatal("stale SIGKILL owner resolved actual ERC20 journal")
		}
		claim, err := s.GetClaim(ctx, id)
		if err != nil || string(claim.Status) != "sending" {
			t.Fatalf("stale recovery changed claim: %+v %v", claim, err)
		}
		if count, err := s.UnresolvedSignedTransactionCount(ctx); err != nil || count != 1 {
			t.Fatalf("stale recovery changed journal: %d %v", count, err)
		}
		if rpc.sends != 0 {
			t.Fatal("stale recovery rebroadcast")
		}
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	// Iter1207: an old generation cannot regain authority merely because
	// its successor voluntarily released the lease.
	if os.Getenv("SCAVIUM_1207_STALE_AFTER_RELEASE") == "yes" {
		var hash string
		if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
			t.Fatal(err)
		}
		header := &types.Header{Number: big.NewInt(100)}
		rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
		if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 2, stale); err == nil {
			t.Fatal("released successor revived stale authority")
		}
		claim, err := s.GetClaim(ctx, id)
		if err != nil || string(claim.Status) != "sending" {
			t.Fatalf("released successor stale write: %+v %v", claim, err)
		}
		if count, err := s.UnresolvedSignedTransactionCount(ctx); err != nil || count != 1 {
			t.Fatalf("released successor stale journal: %d %v", count, err)
		}
		if rpc.sends != 0 {
			t.Fatal("stale recovery rebroadcast after release")
		}
	}
}

func TestCampaign1207StaleKilledWriterCannotResolveAfterSuccessorRelease(t *testing.T) {
	t.Setenv("SCAVIUM_1202_KILL_WRITE", "yes")
	t.Setenv("SCAVIUM_1205_STALE_RESOLUTION", "yes")
	t.Setenv("SCAVIUM_1207_STALE_AFTER_RELEASE", "yes")
	TestCampaign1186AuthorizedClaimRecoveredBySeparateProcess(t)
}
func TestCampaign1208PendingThenStaleWriterCannotResolveAfterRelease(t *testing.T) {
	t.Setenv("SCAVIUM_1202_KILL_WRITE", "yes")
	t.Setenv("SCAVIUM_1205_STALE_RESOLUTION", "yes")
	t.Setenv("SCAVIUM_1207_STALE_AFTER_RELEASE", "yes")
	TestCampaign1187PendingProcessThenConfirmedProcess(t)
}

func TestCampaign1205StaleKilledWriterCannotResolveAuthorizedClaim(t *testing.T) {
	t.Setenv("SCAVIUM_1202_KILL_WRITE", "yes")
	t.Setenv("SCAVIUM_1205_STALE_RESOLUTION", "yes")
	TestCampaign1186AuthorizedClaimRecoveredBySeparateProcess(t)
}
func TestCampaign1206PendingThenStaleKilledWriterCannotResolve(t *testing.T) {
	t.Setenv("SCAVIUM_1202_KILL_WRITE", "yes")
	t.Setenv("SCAVIUM_1205_STALE_RESOLUTION", "yes")
	TestCampaign1187PendingProcessThenConfirmedProcess(t)
}

func TestCampaign1202AuthorizedClaimSIGKILLDuringSQLiteWriteThenRecover(t *testing.T) {
	t.Setenv("SCAVIUM_1202_KILL_WRITE", "yes")
	TestCampaign1186AuthorizedClaimRecoveredBySeparateProcess(t)
}
func TestCampaign1203PendingThenSIGKILLDuringSQLiteWriteThenRecover(t *testing.T) {
	t.Setenv("SCAVIUM_1202_KILL_WRITE", "yes")
	TestCampaign1187PendingProcessThenConfirmedProcess(t)
}
