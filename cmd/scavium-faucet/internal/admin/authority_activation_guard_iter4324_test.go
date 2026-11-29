package admin

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type lookupBlocked4324 struct {
	reservedCampaignActivationStore
	entered chan struct{}
	resume  chan struct{}
}

func (s *lookupBlocked4324) GetCampaign(ctx context.Context, id string) (domain.Campaign, error) {
	close(s.entered)
	select {
	case <-s.resume:
		return s.campaign, nil
	case <-ctx.Done():
		return domain.Campaign{}, ctx.Err()
	}
}

func TestVerifiedCampaign4324ReservedPolicyPinnedDuringLookup(t *testing.T) {
	store := &lookupBlocked4324{
		reservedCampaignActivationStore: reservedCampaignActivationStore{campaign: domain.Campaign{ID: "campaign", TokenID: "dynamic"}},
		entered:                         make(chan struct{}), resume: make(chan struct{}),
	}
	svc := NewSQLiteReadAdminService(store)
	svc.ConfigureAuthorityActivation(unusedAuthorityReader{}, 31337, 2, [32]byte{})
	svc.SetReservedTokenIDs([]string{"native"})
	done := make(chan error, 1)
	go func() { done <- svc.EnableVerifiedCampaign(context.Background(), "campaign", "operator") }()
	<-store.entered
	if svc.reservedMu.TryLock() {
		svc.reservedMu.Unlock()
		close(store.resume)
		<-done
		t.Fatal("reserved policy lock not held during campaign lookup")
	}
	close(store.resume)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !svc.reservedMu.TryLock() {
		t.Fatal("reserved lock leaked after activation")
	}
	svc.reservedMu.Unlock()
}

func TestVerifiedActivation4325NilContextFailsClosed(t *testing.T) {
	svc := NewSQLiteReadAdminService(nil)
	for _, tc := range []struct {
		name string
		fn   func() error
	}{
		{"token", func() error { return svc.EnableVerifiedToken(nil, "token", "actor") }},
		{"campaign", func() error { return svc.EnableVerifiedCampaign(nil, "campaign", "actor") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err == nil || errors.Is(err, context.Canceled) {
				t.Fatalf("expected explicit missing context error, got %v", err)
			}
		})
	}
}

func TestVerifiedCampaign4326CanceledLookupReleasesPolicyLocks(t *testing.T) {
	store := &lookupBlocked4324{
		reservedCampaignActivationStore: reservedCampaignActivationStore{campaign: domain.Campaign{ID: "campaign", TokenID: "dynamic"}},
		entered:                         make(chan struct{}), resume: make(chan struct{}),
	}
	svc := NewSQLiteReadAdminService(store)
	svc.ConfigureAuthorityActivation(unusedAuthorityReader{}, 31337, 2, [32]byte{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.EnableVerifiedCampaign(ctx, "campaign", "operator") }()
	<-store.entered
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
	if !svc.reservedMu.TryLock() {
		t.Fatal("reserved policy lock leaked on canceled lookup")
	}
	svc.reservedMu.Unlock()
	if !svc.authorityMu.TryLock() {
		t.Fatal("authority policy lock leaked on canceled lookup")
	}
	svc.authorityMu.Unlock()
	if store.invoked {
		t.Fatal("activation invoked after lookup cancellation")
	}
}
