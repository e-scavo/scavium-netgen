package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4111StaleVersionRejectsWithoutAudit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4111", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4111", Name: "original", TokenID: "token4111", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	expected := formatTime(created.UpdatedAt)
	c.Name = "revision-a"
	first, err := s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", expected)
	if err != nil {
		t.Fatal(err)
	}
	if first.Name != "revision-a" {
		t.Fatal(first.Name)
	}
	c.Name = "revision-b"
	_, err = s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", expected)
	if !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("stale update: %v", err)
	}
	persisted, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Name != "revision-a" {
		t.Fatalf("lost update: %s", persisted.Name)
	}
	var audits int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("audits=%d err=%v", audits, err)
	}
	c.Name = "revision-b"
	_, err = s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", formatTime(first.UpdatedAt))
	if err != nil {
		t.Fatal(err)
	}
}

// Iter4119: a replay with an obsolete expected version must conflict even
// when the requested payload equals the current state (no-op shortcut).
func TestOwnerCampaign4119StaleIdenticalReplayStillConflicts(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4119", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4119", Name: "original", TokenID: "token4119", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	old := formatTime(created.UpdatedAt)
	c.Name = "revision"
	first, err := s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", old)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", old); !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("identical stale replay should conflict: %v", err)
	}
	replay, err := s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", formatTime(first.UpdatedAt))
	if err != nil {
		t.Fatal(err)
	}
	if !replay.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("fresh no-op replay changed version: %s vs %s", replay.UpdatedAt, first.UpdatedAt)
	}
	var audits int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("update audits=%d want 1", audits)
	}
}
