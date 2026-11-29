package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A clock rollback must not let a subsequent commit reuse an old CAS version.
func TestOwnerCampaign4124CASVersionMonotonicUnderClockRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4124", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4124", Name: "original", TokenID: "token4124", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	future := formatTime(time.Now().UTC().Add(2 * time.Hour))
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, future, c.ID); err != nil {
		t.Fatal(err)
	}
	c.Name = "revision-a"
	first, err := s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", future)
	if err != nil {
		t.Fatal(err)
	}
	previous, err := parseTime(future)
	if err != nil {
		t.Fatal(err)
	}
	if !first.UpdatedAt.After(previous) {
		t.Fatalf("version reused or moved backwards: previous=%s current=%s", future, formatTime(first.UpdatedAt))
	}
	c.Name = "revision-b"
	if _, err = s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", future); !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("stale version: %v", err)
	}
	if _, err = s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", formatTime(first.UpdatedAt)); err != nil {
		t.Fatal(err)
	}
	var audits int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&audits); err != nil || audits != 2 {
		t.Fatalf("audits=%d err=%v", audits, err)
	}
}
