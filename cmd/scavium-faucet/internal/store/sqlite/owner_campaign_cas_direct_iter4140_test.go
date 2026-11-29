package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4140DirectCASWhitespaceAndCancel(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4140", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4140", Name: "original", TokenID: "token4140", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	c.Name = "changed"
	if _, err = s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", strings.Repeat(" ", 5)); err == nil {
		t.Fatal("blank CAS accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = s.UpdateOwnerCampaignWithAuditCAS(canceled, owner, c, "owner", formatTime(created.UpdatedAt)); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	updated, err := s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", " \t"+formatTime(created.UpdatedAt)+"\n")
	if err != nil {
		t.Fatalf("padded CAS: %v", err)
	}
	if updated.Name != "changed" {
		t.Fatal(updated.Name)
	}
	var audits int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("audits=%d err=%v", audits, err)
	}
}
