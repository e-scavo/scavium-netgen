package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign985RejectsInvalidScheduleBeforeSQL(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001234")
	now := time.Now().UTC()
	cases := []struct {
		name       string
		start, end time.Time
		enabled    bool
		invalid    bool
	}{
		{"equal", now, now, false, true},
		{"reversed", now.Add(time.Hour), now, false, true},
		{"expired_enabled", now.Add(-2 * time.Hour), now.Add(-time.Hour), true, true},
		{"expired_disabled", now.Add(-2 * time.Hour), now.Add(-time.Hour), false, false},
		{"future", now.Add(time.Hour), now.Add(2 * time.Hour), true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := domain.Campaign{ID: "nonexistent", Name: "test", TokenID: "nonexistent-token", Enabled: tc.enabled, Scope: domain.CampaignScopePublic, StartsAt: &tc.start, EndsAt: &tc.end}
			_, e1 := s.CreateOwnerCampaignWithAudit(context.Background(), owner, c, "admin")
			_, e2 := s.UpdateOwnerCampaignWithAudit(context.Background(), owner, c, "admin")
			for _, err := range []error{e1, e2} {
				if err == nil {
					t.Fatal("unexpected success")
				}
				schedule := strings.Contains(err.Error(), "schedule") || strings.Contains(err.Error(), "expired")
				if schedule != tc.invalid {
					t.Fatalf("unexpected schedule rejection: %v", err)
				}
			}
		})
	}
}
