package sqlite

import (
	"context"
	"math/big"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Multiple independent successors must not mistake a deep but orphaned receipt
// for finality. Once canonicality is restored, resolution remains single-shot.
func TestSender949OrphanedReceiptCompetingSuccessors(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	const n = 6
	stores := make([]*Store, n)
	for i := range stores {
		var err error
		stores[i], err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer stores[i].Close()
	}
	canonical := recovery913Canonical(hash)
	orphan := &types.Header{Number: big.NewInt(100), Extra: []byte("orphaned-949")}
	run := func(orphaned bool) {
		t.Helper()
		var wg sync.WaitGroup
		for i, s := range stores {
			wg.Add(1)
			go func(i int, s *Store) {
				defer wg.Done()
				rpc := recovery913Canonical(hash)
				if orphaned {
					rpc.header = orphan
				}
				_ = recovery914RunWithStableLease(s, rpc, "reorg-949-"+string(rune('a'+i)))
				if rpc.sends != 0 {
					t.Errorf("successor %d rebroadcast %d times", i, rpc.sends)
				}
			}(i, s)
		}
		wg.Wait()
	}
	run(true)
	recovery913Counts(t, stores[0], claim, 0, 1)
	run(false)
	if err := recovery914RunWithStableLease(stores[0], canonical, "final-949"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, stores[0], claim, 1, 0)
	run(true)
	recovery913Counts(t, stores[0], claim, 1, 0)
	var proofs int
	if err := stores[0].db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 {
		t.Fatalf("expected one proof, got %d", proofs)
	}
}

// A chain-ID mismatch must not resolve a durable signed attempt, even when
// the RPC offers a receipt that would otherwise appear canonical.
func TestSender950ChainMismatchCompetingSuccessors(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	stores := make([]*Store, 4)
	for i := range stores {
		var err error
		stores[i], err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer stores[i].Close()
	}
	var wg sync.WaitGroup
	for i, s := range stores {
		wg.Add(1)
		go func(i int, s *Store) {
			defer wg.Done()
			rpc := recovery913Canonical(hash)
			rpc.chainID = 1
			_ = recovery914RunWithStableLease(s, rpc, "chain-950-"+string(rune('a'+i)))
			if rpc.sends != 0 {
				t.Errorf("successor %d rebroadcast", i)
			}
		}(i, s)
	}
	wg.Wait()
	recovery913Counts(t, stores[0], claim, 0, 1)
	rpc := recovery913Canonical(hash)
	if err := recovery914RunWithStableLease(stores[0], rpc, "valid-950"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, stores[0], claim, 1, 0)
}
