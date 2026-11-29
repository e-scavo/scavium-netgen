package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwner4471DirectKeyBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000004471")
	campaign := domain.Campaign{ID: "owner4471", Name: "Owner", TokenID: "token4471", Scope: domain.CampaignScopePublic}
	for _, key := range []string{"", " key4471", "key4471 ", "key,4471", "key\n4471", "key\x7f4471", strings.Repeat("a", 129)} {
		if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, campaign, "operator", key); err == nil {
			t.Fatalf("create accepted %q", key)
		}
		if _, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, campaign, "operator", "2026-01-01T00:00:00Z", key); err == nil {
			t.Fatalf("update accepted %q", key)
		}
		if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, "owner4471", "operator", key); err == nil {
			t.Fatalf("disable accepted %q", key)
		}
	}
	for _, query := range []string{`SELECT COUNT(*) FROM campaigns WHERE id='owner4471'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='owner4471'`} {
		var n int
		if err := s.db.QueryRowContext(ctx, query).Scan(&n); err != nil || n != 0 {
			t.Fatalf("effects %s count=%d err=%v", query, n, err)
		}
	}
}
