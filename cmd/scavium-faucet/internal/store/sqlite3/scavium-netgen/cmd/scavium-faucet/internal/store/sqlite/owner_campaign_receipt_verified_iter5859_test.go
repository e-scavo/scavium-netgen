package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A previously successful ordinary enable operation must not masquerade as a
// current authorization after the token acquires independently verified status.
func TestIter5859OwnerKeyedReplayRejectsLaterVerifiedAuthority(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000005859")
	for _, op := range []string{"create", "update"} {
		t.Run(op, func(t *testing.T) {
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "verified5859.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			_, err = s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5859", Symbol: "V", Name: "Verified later", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005851"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
			if err != nil {
				t.Fatal(err)
			}
			campaign := domain.Campaign{ID: "campaign5859", Name: "Original", TokenID: "token5859", Scope: domain.CampaignScopePublic, Enabled: true}
			var expected string
			if op == "update" {
				current, err := s.CreateOwnerCampaignWithAudit(ctx, owner, campaign, "owner")
				if err != nil {
					t.Fatal(err)
				}
				expected = formatTime(current.UpdatedAt)
				campaign.Name = "Updated"
			}
			replay := func() (domain.Campaign, error) {
				if op == "create" {
					return s.CreateOwnerCampaignWithAuditKey(ctx, owner, campaign, "owner", "key5859")
				}
				return s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, campaign, "owner", expected, "key5859")
			}
			created, err := replay()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := replay(); err != nil {
				t.Fatalf("immediate replay: %v", err)
			}
			// This is an administrative/registry transition, not a new ordinary
			// campaign mutation. It leaves enabled and updated_at unchanged.
			now := formatTime(time.Now().UTC())
			_, err = s.db.ExecContext(ctx, `INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, "reg5859", "token5859", "V", "Verified later", "erc20", "0x0000000000000000000000000000000000005851", 18, "1", "100", owner.Hex(), "pending", "verified_owner_onchain", "proof5859", now, now)
			if err != nil {
				t.Fatal(err)
			}
			// Pending verification does not revoke the already committed
			// ordinary receipt. The approved transition is the relevant fence.
			if _, err := replay(); err != nil {
				t.Fatalf("pending verification incorrectly blocked replay: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE token_registrations SET status='approved' WHERE id='reg5859'`); err != nil {
				t.Fatal(err)
			}
			if _, err := replay(); !errors.Is(err, ErrCampaignVersionConflict) {
				t.Fatalf("verified-token ordinary %s replay accepted: %v", op, err)
			}
			var after domain.Campaign
			after, err = s.GetCampaign(ctx, campaign.ID)
			if err != nil || after.ID != created.ID || !after.UpdatedAt.Equal(created.UpdatedAt) {
				t.Fatalf("unexpected campaign mutation: %+v %v", after, err)
			}
			var audits, receipts int
			action := "campaign_create"
			if op == "update" {
				action = "campaign_update"
			}
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action=?`, campaign.ID, action).Scan(&audits); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM owner_campaign_request_results WHERE owner_address=? AND request_key=?`, owner.Hex(), "key5859").Scan(&receipts); err != nil {
				t.Fatal(err)
			}
			if audits != 1 || receipts != 1 {
				t.Fatalf("replay changed audit/receipt counts: %d %d", audits, receipts)
			}
		})
	}
}
