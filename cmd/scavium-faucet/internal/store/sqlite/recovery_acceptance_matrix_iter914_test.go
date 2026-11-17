package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Recovery must fail closed for each independent form of non-canonical or
// incomplete evidence, then succeed once with fresh canonical evidence.
func TestRecovery914FailClosedEvidenceMatrixAcrossPhysicalReopen(t *testing.T) {
	scenarios := []struct {
		name   string
		mutate func(*reconciliationRPC86)
	}{
		{"wrong-chain", func(r *reconciliationRPC86) { r.chainID = 1 }},
		{"receipt-not-found", func(r *reconciliationRPC86) {
			r.receipt = nil
			r.receiptErr = errors.New("receipt temporarily unavailable")
		}},
		{"wrong-transaction-hash", func(r *reconciliationRPC86) { r.receipt.TxHash = common.HexToHash("0x1234") }},
		{"orphaned-block", func(r *reconciliationRPC86) {
			r.header = &types.Header{Number: big.NewInt(100), Extra: []byte("reorg-914")}
		}},
		{"insufficient-finality", func(r *reconciliationRPC86) { r.height = 101 }},
		{"reverted-receipt", func(r *reconciliationRPC86) { r.receipt.Status = types.ReceiptStatusFailed }},
		{"missing-canonical-header", func(r *reconciliationRPC86) { r.header = nil }},
		{"future-block", func(r *reconciliationRPC86) { r.receipt.BlockNumber = big.NewInt(110) }},
	}
	for _, tc := range scenarios {
		t.Run(tc.name, func(t *testing.T) {
			path, claim, hash := recovery913Fixture(t)
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			uncertain := recovery913Canonical(hash)
			tc.mutate(uncertain)
			if err := recovery914RunWithStableLease(s, uncertain, "invalid-914"); err == nil {
				t.Fatalf("%s was accepted", tc.name)
			}
			recovery913Counts(t, s, claim, 0, 1)
			if uncertain.sends != 0 {
				t.Fatalf("%s caused broadcast: %d", tc.name, uncertain.sends)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			canonical := recovery913Canonical(hash)
			if err := recovery914RunWithStableLease(reopened, canonical, "canonical-914"); err != nil {
				t.Fatalf("canonical recovery after %s: %v", tc.name, err)
			}
			recovery913Counts(t, reopened, claim, 1, 0)
			if err := recovery914RunWithStableLease(reopened, canonical, "repeat-914"); err != nil {
				t.Fatalf("repeat after %s: %v", tc.name, err)
			}
			recovery913Counts(t, reopened, claim, 1, 0)
			if canonical.sends != 0 {
				t.Fatalf("canonical recovery broadcast: %d", canonical.sends)
			}
		})
	}
}

// The evidence matrix tests canonicality, not lease expiry. A one-second lease
// races with SQLite preflight scans on loaded machines and can mask the actual
// canonicality assertion with an unrelated heartbeat deadline failure.
// Production lease expiry and cancellation are covered by dedicated tests.
func recovery914RunWithStableLease(s *Store, rpc *reconciliationRPC86, owner string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: owner,
		LeaseTTL: 15 * time.Second, MaxClaims: 1,
	})(ctx)
}
