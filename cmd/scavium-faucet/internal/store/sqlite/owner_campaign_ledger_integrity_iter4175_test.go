package sqlite

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestOwnerCampaign4175RejectCorruptedReplayResults(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4175", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4175", Name: "original", TokenID: "token4175", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "create4175")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET result_json=? WHERE request_key=?`, `{"id":"other-campaign"}`, "create4175")
	if err != nil {
		t.Fatal(err)
	}
	// The new sealed result rejects damaged JSON before deserialization.
	if _, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "create4175"); !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("create replay corruption: %v", err)
	}
	c.Name = "updated"
	_, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", formatTime(created.UpdatedAt), "update4175")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET result_json=? WHERE request_key=?`, `{"id":"other-campaign"}`, "update4175")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", formatTime(created.UpdatedAt), "update4175"); !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("update replay corruption: %v", err)
	}
}
