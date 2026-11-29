package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4515FutureVersionCASAndKey(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		s := openTempStore(t)
		ctx := context.Background()
		owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
		now := formatTime(time.Now().UTC())
		if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4515", "TOK", "Token", owner.Hex(), now, now); err != nil {
			t.Fatal(err)
		}
		c := domain.Campaign{ID: "campaign4515", Name: "original", TokenID: "token4515", Scope: domain.CampaignScopePublic, Enabled: true}
		if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
			t.Fatal(err)
		}
		future := formatTime(time.Now().UTC().Add(120 * time.Hour))
		if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, future, c.ID); err != nil {
			t.Fatal(err)
		}
		c.Name = "revision"
		var updated domain.Campaign
		var err error
		if keyed {
			updated, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", future, "owner4515")
		} else {
			updated, err = s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", future)
		}
		if err != nil {
			t.Fatal(err)
		}
		old, _ := parseTime(future)
		if !updated.UpdatedAt.After(old) {
			t.Fatalf("version regressed: %s <= %s", updated.UpdatedAt, old)
		}
		if keyed {
			replay, e := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", future, "owner4515")
			if e != nil || !replay.UpdatedAt.Equal(updated.UpdatedAt) {
				t.Fatalf("key replay: %s %v", replay.UpdatedAt, e)
			}
		} else if _, e := s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", future); !errors.Is(e, ErrCampaignVersionConflict) {
			t.Fatalf("stale CAS accepted: %v", e)
		}
		var audits int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&audits); err != nil || audits != 1 {
			t.Fatalf("audits %d %v", audits, err)
		}
		s.Close()
	}
}
