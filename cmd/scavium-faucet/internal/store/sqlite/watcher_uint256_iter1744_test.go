package sqlite

import (
	"context"
	"math/big"
	"testing"
)

// TestWatcher1744RejectsOffPageOversizedClaimAmount protects the global
// inventory boundary: the selected page must not hide an unrepresentable
// EVM amount on a later sent claim.
func TestWatcher1744RejectsOffPageOversizedClaimAmount(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "first-1744")
	makeSentClaim624(t, s, "second-1744")
	oversized := new(big.Int).Lsh(big.NewInt(1), 256).String()
	if _, err := s.db.Exec("UPDATE requests SET amount_wei=? WHERE id=?", oversized, "second-1744"); err != nil {
		t.Fatal(err)
	}
	pending, err := s.ListPendingTransactions(context.Background(), 1)
	if err == nil || len(pending) != 0 {
		t.Fatalf("oversized off-page amount accepted: pending=%v err=%v", pending, err)
	}
}

// TestWatcher1745AcceptsMaximumUint256 prevents the fail-closed boundary
// from rejecting the largest amount that an EVM uint256 can encode.
func TestWatcher1745AcceptsMaximumUint256(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "max-1745")
	maximum := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)).String()
	if _, err := s.db.Exec("UPDATE requests SET amount_wei=? WHERE id=?", maximum, "max-1745"); err != nil {
		t.Fatal(err)
	}
	pending, err := s.ListPendingTransactions(context.Background(), 1)
	if err != nil || len(pending) != 1 {
		t.Fatalf("maximum uint256 rejected: pending=%v err=%v", pending, err)
	}
}
