package sqlite

import (
	"context"
	"errors"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The helper is launched as a separate OS process: it cannot share a Go mutex,
// connection pool, or in-memory idempotency cache with its parent.
func TestIter1659ClaimProcessHelper(t *testing.T) {
	if os.Getenv("SCAVIUM_ITER1659_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_ITER1659_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := os.Getenv("SCAVIUM_ITER1659_ID")
	key := os.Getenv("SCAVIUM_ITER1659_KEY")
	claim := testClaim(id)
	claim.AmountWei = big.NewInt(7)
	if os.Getenv("SCAVIUM_ITER1659_BUDGET") == "1" {
		start := time.Now().UTC().Truncate(24 * time.Hour)
		claim.CreatedAt = start.Add(time.Minute)
		claim.UpdatedAt = claim.CreatedAt
		saved, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudget(context.Background(), claim, key, start, start.Add(24*time.Hour), big.NewInt(7), []domain.ClaimStatus{claim.Status})
		if err != nil {
			t.Fatal(err)
		}
		result := "rejected"
		if !exceeded {
			result = "admitted:" + saved.ID
		}
		if err := os.WriteFile(os.Getenv("SCAVIUM_ITER1659_OUT"), []byte(result), 0600); err != nil {
			t.Fatal(err)
		}
		if os.Getenv("SCAVIUM_ITER1659_HOLD") == "1" {
			for {
				time.Sleep(time.Second)
			}
		}
		return
	}
	saved, err := s.CreateClaimWithIdempotency(context.Background(), claim, key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("SCAVIUM_ITER1659_OUT"), []byte(saved.ID), 0600); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SCAVIUM_ITER1659_HOLD") == "1" {
		for {
			time.Sleep(time.Second)
		}
	}
}

func iter1659Child(t *testing.T, path, id, key string, budget bool) *exec.Cmd {
	t.Helper()
	output := filepath.Join(t.TempDir(), "result")
	cmd := exec.Command(os.Args[0], "-test.run=^TestIter1659ClaimProcessHelper$")
	mode := "0"
	if budget {
		mode = "1"
	}
	cmd.Env = append(os.Environ(), "SCAVIUM_ITER1659_CHILD=1", "SCAVIUM_ITER1659_DB="+path, "SCAVIUM_ITER1659_ID="+id, "SCAVIUM_ITER1659_KEY="+key, "SCAVIUM_ITER1659_BUDGET="+mode, "SCAVIUM_ITER1659_OUT="+output)
	return cmd
}

func iter1659Path(t *testing.T, s *Store) string {
	t.Helper()
	var path string
	if err := s.db.QueryRow("PRAGMA database_list").Scan(new(int), new(string), &path); err != nil {
		t.Fatal(err)
	}
	return path
}

func iter1659Result(t *testing.T, cmd *exec.Cmd) string {
	t.Helper()
	for _, entry := range cmd.Env {
		if strings.HasPrefix(entry, "SCAVIUM_ITER1659_OUT=") {
			data, err := os.ReadFile(strings.TrimPrefix(entry, "SCAVIUM_ITER1659_OUT="))
			if err != nil {
				t.Fatal(err)
			}
			return string(data)
		}
	}
	t.Fatal("missing child output path")
	return ""
}

func TestIter1659IdempotencyAcrossOSProcessRestart(t *testing.T) {
	s := openTempStore(t)
	path := iter1659Path(t, s)
	claim := testClaim("iter1659-original")
	claim.AmountWei = big.NewInt(7)
	saved, err := s.CreateClaimWithIdempotency(context.Background(), claim, "iter1659-replay")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := iter1659Child(t, path, "iter1659-new-worker", "iter1659-replay", false)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child process: %v %s", err, output)
	}
	if got := iter1659Result(t, cmd); got != saved.ID {
		t.Fatalf("child replay returned %q, want %q", got, saved.ID)
	}
	// Reopening after the child exits must still return the original claim.
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	got, err := reopened.GetClaimByIdempotencyKey(context.Background(), "iter1659-replay")
	if err != nil || got.ID != saved.ID {
		t.Fatalf("durable replay: got=%+v err=%v", got, err)
	}
}

func TestIter1660DailyBudgetAcrossOSProcesses(t *testing.T) {
	s := openTempStore(t)
	path := iter1659Path(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	cmds := []*exec.Cmd{iter1659Child(t, path, "iter1660-a", "iter1660-key-a", true), iter1659Child(t, path, "iter1660-b", "iter1660-key-b", true)}
	var wg sync.WaitGroup
	results := make([]string, len(cmds))
	errs := make([]error, len(cmds))
	for i, cmd := range cmds {
		wg.Add(1)
		go func(i int, cmd *exec.Cmd) {
			defer wg.Done()
			out, err := cmd.CombinedOutput()
			errs[i] = err
			results[i] = string(out)
		}(i, cmd)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("child %d: %v %s", i, err, results[i])
		}
	}
	admittedResponses, rejectedResponses := 0, 0
	for _, cmd := range cmds {
		result := iter1659Result(t, cmd)
		if strings.HasPrefix(result, "admitted:") {
			admittedResponses++
		} else if result == "rejected" {
			rejectedResponses++
		} else {
			t.Fatalf("unexpected child response %q", result)
		}
	}
	if admittedResponses != 1 || rejectedResponses != 1 {
		t.Fatalf("process results admitted=%d rejected=%d", admittedResponses, rejectedResponses)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	a, ea := reopened.GetClaim(context.Background(), "iter1660-a")
	b, eb := reopened.GetClaim(context.Background(), "iter1660-b")
	admitted := 0
	if ea == nil && a.ID != "" {
		admitted++
	} else if !errors.Is(ea, ErrNotFound) {
		t.Fatalf("a: %v", ea)
	}
	if eb == nil && b.ID != "" {
		admitted++
	} else if !errors.Is(eb, ErrNotFound) {
		t.Fatalf("b: %v", eb)
	}
	if admitted != 1 {
		t.Fatalf("cross-process budget admitted=%d want=1; outputs=%q", admitted, strings.Join(results, ";"))
	}
}

// A worker killed after committing a claim cannot erase its idempotency
// reservation. The successor must observe the committed claim, not pay again.
func TestIter1661SIGKILLAfterClaimCommit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix process kill semantics")
	}
	s := openTempStore(t)
	path := iter1659Path(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := iter1659Child(t, path, "iter1661-committed", "iter1661-key", false)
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
	var ready bool
	deadline := time.Now().Add(8 * time.Second)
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
		t.Fatal("child did not commit before deadline")
	}
	originalID := iter1659Result(t, cmd)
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
	replay := testClaim("iter1661-successor")
	replay.AmountWei = big.NewInt(7)
	got, err := reopened.CreateClaimWithIdempotency(context.Background(), replay, "iter1661-key")
	if err != nil || got.ID != originalID {
		t.Fatalf("after kill got=%+v err=%v original=%q", got, err, originalID)
	}
}
