package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4516DisableFutureVersionAndAudit(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		s := openTempStore(t)
		ctx := context.Background()
		owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
		now := formatTime(time.Now().UTC())
		if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4516", "TOK", "Token", owner.Hex(), now, now); err != nil {
			t.Fatal(err)
		}
		c := domain.Campaign{ID: "campaign4516", Name: "original", TokenID: "token4516", Scope: domain.CampaignScopePublic, Enabled: true}
		if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
			t.Fatal(err)
		}
		future := formatTime(time.Now().UTC().Add(144 * time.Hour))
		if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, future, c.ID); err != nil {
			t.Fatal(err)
		}
		var err error
		if keyed {
			err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "owner-disable4516")
		} else {
			err = s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "owner")
		}
		if err != nil {
			t.Fatal(err)
		}
		var version string
		var enabled int
		if err := s.db.QueryRowContext(ctx, `SELECT updated_at,enabled FROM campaigns WHERE id=?`, c.ID).Scan(&version, &enabled); err != nil {
			t.Fatal(err)
		}
		old, _ := parseTime(future)
		updated, e := parseTime(version)
		if e != nil || enabled != 0 || !updated.After(old) {
			t.Fatalf("disable regressed: %s enabled=%d err=%v", version, enabled, e)
		}
		if keyed {
			if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "owner-disable4516"); err != nil {
				t.Fatalf("replay %v", err)
			}
		}
		var audits int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable' AND created_at=?`, c.ID, version).Scan(&audits); err != nil || audits != 1 {
			t.Fatalf("audits %d %v", audits, err)
		}
		s.Close()
	}
}
