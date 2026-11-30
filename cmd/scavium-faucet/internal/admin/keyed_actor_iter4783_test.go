package admin

import (
	"context"
	"errors"
	"testing"
)

func TestKeyedActor4783RejectsUnattributedAuthorityAndMutations(t *testing.T) {
	s := NewSQLiteReadAdminService(nil)
	ctx := context.Background()
	for _, actor := range []string{"", "  \t "} {
		if err := s.EnableVerifiedToken(ctx, "token", actor); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("verified token actor=%q: %v", actor, err)
		}
		if err := s.EnableVerifiedTokenKey4331(ctx, "token", actor, "key"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("keyed verified token actor=%q: %v", actor, err)
		}
		if err := s.ClaimControlWithAuditKey(ctx, true, "claim", actor, "key"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("keyed claim actor=%q: %v", actor, err)
		}
		if _, err := s.RuntimePolicyWithAuditKey(ctx, true, SetRuntimePolicyRequest{}, actor, "key"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("keyed policy actor=%q: %v", actor, err)
		}
	}
}
