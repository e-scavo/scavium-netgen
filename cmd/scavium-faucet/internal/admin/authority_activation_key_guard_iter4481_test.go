package admin

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A keyed activation must fail closed under the same policy boundaries as
// its unkeyed counterpart, without reaching the authority reader or store.
func TestVerifiedActivation4481KeyedNilContextFailsClosed(t *testing.T) {
	svc := NewSQLiteReadAdminService(nil)
	for _, tc := range []struct {
		name string
		fn   func() error
	}{
		{"token", func() error { return svc.EnableVerifiedTokenKey4331(nil, "token", "actor", "request") }},
		{"campaign", func() error { return svc.EnableVerifiedCampaignKey4331(nil, "campaign", "actor", "request") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err == nil || errors.Is(err, context.Canceled) {
				t.Fatalf("expected explicit missing context error, got %v", err)
			}
		})
	}
}

func TestVerifiedCampaign4482KeyedReservedPolicyPinnedDuringLookup(t *testing.T) {
	store := &lookupBlocked4324{
		reservedCampaignActivationStore: reservedCampaignActivationStore{campaign: domain.Campaign{ID: "campaign", TokenID: "dynamic"}},
		entered:                         make(chan struct{}), resume: make(chan struct{}),
	}
	svc := NewSQLiteReadAdminService(store)
	svc.ConfigureAuthorityActivation(unusedAuthorityReader{}, 31337, 2, [32]byte{})
	svc.SetReservedTokenIDs([]string{"native"})
	done := make(chan error, 1)
	go func() {
		done <- svc.EnableVerifiedCampaignKey4331(context.Background(), "campaign", "operator", "request")
	}()
	<-store.entered
	if svc.reservedMu.TryLock() {
		svc.reservedMu.Unlock()
		close(store.resume)
		<-done
		t.Fatal("reserved policy lock not held during keyed lookup")
	}
	if svc.authorityMu.TryLock() {
		svc.authorityMu.Unlock()
		close(store.resume)
		<-done
		t.Fatal("authority policy lock not held during keyed lookup")
	}
	close(store.resume)
	// The fixture does not implement the keyed durable adapter. It must fail
	// closed rather than falling back to an unkeyed activation.
	if err := <-done; !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("expected durable adapter rejection, got %v", err)
	}
	if store.invoked {
		t.Fatal("unkeyed activation unexpectedly invoked")
	}
	if !svc.reservedMu.TryLock() {
		t.Fatal("reserved policy lock leaked")
	}
	svc.reservedMu.Unlock()
	if !svc.authorityMu.TryLock() {
		t.Fatal("authority policy lock leaked")
	}
	svc.authorityMu.Unlock()
}

func TestVerifiedCampaign4483KeyedCanceledLookupReleasesLocks(t *testing.T) {
	store := &lookupBlocked4324{
		reservedCampaignActivationStore: reservedCampaignActivationStore{campaign: domain.Campaign{ID: "campaign", TokenID: "dynamic"}},
		entered:                         make(chan struct{}), resume: make(chan struct{}),
	}
	svc := NewSQLiteReadAdminService(store)
	svc.ConfigureAuthorityActivation(unusedAuthorityReader{}, 31337, 2, [32]byte{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- svc.EnableVerifiedCampaignKey4331(ctx, "campaign", "operator", "request") }()
	<-store.entered
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if !svc.reservedMu.TryLock() {
		t.Fatal("reserved lock leaked")
	}
	svc.reservedMu.Unlock()
	if !svc.authorityMu.TryLock() {
		t.Fatal("authority lock leaked")
	}
	svc.authorityMu.Unlock()
	if store.invoked {
		t.Fatal("activation invoked after cancellation")
	}
}

func TestVerifiedCampaign4484KeyedReservedTokenRejectedBeforeRPC(t *testing.T) {
	store := &reservedCampaignActivationStore{campaign: domain.Campaign{ID: "campaign", TokenID: "native"}}
	svc := NewSQLiteReadAdminService(store)
	svc.ConfigureAuthorityActivation(unusedAuthorityReader{}, 31337, 2, [32]byte{})
	svc.SetReservedTokenIDs([]string{"native"})
	if err := svc.EnableVerifiedCampaignKey4331(context.Background(), "campaign", "operator", "request"); err == nil {
		t.Fatal("expected reserved token rejection")
	}
	if store.invoked {
		t.Fatal("activation invoked for reserved token")
	}
}
