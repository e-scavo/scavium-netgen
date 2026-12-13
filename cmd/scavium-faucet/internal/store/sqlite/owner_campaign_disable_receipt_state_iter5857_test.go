package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A durable disable receipt cannot certify a prior state after an unversioned
// legacy edit. The timestamp and disabled bit alone are not a full snapshot.
func TestIter5857OwnerDisableReceiptRejectsUnversionedDrift(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000005857")
	cases := map[string]string{
		"name":   `UPDATE campaigns SET name='later' WHERE id='campaign5857'`,
		"token":  `UPDATE campaigns SET token_id='token5857b' WHERE id='campaign5857'`,
		"scope":  `UPDATE campaigns SET scope='allowlist' WHERE id='campaign5857'`,
		"budget": `UPDATE campaigns SET budget_wei='13' WHERE id='campaign5857'`,
		"start":  `UPDATE campaigns SET starts_at='2030-01-01T00:00:00Z' WHERE id='campaign5857'`,
		"end":    `UPDATE campaigns SET ends_at='2031-01-01T00:00:00Z' WHERE id='campaign5857'`,
	}
	for field, query := range cases {
		t.Run(field, func(t *testing.T) {
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "disable5857.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			for _, token := range []struct{ id, address string }{{"token5857a", "0x0000000000000000000000000000000000005851"}, {"token5857b", "0x0000000000000000000000000000000000005852"}} {
				_, err = s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: token.id, Symbol: "S", Name: token.id, Type: domain.TokenTypeERC20, Address: common.HexToAddress(token.address), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
				if err != nil {
					t.Fatal(err)
				}
			}
			campaign := domain.Campaign{ID: "campaign5857", Name: "original", TokenID: "token5857a", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(10), Enabled: true}
			if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, campaign, "owner"); err != nil {
				t.Fatal(err)
			}
			key := "disable5857"
			if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, campaign.ID, "owner", key); err != nil {
				t.Fatal(err)
			}
			if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, campaign.ID, "owner", key); err != nil {
				t.Fatalf("immediate replay: %v", err)
			}
			var before string
			if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, campaign.ID).Scan(&before); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, query); err != nil {
				t.Fatal(err)
			}
			var after string
			if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, campaign.ID).Scan(&after); err != nil {
				t.Fatal(err)
			}
			if after != before {
				t.Fatalf("invalid fixture: version advanced from %q to %q", before, after)
			}
			if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, campaign.ID, "owner", key); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
				t.Fatalf("unversioned %s drift replay result=%v, want stale conflict", field, err)
			}
			var audits, receipts int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable'`, campaign.ID).Scan(&audits); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE owner_address=? AND request_key=?`, owner.Hex(), key).Scan(&receipts); err != nil {
				t.Fatal(err)
			}
			if audits != 1 || receipts != 1 {
				t.Fatalf("replay mutated ledger: audits=%d receipts=%d", audits, receipts)
			}
		})
	}
}
