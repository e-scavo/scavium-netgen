package sqlite

import (
	"context"
	"errors"
	"testing"
)

// Iter952: after a canonical resolution, an unrelated stale successor must
// not create a second confirmation, reopen the nonce, or rebroadcast.
func TestSender952ResolvedHistorySurvivesStaleSuccessors(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	rpc := recovery913Canonical(hash)
	if err := recovery914RunWithStableLease(s, rpc, "confirm-952"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ {
		successor, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		stale := recovery913Canonical(hash)
		stale.receipt = nil
		stale.receiptErr = errors.New("stale RPC")
		_ = recovery914RunWithStableLease(successor, stale, "stale-952-"+string(rune('a'+i)))
		if stale.sends != 0 {
			t.Fatalf("stale successor %d broadcast", i)
		}
		recovery913Counts(t, successor, claim, 1, 0)
		if err := successor.Close(); err != nil {
			t.Fatal(err)
		}
	}
	final, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer final.Close()
	var proofs int
	if err := final.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 {
		t.Fatalf("expected one durable confirmation, got %d", proofs)
	}
}
