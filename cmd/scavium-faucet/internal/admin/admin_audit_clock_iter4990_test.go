package admin

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// TestAdmin4990CreationAuditClock verifies that fallback creation and its audit
// share the committed entity version, even if the injected clock moves backwards.
// A second clock read used to make the audit appear older than its own entity.
func TestAdmin4990CreationAuditClock(t *testing.T) {
	ctx := context.Background()
	initial := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, action string
		run          func(*InMemoryAdminService) (string, time.Time, error)
	}{
		{"campaign", "campaign_create", func(s *InMemoryAdminService) (string, time.Time, error) {
			v, e := s.CreateCampaign(ctx, CampaignRequest{ID: "camp4990", Name: "Campaign", TokenID: "native", Scope: "public", BudgetWei: "100", Enabled: false}, "operator")
			return v.ID, v.UpdatedAt, e
		}},
		{"token", "token_create", func(s *InMemoryAdminService) (string, time.Time, error) {
			v, e := s.CreateToken(ctx, TokenRequest{ID: "token4990", Symbol: "TOK", Name: "Token", Type: "erc20", Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: false}, "operator")
			return v.ID, v.UpdatedAt, e
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewInMemoryAdminService()
			count := 0
			s.now = func() time.Time { count++; return initial.Add(-time.Duration(count) * time.Hour) }
			id, version, err := tc.run(s)
			if err != nil {
				t.Fatalf("creation: %v", err)
			}
			logs, err := s.RecentAuditLog(ctx, 10)
			if err != nil {
				t.Fatal(err)
			}
			if len(logs) != 1 || logs[0].Action != tc.action || logs[0].Target != id || logs[0].CreatedAt != version.Format(time.RFC3339) {
				t.Fatalf("audit does not match created entity: id=%q version=%v audit=%+v", id, version, logs)
			}
			if count != 1 {
				t.Fatalf("creation consulted clock %d times, want one", count)
			}
		})
	}
}

func TestAdmin4991AllowlistAuditClock(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	s.campaigns["camp4991"] = domain.Campaign{ID: "camp4991"}
	initial := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	count := 0
	s.now = func() time.Time { count++; return initial.Add(-time.Duration(count) * time.Hour) }
	addr := "0x1111111111111111111111111111111111111111"
	if err := s.AddAllowlistEntry(ctx, AllowlistAddRequest{CampaignID: "camp4991", Address: addr}, "operator"); err != nil {
		t.Fatal(err)
	}
	logs, err := s.RecentAuditLog(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 {
		t.Fatalf("audit count %d", len(logs))
	}
	if logs[0].CreatedAt != initial.Add(-time.Hour).Format(time.RFC3339) || count != 1 {
		t.Fatalf("clock count %d audit %+v", count, logs)
	}
}
