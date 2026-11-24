package sqlite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Child owns a durable reconciliation lease and deliberately never releases it.
func TestCampaign1193LeaseOwnerChild(t *testing.T) {
	if os.Getenv("SCAVIUM_1193_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1193_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.AcquireReconciliationFence(context.Background(), "killed-campaign-worker", 8*time.Second); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(os.Getenv("SCAVIUM_1193_READY"), []byte("held"), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		time.Sleep(time.Second)
	}
}

// A signed attempt originating from an authorized ERC20 campaign remains
// durable while the lease-owning OS process dies. The successor must wait for
// expiry before taking over, and then the existing recovery flow may proceed.
func killCampaign1193LeaseOwner(t *testing.T, s *Store, path, claimID string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix SIGKILL semantics")
	}
	ready := filepath.Join(t.TempDir(), "lease-held")
	cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign1193LeaseOwnerChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1193_CHILD=yes", "SCAVIUM_1193_DB="+path, "SCAVIUM_1193_READY="+ready)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(8 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("lease-owning process did not become ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if token, err := s.AcquireReconciliationFence(context.Background(), "premature-successor", time.Second); err == nil {
		_ = s.ReleaseReconciliationFence(context.Background(), *token)
		t.Fatal("successor stole live lease")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("child exited without SIGKILL")
	}
	if count, err := s.UnresolvedSignedTransactionCount(context.Background()); err != nil || count != 1 {
		t.Fatalf("signed journal after SIGKILL count=%d err=%v", count, err)
	}
	if claim, err := s.GetClaim(context.Background(), claimID); err != nil || string(claim.Status) == "confirmed" {
		t.Fatalf("premature claim confirmation %+v %v", claim, err)
	}
	if token, err := s.AcquireReconciliationFence(context.Background(), "early-after-kill", time.Second); err == nil {
		_ = s.ReleaseReconciliationFence(context.Background(), *token)
		t.Fatal("killing owner prematurely released durable lease")
	}
	// Wait for the actual durable expiry rather than assuming that process
	// startup, SIGKILL and journal checks consumed a fixed amount of TTL.
	var rawExpiry string
	if err := s.db.QueryRow(`SELECT expires_at FROM reconciliation_fence WHERE id=1`).Scan(&rawExpiry); err != nil {
		t.Fatal(err)
	}
	expiry, err := time.Parse(time.RFC3339Nano, rawExpiry)
	if err != nil {
		t.Fatal(err)
	}
	if remaining := time.Until(expiry); remaining > 0 {
		time.Sleep(remaining + 20*time.Millisecond)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "campaign-successor", 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

func TestCampaign1193AuthorizedJournalKilledLeaseOwnerThenSuccessor(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix SIGKILL semantics")
	}
	t.Setenv("SCAVIUM_1193_KILL_LEASE", "yes")
	TestCampaign1186AuthorizedClaimRecoveredBySeparateProcess(t)
}

// The same killed-lease recovery must preserve a previously observed pending
// confirmation before a later independent process confirms the transaction.
func TestCampaign1194PendingThenKilledLeaseOwnerThenConfirmed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix SIGKILL semantics")
	}
	t.Setenv("SCAVIUM_1193_KILL_LEASE", "yes")
	TestCampaign1187PendingProcessThenConfirmedProcess(t)
}
