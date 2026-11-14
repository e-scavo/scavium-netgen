package admin

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The embedded interfaces advertise read/registration capabilities, but not
// ReviewTokenRegistrationAtomic. Mutations must not be attempted.
type nonAtomicRegistrationStoreIter38 struct {
	ReadStore
	domain.FaucetTokenRegistrationStore
}

func TestRegistrationReviewRequiresAtomicStoreIter38(t *testing.T) {
	svc := NewSQLiteReadAdminService(nonAtomicRegistrationStoreIter38{})
	for _, status := range []string{"approved", "rejected"} {
		_, err := svc.ReviewTokenRegistration(context.Background(), "registration", RegistrationReviewRequest{Status: status}, "operator")
		if !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("status %s: got %v, want fail-closed ErrInvalidCampaign", status, err)
		}
	}
}
