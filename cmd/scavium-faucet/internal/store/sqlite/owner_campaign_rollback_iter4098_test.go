package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A rejected audit must roll back owner campaign creation, update and disable.
// A retry after removing the audit fault must commit exactly one audit record.
func TestOwnerCampaign4098AuditRollbackRetry(t *testing.T) {
	for _, action := range []string{"campaign_create", "campaign_update", "campaign_disable"} {
		t.Run(action, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
			now := formatTime(time.Now().UTC())
			_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4098", "TOK", "Token", owner.Hex(), now, now)
			if err != nil {
				t.Fatal(err)
			}
			c := domain.Campaign{ID: "campaign4098", Name: "before", TokenID: "token4098", Scope: domain.CampaignScopePublic, Enabled: true}
			if action != "campaign_create" {
				if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
					t.Fatal(err)
				}
			}
			if action == "campaign_update" {
				c.Name = "after"
			}
			_, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_owner_audit_4098 BEFORE INSERT ON admin_audit_logs WHEN NEW.action = '`+action+`' BEGIN SELECT RAISE(ABORT, 'audit rejected'); END`)
			if err != nil {
				t.Fatal(err)
			}
			attempt := func() error {
				switch action {
				case "campaign_create":
					_, e := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
					return e
				case "campaign_update":
					_, e := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "owner")
					return e
				default:
					return s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "owner")
				}
			}
			if err = attempt(); err == nil {
				t.Fatal("mutation committed without audit")
			}
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE id=?`, c.ID).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if action == "campaign_create" {
				if count != 0 {
					t.Fatal("creation survived rollback")
				}
			} else {
				got, e := s.GetCampaign(ctx, c.ID)
				if e != nil || got.Name != "before" || !got.Enabled {
					t.Fatalf("mutation survived rollback: %+v %v", got, e)
				}
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER reject_owner_audit_4098`); err != nil {
				t.Fatal(err)
			}
			if err = attempt(); err != nil {
				t.Fatalf("retry: %v", err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action=?`, c.ID, action).Scan(&count); err != nil || count != 1 {
				t.Fatalf("audit count %d: %v", count, err)
			}
		})
	}
}
