package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4162CreateReplayAfterScheduleExpiration(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4162", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	expires := time.Now().UTC().Add(2 * time.Hour)
	campaign := domain.Campaign{ID: "campaign4162", Name: "expiring", TokenID: "token4162", Scope: domain.CampaignScopePublic, Enabled: true, EndsAt: &expires}
	first, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, campaign, "owner", "key4162")
	if err != nil {
		t.Fatal(err)
	}
	// The request was valid when committed, but its schedule has since elapsed.
	past := formatTime(time.Now().UTC().Add(-time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET created_at=? WHERE request_key=?`, past, "key4162"); err != nil {
		t.Fatal(err)
	}
	// Replay must not evaluate current schedule against a previously committed result.
	expired := time.Now().UTC().Add(-time.Hour)
	campaign.EndsAt = &expired
	// A changed request is still a conflict rather than a replay.
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, campaign, "owner", "key4162"); err != ErrCampaignRequestKeyConflict {
		t.Fatalf("changed payload: %v", err)
	}
	campaign.EndsAt = &expires
	again, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, campaign, "owner", "key4162")
	if err != nil {
		t.Fatal(err)
	}
	if !again.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("replay changed creation time")
	}
}
