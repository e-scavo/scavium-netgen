package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A missing campaign or a campaign owned by somebody else must not leak a
// raw sql.ErrNoRows through either owner update path.
func TestOwnerCampaign4126MissingAndForeignReturnNotFound(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	c := domain.Campaign{ID: "missing4126", Name: "update", TokenID: "token4126", Scope: domain.CampaignScopePublic, Enabled: true}
	for _, tc := range []struct {
		name   string
		update func() (domain.Campaign, error)
	}{
		{"legacy", func() (domain.Campaign, error) { return s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "owner") }},
		{"cas", func() (domain.Campaign, error) {
			return s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", "2026-11-28T00:00:00Z")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.update()
			if !errors.Is(err, ErrNotFound) {
				t.Fatalf("want ErrNotFound, got %v", err)
			}
		})
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("audits=%d err=%v", count, err)
	}
}
