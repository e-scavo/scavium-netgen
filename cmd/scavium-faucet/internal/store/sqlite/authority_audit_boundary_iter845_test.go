package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Every privileged write entrypoint must reject unusable store/context before SQL.
func TestAuthorityAudit845RejectsRemainingInvalidWriteBoundaries(t *testing.T) {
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
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := []struct {
				name string
				run  func() error
			}{
				{"allowlist", func() error {
					return tc.store.AddCampaignAllowlistEntryWithAudit(tc.ctx, domain.CampaignAllowlistEntry{CampaignID: "campaign", Address: common.HexToAddress("0x0000000000000000000000000000000000000001")}, "admin")
				}},
				{"blocklist-add", func() error {
					return tc.store.AdminBlocklistAddWithAudit(tc.ctx, abuse.KeyTypeIP, "1.2.3.4", "reason", "admin")
				}},
				{"blocklist-remove", func() error {
					return tc.store.AdminBlocklistRemoveWithAudit(tc.ctx, abuse.KeyTypeIP, "1.2.3.4", "admin")
				}},
				{"policy-set", func() error {
					return tc.store.SetRuntimePolicyWithAudit(tc.ctx, domain.RuntimePolicy{}, "admin", func(domain.RuntimePolicy) string { return "previous" })
				}},
				{"policy-clear", func() error {
					return tc.store.ClearRuntimePolicyWithAudit(tc.ctx, "admin", func(domain.RuntimePolicy) string { return "previous" })
				}},
				{"claim-retry", func() error { _, err := tc.store.AdminRetryClaimWithAudit(tc.ctx, "claim", "admin"); return err }},
				{"claim-cancel", func() error { _, err := tc.store.AdminCancelClaimWithAudit(tc.ctx, "claim", "admin"); return err }},
			}
			for _, call := range calls {
				t.Run(call.name, func(t *testing.T) {
					if err := call.run(); err == nil {
						t.Fatal("invalid administrative boundary accepted")
					}
				})
			}
		})
	}
}
