package admin

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type registrationCancelIter4083 struct {
	ReadStore
	domain.FaucetTokenRegistrationStore
	cancel context.CancelFunc
	called bool
}

func (s *registrationCancelIter4083) GetTokenRegistration(ctx context.Context, id string) (domain.FaucetTokenRegistration, error) {
	s.cancel()
	return domain.FaucetTokenRegistration{ID: id, TokenID: "test"}, nil
}
func (s *registrationCancelIter4083) ReviewTokenRegistrationAtomic(ctx context.Context, id string, status domain.TokenRegistrationStatus, reason, actor string, now time.Time) (domain.FaucetTokenRegistration, error) {
	s.called = true
	return domain.FaucetTokenRegistration{}, errors.New("must not mutate")
}

func TestAdmin4083RegistrationReviewCanceledAfterPreflight(t *testing.T) {
	for _, status := range []string{"approved", "rejected"} {
		t.Run(status, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			store := &registrationCancelIter4083{cancel: cancel}
			svc := NewSQLiteReadAdminService(store)
			_, err := svc.ReviewTokenRegistration(ctx, "reg", RegistrationReviewRequest{Status: status}, "operator")
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("want cancellation, got %v", err)
			}
			if store.called {
				t.Fatal("atomic mutation called after cancellation")
			}
		})
	}
}
