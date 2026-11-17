package sqlite

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter446: the reconciliation lease must exclude a different OS process, not
// just another handle within the same test process.
func TestConfirmedPreflight446FenceExcludesOtherProcess(t *testing.T) {
	mode := os.Getenv("SCAVIUM_FENCE_CHILD_446")
	if mode != "" {
		path := os.Getenv("SCAVIUM_FENCE_DB_446")
		if path == "" {
			t.Fatal("missing child database")
		}
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
		err = s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "child-fence-446", LeaseTTL: 15 * time.Second, MaxClaims: 1})(context.Background())
		if mode == "held" && err == nil {
			t.Fatal("child acquired already-held fence")
		}
		if mode == "released" && err != nil {
			t.Fatalf("child could not acquire released fence: %v", err)
		}
		if rpc.sends != 0 {
			t.Fatal("child broadcast while fenced out")
		}
		return
	}
	s := openTempStore(t)
	defer s.Close()
	var seq int
	var name, path string
	if err := s.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "parent-fence-446", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if token != nil {
			_ = s.ReleaseReconciliationFence(context.Background(), *token)
		}
	}()
	runFenceChild446(t, path, "held")
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
	token = nil
	// Iter447: after explicit release, another OS process can acquire the
	// fence and complete a clean, empty preflight without a broadcast.
	runFenceChild446(t, path, "released")
}

func runFenceChild446(t *testing.T, path, mode string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestConfirmedPreflight446FenceExcludesOtherProcess$", "-test.count=1")
	cmd.Env = append(os.Environ(), "SCAVIUM_FENCE_CHILD_446="+mode, "SCAVIUM_FENCE_DB_446="+path)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fence child %s: %v\n%s", mode, err, output)
	}
}
