package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4170CreateKeyEquivalentTimezones(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4170", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	end := time.Now().UTC().Add(4 * time.Hour).Truncate(time.Second)
	c := domain.Campaign{ID: "campaign4170", Name: "timezone", TokenID: "token4170", Scope: domain.CampaignScopePublic, Enabled: true, EndsAt: &end}
	first, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4170")
	if err != nil {
		t.Fatal(err)
	}
	otherZone := end.In(time.FixedZone("offset", 3*3600))
	c.EndsAt = &otherZone
	again, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4170")
	if err != nil {
		t.Fatalf("equivalent instant must replay: %v", err)
	}
	if !again.CreatedAt.Equal(first.CreatedAt) {
		t.Fatal("replay changed creation time")
	}
	different := end.Add(time.Second)
	c.EndsAt = &different
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4170"); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("changed instant: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_create'`, c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit count %d %v", count, err)
	}
}
