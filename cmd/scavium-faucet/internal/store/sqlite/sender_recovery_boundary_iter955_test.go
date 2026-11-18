package sqlite

import (
	"context"
	"sync"
	"testing"
)

// Iter955: a wave of uncertain successors cannot erase the signed journal;
// a later canonical wave must leave one and only one durable confirmation.
func TestSender955ConcurrentUncertaintyThenCanonicalSuccessors(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	runWave := func(canonical bool) {
		var wg sync.WaitGroup
		for i := 0; i < 6; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				s, err := Open(path)
				if err != nil {
					t.Errorf("open: %v", err)
					return
				}
				defer s.Close()
				rpc := recovery913Canonical(hash)
				if !canonical {
					rpc.height = 101
				}
				_ = recovery914RunWithStableLease(s, rpc, "wave-955-"+map[bool]string{true: "canonical", false: "uncertain"}[canonical]+"-"+string(rune('a'+i)))
				if rpc.sends != 0 {
					t.Errorf("rebroadcast: %d", rpc.sends)
				}
			}(i)
		}
		wg.Wait()
	}
	runWave(false)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 0, 1)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	runWave(true)
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	canonical := recovery913Canonical(hash)
	if err := recovery914RunWithStableLease(s, canonical, "settle-955"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	var count int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("durable confirmations=%d", count)
	}
}
