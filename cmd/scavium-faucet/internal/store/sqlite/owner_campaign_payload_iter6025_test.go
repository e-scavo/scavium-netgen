package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A forged row and a forged JSON response may agree with each other while
// disagreeing with the request fingerprint and original immutable audit.
func ownerCampaignSeed6025(t *testing.T, s *Store, tag string) (common.Address, domain.Campaign) {
	t.Helper()
	owner := common.HexToAddress("0x0000000000000000000000000000000000006025")
	token := domain.FaucetTokenCatalogEntry{
		ID: "token" + tag, Symbol: "SC", Name: "Token", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x0000000000000000000000000000000000006026"),
		Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration",
	}
	if _, err := s.CreateFaucetToken(context.Background(), token); err != nil {
		t.Fatal(err)
	}
	return owner, domain.Campaign{ID: "campaign" + tag, Name: "Original", TokenID: token.ID, Scope: domain.CampaignScopePublic, Enabled: true, BudgetWei: big.NewInt(42)}
}

func ownerCampaignForgeReceipt6025(t *testing.T, s *Store, key, campaignID, name string) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET name=? WHERE id=?`, name, campaignID); err != nil {
		t.Fatal(err)
	}
	var result string
	if err := s.db.QueryRowContext(ctx, `SELECT result_json FROM owner_campaign_request_results WHERE request_key=?`, key).Scan(&result); err != nil {
		t.Fatal(err)
	}
	var campaign domain.Campaign
	if err := json.Unmarshal([]byte(result), &campaign); err != nil {
		t.Fatal(err)
	}
	campaign.Name = name
	edited, err := json.Marshal(campaign)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET result_json=? WHERE request_key=?`, string(edited), key); err != nil {
		t.Fatal(err)
	}
}

func TestOwnerCampaign6025CreateReplayRejectsRequestPayloadDrift(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner, original := ownerCampaignSeed6025(t, s, "6025")
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, original, "operator", "create6025"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, original, "operator", "create6025"); err != nil {
		t.Fatalf("baseline replay: %v", err)
	}
	ownerCampaignForgeReceipt6025(t, s, "create6025", original.ID, "Silently changed")
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, original, "operator", "create6025"); !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("created payload drift should be stale: %v", err)
	}
}

func TestOwnerCampaign6026UpdateReplayRejectsRequestPayloadDrift(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner, original := ownerCampaignSeed6025(t, s, "6026")
	first, err := s.CreateOwnerCampaignWithAudit(ctx, owner, original, "operator")
	if err != nil {
		t.Fatal(err)
	}
	update := original
	update.Name = "Requested update"
	expected := formatTime(first.UpdatedAt)
	if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, update, "operator", expected, "update6026"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, update, "operator", expected, "update6026"); err != nil {
		t.Fatalf("baseline replay: %v", err)
	}
	ownerCampaignForgeReceipt6025(t, s, "update6026", original.ID, "Silently changed")
	if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, update, "operator", expected, "update6026"); !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("updated payload drift should be stale: %v", err)
	}
}

func TestOwnerCampaign6028CreateReplayRejectsForgedCreationLineage(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner, original := ownerCampaignSeed6025(t, s, "6028")
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, original, "operator", "create6028"); err != nil {
		t.Fatal(err)
	}
	var result string
	if err := s.db.QueryRowContext(ctx, `SELECT result_json FROM owner_campaign_request_results WHERE request_key='create6028'`).Scan(&result); err != nil {
		t.Fatal(err)
	}
	var persisted domain.Campaign
	if err := json.Unmarshal([]byte(result), &persisted); err != nil {
		t.Fatal(err)
	}
	backdated := persisted.CreatedAt.Add(-24 * time.Hour)
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET created_at=? WHERE id=?`, formatTime(backdated), original.ID); err != nil {
		t.Fatal(err)
	}
	persisted.CreatedAt = backdated
	modified, err := json.Marshal(persisted)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET result_json=? WHERE request_key='create6028'`, string(modified)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, original, "operator", "create6028"); !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("forged creation lineage should be stale: %v", err)
	}
}

func TestOwnerCampaign6031UpdateReplayRejectsImpossibleChronology(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner, original := ownerCampaignSeed6025(t, s, "6031")
	first, err := s.CreateOwnerCampaignWithAudit(ctx, owner, original, "operator")
	if err != nil {
		t.Fatal(err)
	}
	update := original
	update.Name = "Requested"
	expected := formatTime(first.UpdatedAt)
	if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, update, "operator", expected, "update6031"); err != nil {
		t.Fatal(err)
	}
	var result string
	if err := s.db.QueryRowContext(ctx, `SELECT result_json FROM owner_campaign_request_results WHERE request_key='update6031'`).Scan(&result); err != nil {
		t.Fatal(err)
	}
	var persisted domain.Campaign
	if err := json.Unmarshal([]byte(result), &persisted); err != nil {
		t.Fatal(err)
	}
	future := persisted.UpdatedAt.Add(time.Hour)
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET created_at=? WHERE id=?`, formatTime(future), original.ID); err != nil {
		t.Fatal(err)
	}
	persisted.CreatedAt = future
	modified, err := json.Marshal(persisted)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET result_json=? WHERE request_key='update6031'`, string(modified)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, update, "operator", expected, "update6031"); err == nil {
		t.Fatal("existing scanCampaign lifecycle guard accepted impossible chronology")
	}
}

// The request/result equality covers every owner-controlled business field,
// not only the campaign name used by the initial RED reproduction.
func TestOwnerCampaign6034CreateReceiptBindsScopeBudgetEnabledAndSchedule(t *testing.T) {
	edits := []struct {
		name   string
		column string
		value  any
		mutate func(*domain.Campaign)
	}{
		{"scope", "scope", "invite", func(c *domain.Campaign) { c.Scope = domain.CampaignScopeInvite }},
		{"budget", "budget_wei", "12345", func(c *domain.Campaign) { c.BudgetWei = big.NewInt(12345) }},
		{"enabled", "enabled", 0, func(c *domain.Campaign) { c.Enabled = false }},
		{"start", "starts_at", "2026-01-01T00:00:00Z", func(c *domain.Campaign) { x, _ := parseTime("2026-01-01T00:00:00Z"); c.StartsAt = &x }},
	}
	for _, edit := range edits {
		t.Run(edit.name, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			owner, requested := ownerCampaignSeed6025(t, s, "6034")
			if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, requested, "operator", "create6034"); err != nil {
				t.Fatal(err)
			}
			var body string
			if err := s.db.QueryRowContext(ctx, `SELECT result_json FROM owner_campaign_request_results WHERE request_key='create6034'`).Scan(&body); err != nil {
				t.Fatal(err)
			}
			var forged domain.Campaign
			if err := json.Unmarshal([]byte(body), &forged); err != nil {
				t.Fatal(err)
			}
			edit.mutate(&forged)
			if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET `+edit.column+`=? WHERE id=?`, edit.value, requested.ID); err != nil {
				t.Fatal(err)
			}
			changed, err := json.Marshal(forged)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET result_json=? WHERE request_key='create6034'`, string(changed)); err != nil {
				t.Fatal(err)
			}
			if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, requested, "operator", "create6034"); !errors.Is(err, ErrCampaignVersionConflict) {
				t.Fatalf("forged %s accepted: %v", edit.name, err)
			}
		})
	}
}
