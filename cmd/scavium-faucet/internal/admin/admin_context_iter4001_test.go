package admin

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter4001: cancelation must not mutate policy, registrations, auxiliary admin state, or audit.
func TestAdmin4001CanceledAuxiliaryMutations(t *testing.T) {
	s := NewInMemoryAdminService()
	live := context.Background()
	ctx, cancel := context.WithCancel(live)
	cancel()
	before, e := s.RecentAuditLog(live, 100)
	if e != nil {
		t.Fatal(e)
	}
	tests := []struct {
		name string
		run  func(context.Context) error
	}{
		{"set mode", func(c context.Context) error { return s.SetMode(c, "paused", "admin") }},
		{"blocklist add", func(c context.Context) error {
			return s.BlocklistAdd(c, abuse.KeyType("wallet"), "0x1111111111111111111111111111111111111111", "test", "admin")
		}},
		{"blocklist remove", func(c context.Context) error {
			return s.BlocklistRemove(c, abuse.KeyType("wallet"), "0x1111111111111111111111111111111111111111", "admin")
		}},
		{"clear policy", func(c context.Context) error { return s.ClearRuntimePolicy(c, "admin") }},
		{"set policy", func(c context.Context) error {
			_, err := s.SetRuntimePolicy(c, SetRuntimePolicyRequest{}, "admin")
			return err
		}},
		{"invitation", func(c context.Context) error {
			_, err := s.CreateInvitationCode(c, InvitationCodeRequest{Code: "C4001", CampaignID: "campaign4001", MaxUses: 1}, "admin")
			return err
		}},
		{"allowlist", func(c context.Context) error {
			return s.AddAllowlistEntry(c, AllowlistAddRequest{CampaignID: "campaign4001", Address: "0x1111111111111111111111111111111111111111"}, "admin")
		}},
		{"submit registration", func(c context.Context) error {
			_, err := s.CreatePendingTokenRegistration(c, domain.FaucetTokenRegistration{})
			return err
		}},
		{"review registration", func(c context.Context) error {
			_, err := s.ReviewTokenRegistration(c, "missing", RegistrationReviewRequest{}, "admin")
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled: %v", err)
			}
			if err := tc.run(nil); err == nil {
				t.Fatal("nil context accepted")
			}
		})
	}
	after, e := s.RecentAuditLog(live, 100)
	if e != nil || len(before) != len(after) {
		t.Fatalf("audit changed %d -> %d: %v", len(before), len(after), e)
	}
}
