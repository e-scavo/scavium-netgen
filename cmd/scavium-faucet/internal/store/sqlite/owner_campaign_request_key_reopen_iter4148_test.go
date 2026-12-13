package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestOwnerCampaign4148RequestKeySurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owner.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err = s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4148", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4148", Name: "original", TokenID: "token4148", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	c.Name = "changed"
	expected := formatTime(created.UpdatedAt)
	first, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", expected, "request4148")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	replay, err := reopened.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", expected, "request4148")
	if err != nil {
		t.Fatal(err)
	}
	if !replay.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("version changed after reopen: %v vs %v", replay.UpdatedAt, first.UpdatedAt)
	}
	c.Name = "different"
	if _, err := reopened.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", expected, "request4148"); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("reused key: %v", err)
	}
	var n int
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_update' AND target=?`, c.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audits %d %v", n, err)
	}
}
