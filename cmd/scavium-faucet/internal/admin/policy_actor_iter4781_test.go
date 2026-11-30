package admin

import (
	"context"
	"errors"
	"testing"
)

func TestPolicy4781UnattributedWritesRejected(t *testing.T) {
	for _, adapter := range []string{"memory", "facade"} {
		t.Run(adapter, func(t *testing.T) {
			var set func(context.Context, SetRuntimePolicyRequest, string) (RuntimePolicyResponse, error)
			var clear func(context.Context, string) error
			if adapter == "memory" {
				s := NewInMemoryAdminService()
				set = s.SetRuntimePolicy
				clear = s.ClearRuntimePolicy
			} else {
				s := NewSQLiteReadAdminService(nil)
				set = s.SetRuntimePolicy
				clear = s.ClearRuntimePolicy
			}
			for _, actor := range []string{"", " \t "} {
				if _, err := set(context.Background(), SetRuntimePolicyRequest{}, actor); !errors.Is(err, ErrInvalidCampaign) {
					t.Fatalf("set %q: %v", actor, err)
				}
				if err := clear(context.Background(), actor); !errors.Is(err, ErrInvalidCampaign) {
					t.Fatalf("clear %q: %v", actor, err)
				}
			}
		})
	}
}
