package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter430: malformed operator input must never touch durable payout evidence.
func TestConfirmedPreflight430InvalidConfigurationPreservesSignedEvidence(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*ConfirmedRecoveryPreflightConfig422)
	}{
		{"missing-client", func(c *ConfirmedRecoveryPreflightConfig422) { c.Client = nil }},
		{"zero-confirmations", func(c *ConfirmedRecoveryPreflightConfig422) { c.MinConfirmations = 0 }},
		{"empty-owner", func(c *ConfirmedRecoveryPreflightConfig422) { c.Owner = "" }},
		{"short-lease", func(c *ConfirmedRecoveryPreflightConfig422) { c.LeaseTTL = time.Millisecond }},
		{"zero-batch", func(c *ConfirmedRecoveryPreflightConfig422) { c.MaxClaims = 0 }},
		{"oversized-batch", func(c *ConfirmedRecoveryPreflightConfig422) { c.MaxClaims = 1001 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
			cfg := ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "invalid-430", LeaseTTL: time.Second, MaxClaims: 1}
			tc.mutate(&cfg)
			if err := s.ConfirmedRecoveryPreflight422(cfg)(context.Background()); err == nil {
				t.Fatal("invalid configuration accepted")
			}
			assertPendingWithoutProof320(t, s, id)
			if rpc.sends != 0 {
				t.Fatal("invalid configuration broadcast a payout")
			}
			token, err := s.AcquireReconciliationFence(context.Background(), "after-invalid-430", time.Second)
			if err != nil {
				t.Fatalf("invalid configuration leaked lease: %v", err)
			}
			if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestConfirmedPreflight430NilStoreFailsClosed(t *testing.T) {
	var s *Store
	err := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{})(context.Background())
	if err == nil || !strings.Contains(err.Error(), "requires sqlite store") {
		t.Fatalf("nil store accepted: %v", err)
	}
}
