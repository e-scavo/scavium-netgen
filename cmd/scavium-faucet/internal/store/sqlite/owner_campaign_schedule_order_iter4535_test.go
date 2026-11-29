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

func TestOwnerCampaign4535InvalidScheduleBeforeMissingCASRow(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001234")
	now := time.Now().UTC()
	end := now.Add(-time.Hour)
	start := now.Add(time.Hour)
	c := domain.Campaign{ID: "missing4535", Name: "invalid", TokenID: "missing-token", Scope: domain.CampaignScopePublic, Enabled: true, StartsAt: &start, EndsAt: &end}
	ctx := context.Background()
	for _, keyed := range []bool{false, true} {
		var err error
		if keyed {
			_, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", now.Format(time.RFC3339Nano), "key4535")
		} else {
			_, err = s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", now.Format(time.RFC3339Nano))
		}
		if err == nil || !strings.Contains(err.Error(), "schedule") {
			t.Fatalf("keyed=%v invalid schedule error: %v", keyed, err)
		}
	}
	c.StartsAt = nil
	c.EndsAt = nil
	_, err := s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", now.Format(time.RFC3339Nano))
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("valid missing campaign should be not found: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM owner_campaign_request_results WHERE request_key='key4535'").Scan(&count); err != nil || count != 0 {
		t.Fatalf("receipt on rejection: %d %v", count, err)
	}
}
