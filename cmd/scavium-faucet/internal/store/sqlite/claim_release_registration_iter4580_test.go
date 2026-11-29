package sqlite

import (
	"context"
	"errors"
	"testing"
)

func TestClaim4580ReleaseRequiresCanonicalIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	for _, id := range []string{"", " claim-4580 ", "claim-4580 "} {
		if err := s.ReleaseUnsentClaim(context.Background(), id); err == nil {
			t.Fatalf("release accepted %q", id)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.ReleaseUnsentClaim(ctx, "claim-4580"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestRegistration4581DeleteRequiresLiveContext(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.DeleteTokenRegistration(ctx, "registration-4581"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if err := s.DeleteTokenRegistration(context.Background(), " registration-4581 "); err == nil {
		t.Fatal("accepted noncanonical registration")
	}
}
