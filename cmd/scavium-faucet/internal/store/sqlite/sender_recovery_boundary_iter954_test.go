package sqlite

import (
	"errors"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"testing"
)

// Iter954: successive network and finality uncertainty never authorizes a payout.
func TestSender954SuccessiveFinalityReorgAndCanonicalRecovery(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	scenarios := []struct {
		name   string
		mutate func(*reconciliationRPC86)
	}{
		{"head-below-receipt", func(r *reconciliationRPC86) { r.height = 99 }},
		{"insufficient-confirmations", func(r *reconciliationRPC86) { r.height = 101 }},
		{"reorg-header", func(r *reconciliationRPC86) {
			r.header = &types.Header{Number: big.NewInt(100), Extra: []byte("fork-954")}
		}},
		{"receipt-unavailable", func(r *reconciliationRPC86) { r.receipt = nil; r.receiptErr = errors.New("temporarily unavailable") }},
	}
	for _, tc := range scenarios {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		rpc := recovery913Canonical(hash)
		tc.mutate(rpc)
		if err := recovery914RunWithStableLease(s, rpc, "uncertain-954-"+tc.name); err == nil {
			t.Errorf("%s accepted", tc.name)
		}
		recovery913Counts(t, s, claim, 0, 1)
		if rpc.sends != 0 {
			t.Errorf("%s rebroadcast %d", tc.name, rpc.sends)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	canonical := recovery913Canonical(hash)
	if err := recovery914RunWithStableLease(s, canonical, "canonical-954"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if canonical.sends != 0 {
		t.Fatal("unexpected rebroadcast")
	}
}
