package sqlite

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Iter2331-2333 exercises recovery through separate OS processes, rather than
// two handles owned by the same Go test process. The RPC is a deterministic
// fixture; no blockchain broadcast is made.
func TestRecovery2331ChildProcess(t *testing.T) {
	if os.Getenv("SCAVIUM_RECOVERY2331_CHILD") != "1" {
		return
	}
	ctx := context.Background()
	s, err := Open(os.Getenv("SCAVIUM_RECOVERY2331_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	claim := os.Getenv("SCAVIUM_RECOVERY2331_CLAIM")
	fence, err := s.AcquireReconciliationFence(ctx, "child-2331", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc, err := recovery815RPC(s, claim)
	if err != nil {
		t.Fatal(err)
	}
	mode := os.Getenv("SCAVIUM_RECOVERY2331_MODE")
	if mode == "transport" {
		rpc.receiptErr = errors.New("deliberate unavailable RPC")
	}
	err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence)
	if mode == "transport" {
		if err == nil {
			t.Fatal("RPC outage unexpectedly resolved")
		}
		assertPendingWithoutProof320(t, s, claim)
	} else if err != nil {
		t.Fatalf("child recovery: %v", err)
	} else {
		assertSingleConfirmation1076(t, s, claim)
	}
	if rpc.sends != 0 {
		t.Fatalf("unexpected rebroadcast: %d", rpc.sends)
	}
	if err = s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
}

func TestRecovery2331To2333CrossProcessRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, mode string
		confirmed  bool
	}{
		{"2331-child-confirms", "confirm", true},
		{"2332-child-rpc-unavailable", "transport", false},
		{"2333-child-confirms-reopen", "confirm", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			ctx := context.Background()
			var path string
			if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery2331ChildProcess$", "-test.v")
			cmd.Env = append(os.Environ(), "SCAVIUM_RECOVERY2331_CHILD=1", "SCAVIUM_RECOVERY2331_DB="+path, "SCAVIUM_RECOVERY2331_CLAIM="+claim, "SCAVIUM_RECOVERY2331_MODE="+tc.mode)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("child process: %v\n%s", err, output)
			}
			if !strings.Contains(string(output), "PASS") {
				t.Fatalf("child did not complete: %s", output)
			}
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			var proofs, txs int
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&txs); err != nil {
				t.Fatal(err)
			}
			if tc.confirmed {
				if proofs != 1 || txs != 1 {
					t.Fatalf("child commit missing: proofs=%d txs=%d", proofs, txs)
				}
				good, err := recovery815RPC(reopened, claim)
				if err != nil {
					t.Fatal(err)
				}
				fence, err := reopened.AcquireReconciliationFence(ctx, "parent-2333", time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, good, claim, 3, *fence); err == nil {
					t.Fatal("duplicate resolution accepted")
				}
				assertSingleConfirmation1076(t, reopened, claim)
			} else {
				if proofs != 0 || txs != 0 {
					t.Fatalf("outage committed: proofs=%d txs=%d", proofs, txs)
				}
				assertPendingWithoutProof320(t, reopened, claim)
				fence, err := reopened.AcquireReconciliationFence(ctx, "parent-2332", time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				good, err := recovery815RPC(reopened, claim)
				if err != nil {
					t.Fatal(err)
				}
				if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, good, claim, 3, *fence); err != nil {
					t.Fatal(err)
				}
				assertSingleConfirmation1076(t, reopened, claim)
			}
		})
	}
}
