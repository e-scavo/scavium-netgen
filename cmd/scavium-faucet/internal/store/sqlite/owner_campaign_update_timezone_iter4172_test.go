package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4172UpdateKeyEquivalentTimezones(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4172", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4172", Name: "original", TokenID: "token4172", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	version := formatTime(created.UpdatedAt)
	end := time.Now().UTC().Add(4 * time.Hour).Truncate(time.Second)
	c.Name = "changed"
	c.EndsAt = &end
	first, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", version, "key4172")
	if err != nil {
		t.Fatal(err)
	}
	other := end.In(time.FixedZone("offset", 3*3600))
	c.EndsAt = &other
	parsedVersion, parseErr := parseTime(version)
	if parseErr != nil {
		t.Fatal(parseErr)
	}
	alternateVersion := parsedVersion.In(time.FixedZone("other-offset", -5*3600)).Format(time.RFC3339Nano)
	replay, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", alternateVersion, "key4172")
	if err != nil {
		t.Fatalf("equivalent timezone replay: %v", err)
	}
	if !replay.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatal("replay changed version")
	}
	changed := end.Add(time.Second)
	c.EndsAt = &changed
	if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", version, "key4172"); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("different instant: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audits %d %v", count, err)
	}
}
