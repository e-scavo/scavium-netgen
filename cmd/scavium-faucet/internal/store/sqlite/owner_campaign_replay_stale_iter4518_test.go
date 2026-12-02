package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestOwnerCampaign4518KeyedUpdateReplayRejectsLaterMutation(t *testing.T) {
	for _, scenario := range []string{"edit", "disable", "token_revoked"} {
		t.Run(scenario, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
			now := formatTime(time.Now().UTC())
			if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4518", "TOK", "Token", owner.Hex(), now, now); err != nil {
				t.Fatal(err)
			}
			c := domain.Campaign{ID: "campaign4518", Name: "original", TokenID: "token4518", Scope: domain.CampaignScopePublic, Enabled: true}
			created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
			if err != nil {
				t.Fatal(err)
			}
			c.Name = "updated"
			updated, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", formatTime(created.UpdatedAt), "key4518")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", formatTime(created.UpdatedAt), "key4518"); err != nil {
				t.Fatalf("immediate replay: %v", err)
			}
			switch scenario {
			case "edit":
				if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET name='later',updated_at=? WHERE id=?`, formatTime(updated.UpdatedAt.Add(time.Nanosecond)), c.ID); err != nil {
					t.Fatal(err)
				}
			case "disable":
				if err := s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "owner"); err != nil {
					t.Fatal(err)
				}
			case "token_revoked":
				// 5509: normal disable is prohibited with active owner campaigns.
				// Simulate an inactive token without bypassing the production guard.
				if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id=?`, "token4518"); err != nil {
					t.Fatal(err)
				}
			}
			_, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", formatTime(created.UpdatedAt), "key4518")
			if !errors.Is(err, ErrCampaignVersionConflict) {
				t.Fatalf("stale replay accepted: %v", err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&count); err != nil || count != 1 {
				t.Fatalf("audit count=%d err=%v", count, err)
			}
		})
	}
}
