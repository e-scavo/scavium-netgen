package sqlite

import (
	"context"
	"errors"
	"sync"
	"testing"
)

// A signed payout surviving a process crash must remain unresolved while the
// network is uncertain, even if independent successors inspect the same DB.
// Once canonical evidence is available, only one durable confirmation may exist.
func TestSender946CompetingSuccessorsAfterAmbiguousCrash(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	const successors = 6
	stores := make([]*Store, 0, successors)
	for i := 0; i < successors; i++ {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		stores = append(stores, s)
		defer s.Close()
	}
	run := func(canonical bool) {
		var wg sync.WaitGroup
		for i, s := range stores {
			wg.Add(1)
			go func(i int, s *Store) {
				defer wg.Done()
				rpc := recovery913Canonical(hash)
				if !canonical {
					rpc.receipt = nil
					rpc.receiptErr = errors.New("receipt RPC unavailable")
				}
				// Lease contention and uncertain RPC failures are legitimate outcomes;
				// durability and the absence of rebroadcast are asserted below.
				_ = recovery914RunWithStableLease(s, rpc, "successor-946-"+string(rune('a'+i)))
				if rpc.sends != 0 {
					t.Errorf("successor %d rebroadcasted %d times", i, rpc.sends)
				}
			}(i, s)
		}
		wg.Wait()
	}
	run(false)
	recovery913Counts(t, stores[0], claim, 0, 1)
	run(true)
	// A final uncontended pass must complete even if all competing contenders
	// lost their leases during the first canonical round.
	if err := recovery914RunWithStableLease(stores[0], recovery913Canonical(hash), "final-946"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, stores[0], claim, 1, 0)
	var n int
	if err := stores[0].db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected exactly one confirmation, got %d", n)
	}
}
