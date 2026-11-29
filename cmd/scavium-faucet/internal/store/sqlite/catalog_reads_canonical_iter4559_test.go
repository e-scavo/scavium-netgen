package sqlite

import (
	"context"
	"errors"
	"testing"
)

func TestCatalog4559ReadsRejectNonCanonicalAndUnavailable(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"", " token ", "token ", " token", "\t"} {
		if _, err := s.GetFaucetToken(ctx, id); err == nil {
			t.Fatalf("token alias accepted %q", id)
		}
		if _, err := s.GetCampaign(ctx, id); err == nil {
			t.Fatalf("campaign alias accepted %q", id)
		}
	}
	for _, fn := range []func() error{
		func() error { _, err := s.GetFaucetToken(nil, "token"); return err },
		func() error { _, err := s.GetCampaign(nil, "campaign"); return err },
		func() error { var nilStore *Store; _, err := nilStore.GetFaucetToken(ctx, "token"); return err },
		func() error { var nilStore *Store; _, err := nilStore.GetCampaign(ctx, "campaign"); return err },
	} {
		if err := fn(); err == nil {
			t.Fatal("missing precondition accepted")
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.GetFaucetToken(canceled, "token"); !errors.Is(err, context.Canceled) {
		t.Fatalf("token canceled: %v", err)
	}
	if _, err := s.GetCampaign(canceled, "campaign"); !errors.Is(err, context.Canceled) {
		t.Fatalf("campaign canceled: %v", err)
	}
}
