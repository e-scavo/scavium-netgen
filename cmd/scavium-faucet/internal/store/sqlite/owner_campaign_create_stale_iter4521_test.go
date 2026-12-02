package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestOwnerCampaign4521CreateReplayRejectsLaterAuthorityOrState(t *testing.T) {
	for _, scenario := range []string{"edit", "disable", "token_revoked", "reactivated_then_disabled"} {
		t.Run(scenario, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
			now := formatTime(time.Now().UTC())
			if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4521", "TOK", "Token", owner.Hex(), now, now); err != nil {
				t.Fatal(err)
			}
			c := domain.Campaign{ID: "campaign4521", Name: "original", TokenID: "token4521", Scope: domain.CampaignScopePublic, Enabled: true}
			first, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4521")
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4521"); err != nil {
				t.Fatalf("immediate replay: %v", err)
			}
			switch scenario {
			case "edit":
				_, err = s.db.ExecContext(ctx, `UPDATE campaigns SET name='later',updated_at=? WHERE id=?`, formatTime(first.UpdatedAt.Add(time.Nanosecond)), c.ID)
			case "disable":
				err = s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "owner")
			case "token_revoked":
				// 5509: normal disable is prohibited while owner campaigns are active.
				// Simulate token deactivation directly to exercise stale-replay authority.
				_, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id=?`, "token4521")
			case "reactivated_then_disabled":
				_, err = s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=0,updated_at=? WHERE id=?`, formatTime(first.UpdatedAt.Add(2*time.Nanosecond)), c.ID)
			}
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4521")
			if !errors.Is(err, ErrCampaignVersionConflict) {
				t.Fatalf("stale create replay: %v", err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_create'`, c.ID).Scan(&n); err != nil || n != 1 {
				t.Fatalf("audit n=%d err=%v", n, err)
			}
		})
	}
}
