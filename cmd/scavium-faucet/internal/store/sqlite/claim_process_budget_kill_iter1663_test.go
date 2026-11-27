package sqlite

import (
	"context"
	"math/big"
	"os"
	"runtime"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
	"time"
)

// A killed worker must not free a daily-budget reservation already committed.
// This is distinct from idempotent replay: a successor uses a DIFFERENT key.
func TestIter1663SIGKILLAfterBudgetCommit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix process kill semantics")
	}
	s := openTempStore(t)
	path := iter1659Path(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := iter1659Child(t, path, "iter1663-committed", "iter1663-key", true)
	cmd.Env = append(cmd.Env, "SCAVIUM_ITER1659_HOLD=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(10 * time.Second)
	ready := false
	for time.Now().Before(deadline) {
		for _, entry := range cmd.Env {
			if strings.HasPrefix(entry, "SCAVIUM_ITER1659_OUT=") {
				if _, err := os.Stat(strings.TrimPrefix(entry, "SCAVIUM_ITER1659_OUT=")); err == nil {
					ready = true
				}
			}
		}
		if ready {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ready {
		t.Fatal("budget worker did not commit")
	}
	if result := iter1659Result(t, cmd); result != "admitted:iter1663-committed" {
		t.Fatalf("unexpected committed result %q", result)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("child exited without kill")
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	claim := testClaim("iter1663-new-key")
	claim.AmountWei = big.NewInt(7)
	start := time.Now().UTC().Truncate(24 * time.Hour)
	claim.CreatedAt = start.Add(time.Minute)
	claim.UpdatedAt = claim.CreatedAt
	_, _, exceeded, err := reopened.CreateClaimWithIdempotencyAndDailyBudget(context.Background(), claim, "iter1663-new-key", start, start.Add(24*time.Hour), big.NewInt(7), []domain.ClaimStatus{claim.Status})
	if err != nil || !exceeded {
		t.Fatalf("budget after killed worker: exceeded=%v err=%v", exceeded, err)
	}
}
