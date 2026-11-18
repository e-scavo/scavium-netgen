package sqlite

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
)

// This child represents the process at the irreversible RPC boundary: the
// signed transaction is already durable, the node may have accepted it, and
// the process dies before it can observe or persist the RPC response.
// It deliberately never releases the signed attempt or marks it failed.
func TestRecovery942InitialBroadcastCrashChild(t *testing.T) {
	if os.Getenv("SCAVIUM_942_CHILD") != "1" {
		return
	}
	path := os.Getenv("SCAVIUM_942_DB")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var pending int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != 1 {
		t.Fatalf("RPC reached without exactly one durable signed attempt: %d", pending)
	}
	// The remote node's acceptance and the local crash are indistinguishable
	// to a new worker. os.Exit skips defers, mimicking a killed process.
	os.Exit(74)
}

func TestRecovery942InitialBroadcastCrashAndAmbiguousRestart(t *testing.T) {
	for _, scenario := range []string{"unknown-receipt", "orphaned-receipt", "canonical-receipt"} {
		t.Run(scenario, func(t *testing.T) {
			path, claim, hash := recovery913Fixture(t)
			child := exec.Command(os.Args[0], "-test.run=^TestRecovery942InitialBroadcastCrashChild$")
			child.Env = append(os.Environ(), "SCAVIUM_942_CHILD=1", "SCAVIUM_942_DB="+path)
			output, err := child.CombinedOutput()
			if err == nil || !strings.Contains(err.Error(), "exit status 74") {
				t.Fatalf("expected crash at RPC boundary: %v %s", err, output)
			}
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			recovery913Counts(t, s, claim, 0, 1)
			rpc := recovery913Canonical(hash)
			switch scenario {
			case "unknown-receipt":
				rpc.receipt = nil
				rpc.receiptErr = ethereum.NotFound
			case "orphaned-receipt":
				orphan := &types.Header{Number: big.NewInt(100), Extra: []byte("orphaned-initial-broadcast-942")}
				rpc.receipt.BlockHash = orphan.Hash()
			}
			if scenario != "canonical-receipt" {
				err := recovery914RunWithStableLease(s, rpc, "uncertain-942")
				if err == nil {
					t.Fatal("uncertain or noncanonical RPC evidence confirmed payout")
				}
				recovery913Counts(t, s, claim, 0, 1)
				if rpc.sends != 0 {
					t.Fatalf("recovery retransmitted %d transactions", rpc.sends)
				}
			}
			canonical := recovery913Canonical(hash)
			if err := recovery914RunWithStableLease(s, canonical, "canonical-942"); err != nil {
				t.Fatalf("canonical recovery: %v", err)
			}
			recovery913Counts(t, s, claim, 1, 0)
			if err := recovery914RunWithStableLease(s, canonical, "repeat-942"); err != nil {
				t.Fatalf("repeat recovery: %v", err)
			}
			recovery913Counts(t, s, claim, 1, 0)
			if canonical.sends != 0 {
				t.Fatalf("unexpected rebroadcast: %d", canonical.sends)
			}
		})
	}
}
