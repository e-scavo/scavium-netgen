package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestOwnerCampaign4104IdenticalUpdateReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4104", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4104", Name: "before", TokenID: "token4104", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	c.Name = "after"
	first, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatalf("identical retry: %v", err)
	}
	if !second.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("retry changed timestamp: %v -> %v", first.UpdatedAt, second.UpdatedAt)
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("update audits=%d err=%v", n, err)
	}
	intruder := common.HexToAddress("0x1111000000000000000000000000000000001111")
	if _, err = s.UpdateOwnerCampaignWithAudit(ctx, intruder, c, "intruder"); err == nil {
		t.Fatal("intruder replay authorized")
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit after unauthorized replay=%d err=%v", n, err)
	}
}

// Iter4105: a genuinely changed request must still be audited, while its replay
// must not generate another audit or rewrite the persisted update timestamp.
func TestOwnerCampaign4105DistinctUpdatesAndReplays(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4105", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4105", Name: "initial", TokenID: "token4105", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	for index, name := range []string{"revision-one", "revision-two"} {
		c.Name = name
		first, e := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "owner")
		if e != nil {
			t.Fatal(e)
		}
		replay, e := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "owner")
		if e != nil {
			t.Fatal(e)
		}
		if !first.UpdatedAt.Equal(replay.UpdatedAt) {
			t.Fatalf("revision %d replay changed timestamp", index)
		}
		var audits int
		if e = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&audits); e != nil || audits != index+1 {
			t.Fatalf("revision %d audits=%d err=%v", index, audits, e)
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = s.UpdateOwnerCampaignWithAudit(canceled, owner, c, "owner"); err != context.Canceled {
		t.Fatalf("canceled replay: %v", err)
	}
}
