package admin

import (
	"context"
	"errors"
	"testing"
)

func TestClaim4780UnattributedTransitionsRejected(t *testing.T) {
	for _, adapter := range []string{"memory", "facade"} {
		t.Run(adapter, func(t *testing.T) {
			var retry, cancel func(context.Context, string, string) error
			if adapter == "memory" {
				s := NewInMemoryAdminService()
				retry = s.RetryClaim
				cancel = s.CancelClaim
			} else {
				s := NewSQLiteReadAdminService(nil)
				retry = s.RetryClaim
				cancel = s.CancelClaim
			}
			for _, actor := range []string{"", "  \t "} {
				if err := retry(context.Background(), "claim-4780", actor); !errors.Is(err, ErrInvalidCampaign) {
					t.Fatalf("retry %q: %v", actor, err)
				}
				if err := cancel(context.Background(), "claim-4780", actor); !errors.Is(err, ErrInvalidCampaign) {
					t.Fatalf("cancel %q: %v", actor, err)
				}
			}
		})
	}
}
