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

// A historical receipt is not a fresh authorization to return a success body
// after an unversioned legacy or administrative write changes campaign data.
// This tests intentionally malformed legacy changes WITHOUT updating updated_at.
func TestIter5848OwnerCampaignReceiptsRejectUnversionedStateDrift(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000005848")
	for _, op := range []string{"create", "update"} {
		for _, drift := range []string{"name", "enabled", "token", "budget", "scope"} {
			t.Run(op+"/"+drift, func(t *testing.T) {
				s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "state5848.db"))
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				for _, tkn := range []struct{ id, address string }{
					{"token5848a", "0x0000000000000000000000000000000000005841"},
					{"token5848b", "0x0000000000000000000000000000000000005842"},
				} {
					_, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
						ID: tkn.id, Symbol: "S", Name: tkn.id, Type: domain.TokenTypeERC20,
						Address: common.HexToAddress(tkn.address), Decimals: 18,
						AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100),
						Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
					if err != nil {
						t.Fatal(err)
					}
				}
				c := domain.Campaign{ID: "campaign5848", Name: "Initial", TokenID: "token5848a", Scope: "public", BudgetWei: big.NewInt(10), Enabled: true}
				key := op + "-key5848"
				var saved domain.Campaign
				var previousVersion string
				if op == "create" {
					saved, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, owner.Hex(), key)
				} else {
					first, e := s.CreateOwnerCampaignWithAudit(ctx, owner, c, owner.Hex())
					if e != nil {
						t.Fatal(e)
					}
					previousVersion = formatTime(first.UpdatedAt)
					c.Name = "Updated"
					saved, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, owner.Hex(), previousVersion, key)
				}
				if err != nil {
					t.Fatal(err)
				}
				replay := func() (domain.Campaign, error) {
					if op == "create" {
						return s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, owner.Hex(), key)
					}
					return s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, owner.Hex(), previousVersion, key)
				}
				if _, err := replay(); err != nil {
					t.Fatalf("immediate replay rejected: %v", err)
				}
				var statement string
				switch drift {
				case "name":
					statement = `UPDATE campaigns SET name='later5848' WHERE id='campaign5848'`
				case "enabled":
					statement = `UPDATE campaigns SET enabled=0 WHERE id='campaign5848'`
				case "token":
					statement = `UPDATE campaigns SET token_id='token5848b' WHERE id='campaign5848'`
				case "budget":
					statement = `UPDATE campaigns SET budget_wei='13' WHERE id='campaign5848'`
				case "scope":
					statement = `UPDATE campaigns SET scope='allowlist' WHERE id='campaign5848'`
				}
				if _, err := s.db.ExecContext(ctx, statement); err != nil {
					t.Fatal(err)
				}
				got, err := s.GetCampaign(ctx, c.ID)
				if err != nil {
					t.Fatal(err)
				}
				if !got.UpdatedAt.Equal(saved.UpdatedAt) {
					t.Fatalf("fixture modified version; this must represent an unversioned legacy write: %v vs %v", got.UpdatedAt, saved.UpdatedAt)
				}
				if _, err := replay(); !errors.Is(err, ErrCampaignVersionConflict) {
					t.Fatalf("unversioned %s drift accepted with old %s receipt: %v", drift, op, err)
				}
				var audits int
				action := "campaign_create"
				if op == "update" {
					action = "campaign_update"
				}
				if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action=?`, c.ID, action).Scan(&audits); err != nil {
					t.Fatal(err)
				}
				if audits != 1 {
					t.Fatalf("receipt replay caused %d %s audits", audits, action)
				}
				var receipts int
				if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE owner_address=? AND request_key=?`, owner.Hex(), key).Scan(&receipts); err != nil {
					t.Fatal(err)
				}
				if receipts != 1 {
					t.Fatalf("receipt count=%d", receipts)
				}
			})
		}
	}
}
