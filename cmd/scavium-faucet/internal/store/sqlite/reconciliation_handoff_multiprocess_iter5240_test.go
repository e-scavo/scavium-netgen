package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter5240: the authority handoff is performed by an independent OS process,
// rather than another connection owned by the recovering process.
func TestFencedRecoveryHandoff5240Child(t *testing.T) {
	if os.Getenv("SCAVIUM_5240_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_5240_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	owner := os.Getenv("SCAVIUM_5240_OWNER")
	generation := os.Getenv("SCAVIUM_5240_GENERATION")
	var old ReconciliationFence
	var expiry string
	if err := s.db.QueryRowContext(ctx, `SELECT owner, generation, expires_at FROM reconciliation_fence LIMIT 1`).Scan(&old.Owner, &old.Generation, &expiry); err != nil {
		t.Fatalf("read fence: %v", err)
	}
	old.ExpiresAt, err = time.Parse(time.RFC3339Nano, expiry)
	if err != nil {
		t.Fatal(err)
	}
	if old.Owner != owner || fmt.Sprint(old.Generation) != generation {
		t.Fatalf("unexpected old fence: %+v", old)
	}
	if err := s.ReleaseReconciliationFence(ctx, old); err != nil {
		t.Fatal(err)
	}
	successor, err := s.AcquireReconciliationFence(ctx, "successor-5240", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation <= old.Generation {
		t.Fatalf("generation did not advance: %d -> %d", old.Generation, successor.Generation)
	}
	// Iter5241: an old token cannot release a lease acquired by the child.
	if err := s.ReleaseReconciliationFence(ctx, old); err == nil {
		t.Fatal("stale token released successor lease")
	}
	var ownerAfter string
	if err := s.db.QueryRowContext(ctx, `SELECT owner FROM reconciliation_fence WHERE id=1`).Scan(&ownerAfter); err != nil || ownerAfter != successor.Owner {
		t.Fatalf("successor lease changed: %q %v", ownerAfter, err)
	}
}

func TestFencedRecoveryHandoff5240AcrossProcesses(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Linux process test")
	}
	for _, at := range []int{1, 2, 3} {
		t.Run(fmt.Sprint(at), func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			ctx := context.Background()
			var seq int
			var name, path string
			if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
				t.Fatal(err)
			}
			fence, err := s.AcquireReconciliationFence(ctx, "original-5240", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			var hash string
			if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			base := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: 1, GasUsed: 21000}}
			handoff := func() {
				cmd := exec.Command(os.Args[0], "-test.run=^TestFencedRecoveryHandoff5240Child$")
				cmd.Env = append(os.Environ(), "SCAVIUM_5240_CHILD=1", "SCAVIUM_5240_DB="+path, "SCAVIUM_5240_OWNER="+fence.Owner, "SCAVIUM_5240_GENERATION="+fmt.Sprint(fence.Generation))
				if output, e := cmd.CombinedOutput(); e != nil {
					t.Fatalf("independent process handoff: %v: %s", e, strings.TrimSpace(string(output)))
				}
			}
			rpc := &recoveryHandoff5229{reconciliationRPC86: base, at: at, handoff: handoff}
			summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
			if err == nil || summary.Resolved != 0 {
				t.Fatalf("stale operator resolved: %+v %v", summary, err)
			}
			other, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			var status string
			if err := other.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("stale operator changed claim: %s %v", status, err)
			}
			var pending int
			if err := other.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil || pending != 1 {
				t.Fatalf("stale operator changed journal: %d %v", pending, err)
			}
			successor, err := other.AcquireReconciliationFence(ctx, "successor-5240", time.Minute)
			if err == nil {
				t.Fatalf("unexpected second successor: %+v", successor)
			}
			// The child has left an active successor lease. Release it explicitly using
			// the exact durable token, then allow the new owner to recover.
			var active ReconciliationFence
			var activeExpiry string
			if err := other.db.QueryRowContext(ctx, `SELECT owner, generation, expires_at FROM reconciliation_fence LIMIT 1`).Scan(&active.Owner, &active.Generation, &activeExpiry); err != nil {
				t.Fatal(err)
			}
			active.ExpiresAt, err = time.Parse(time.RFC3339Nano, activeExpiry)
			if err != nil {
				t.Fatal(err)
			}
			if active.Owner != "successor-5240" {
				t.Fatalf("unexpected successor %q", active.Owner)
			}
			if err := other.ReleaseReconciliationFence(ctx, active); err != nil {
				t.Fatal(err)
			}
			successor, err = other.AcquireReconciliationFence(ctx, "final-5240", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			summary, err = other.ReconcileConfirmedSignedTransactionsFenced(ctx, base, 3, *successor, 1)
			if err != nil || summary.Resolved != 1 || base.sends != 0 {
				t.Fatalf("final recovery: %+v err=%v sends=%d", summary, err, base.sends)
			}
		})
	}
}
