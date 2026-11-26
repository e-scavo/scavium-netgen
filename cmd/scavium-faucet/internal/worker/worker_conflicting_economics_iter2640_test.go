package worker

import (
	"context"
	"errors"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter2640: inconsistent economic snapshots must never be treated as an
// ordinary unsent reservation eligible for release and subsequent replay.
func TestWorker2640ConflictingEconomicSnapshotsPreserveLease(t *testing.T) {
	base := fakeClaim("economic2640")
	altered := base
	altered.AmountWei = new(big.Int).Add(base.AmountWei, big.NewInt(1))
	other := fakeClaim("safe2640")
	for _, tc := range []struct {
		name        string
		claimsFirst bool
		adapterErr  bool
	}{
		{"unsigned_first_error", true, true}, {"altered_first_error", false, true},
		{"unsigned_first_batch", true, false}, {"altered_first_batch", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claims := []domain.Claim{base, altered, other}
			if !tc.claimsFirst {
				claims[0], claims[1] = claims[1], claims[0]
			}
			var err error
			if tc.adapterErr {
				err = errors.New("adapter error")
			}
			q := &signedMalformedQueue2636{claimsReturned: claims, err: err}
			sender := &fakeSender{}
			got := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if got == nil || !strings.Contains(got.Error(), "reconciliation required") {
				t.Fatalf("expected reconciliation: %v", got)
			}
			if len(q.released) != 1 || q.released[0] != other.ID {
				t.Fatalf("unsafe releases: %v", q.released)
			}
			if sender.calls != 0 {
				t.Fatalf("unexpected send: %d", sender.calls)
			}
		})
	}
}

// Iter2641: an inconsistent destination or token contract is equally unsafe
// even when the nominal amount matches. A distinct lease can still be cleaned.
func TestWorker2641ConflictingRecipientOrTokenPreserveLease(t *testing.T) {
	base := fakeClaim("identity2641")
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Claim)
	}{
		{"recipient", func(c *domain.Claim) { c.Address[19] ^= 1 }},
		{"token_address", func(c *domain.Claim) { c.TokenAddress[19] ^= 1 }},
		{"token_id", func(c *domain.Claim) { c.TokenID += "-different" }},
		// Iter2645: token symbol and lifecycle state are part of the durable
		// snapshot. Divergence under one ID cannot authorize lease release.
		{"token_symbol", func(c *domain.Claim) { c.TokenSymbol += "-different" }},
		{"lifecycle_status", func(c *domain.Claim) { c.Status = domain.ClaimStatusSent }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := base
			tc.mutate(&changed)
			q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{base, changed, fakeClaim("safe2641")}, err: errors.New("adapter error")}
			sender := &fakeSender{}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "reconciliation required") {
				t.Fatalf("expected reconciliation: %v", err)
			}
			if len(q.released) != 1 || q.released[0] != "safe2641" || sender.calls != 0 {
				t.Fatalf("unsafe cleanup: %v, sends=%d", q.released, sender.calls)
			}
		})
	}
}

// Iter2646: malformed successful responses and adapter errors must share the
// same fail-closed cleanup policy regardless of which snapshot is returned first.
func TestWorker2646ConflictingSnapshotMetadataBothCleanupPaths(t *testing.T) {
	base := fakeClaim("metadata2646")
	safe := fakeClaim("safe2646")
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Claim)
	}{
		{"symbol", func(c *domain.Claim) { c.TokenSymbol = "untrusted" }},
		{"status", func(c *domain.Claim) { c.Status = domain.ClaimStatusConfirmed }},
	} {
		for _, reverse := range []bool{false, true} {
			for _, withError := range []bool{false, true} {
				changed := base
				tc.mutate(&changed)
				claims := []domain.Claim{base, changed, safe}
				if reverse {
					claims[0], claims[1] = claims[1], claims[0]
				}
				var adapterErr error
				if withError {
					adapterErr = errors.New("adapter unavailable")
				}
				q := &signedMalformedQueue2636{claimsReturned: claims, err: adapterErr}
				sender := &fakeSender{}
				got := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
				if got == nil || !strings.Contains(got.Error(), "reconciliation required") || len(q.released) != 1 || q.released[0] != safe.ID || sender.calls != 0 {
					t.Fatalf("%s reverse=%v error=%v: got=%v releases=%v sends=%d", tc.name, reverse, withError, got, q.released, sender.calls)
				}
			}
		}
	}
}
