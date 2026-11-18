package sqlite

import (
	"context"
	"errors"
	"math/big"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter951: a single durable signed attempt traverses successive independent
// RPC failure modes. None may turn an uncertain broadcast into a new send.
func TestSender951SequentialUncertaintyAcrossReopens(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	cases := []struct {
		name   string
		change func(*reconciliationRPC86)
	}{
		{"receipt unavailable", func(r *reconciliationRPC86) { r.receipt = nil; r.receiptErr = errors.New("transport disconnected") }},
		{"orphaned block", func(r *reconciliationRPC86) {
			r.header = &types.Header{Number: big.NewInt(100), Extra: []byte("orphaned-951")}
		}},
		{"wrong network", func(r *reconciliationRPC86) { r.chainID = 1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			rpc := recovery913Canonical(hash)
			tc.change(rpc)
			_ = recovery914RunWithStableLease(s, rpc, "uncertain-951-"+tc.name)
			if rpc.sends != 0 {
				t.Fatalf("unexpected rebroadcast: %d", rpc.sends)
			}
			recovery913Counts(t, s, claim, 0, 1)
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
	const successors = 6
	var wg sync.WaitGroup
	for i := 0; i < successors; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s, err := Open(path)
			if err != nil {
				t.Errorf("open successor: %v", err)
				return
			}
			defer s.Close()
			rpc := recovery913Canonical(hash)
			_ = recovery914RunWithStableLease(s, rpc, "final-951-"+string(rune('a'+i)))
			if rpc.sends != 0 {
				t.Errorf("successor rebroadcast: %d", rpc.sends)
			}
		}(i)
	}
	wg.Wait()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rpc := recovery913Canonical(hash)
	if err := recovery914RunWithStableLease(s, rpc, "final-stable-951"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	var proofs int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || rpc.sends != 0 {
		t.Fatalf("proofs=%d rebroadcasts=%d", proofs, rpc.sends)
	}
}
