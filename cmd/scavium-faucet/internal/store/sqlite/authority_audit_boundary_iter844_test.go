package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Privileged write APIs must fail closed on invalid infrastructure boundaries,
// including typed nil stores, without panicking or issuing database writes.
func TestAuthorityAudit844RejectsInvalidWriteBoundaries(t *testing.T) {
	healthy := openTempStore(t)
	defer healthy.Close()
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	cases := []struct {
		name  string
		store *Store
		ctx   context.Context
	}{
		{"nil-store", nil, context.Background()},
		{"uninitialized-store", &Store{}, context.Background()},
		{"nil-context", healthy, nil},
		{"cancelled-context", healthy, cancelled},
	}
	owner := common.HexToAddress("0x0000000000000000000000000000000000000001")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checks := []struct {
				name string
				run  func() error
			}{
				{"disable-token", func() error { return tc.store.DisableTokenWithAudit(tc.ctx, "token", "admin") }},
				{"disable-campaign", func() error { return tc.store.DisableCampaignWithAudit(tc.ctx, "campaign", "admin") }},
				{"disable-owner-campaign", func() error { return tc.store.DisableOwnerCampaignWithAudit(tc.ctx, owner, "campaign", "admin") }},
				{"update-owner-campaign", func() error {
					_, err := tc.store.UpdateOwnerCampaignWithAudit(tc.ctx, owner, domain.Campaign{}, "admin")
					return err
				}},
				{"create-owner-campaign", func() error {
					_, err := tc.store.CreateOwnerCampaignWithAudit(tc.ctx, owner, domain.Campaign{}, "admin")
					return err
				}},
				{"create-invitation", func() error {
					_, err := tc.store.CreateInvitationCodeWithAudit(tc.ctx, domain.InvitationCode{}, "admin")
					return err
				}},
			}
			for _, check := range checks {
				t.Run(check.name, func(t *testing.T) {
					if err := check.run(); err == nil {
						t.Fatal("invalid audit write boundary accepted")
					}
				})
			}
		})
	}
}
