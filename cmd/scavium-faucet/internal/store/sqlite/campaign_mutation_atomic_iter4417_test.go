package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A failed audit or receipt insert must never leave a state transition without its ledger.
func TestCampaign4417KeyedMutationAuditFailureRollsBack(t *testing.T) {
	for _, op := range []string{"update", "disable"} {
		t.Run(op, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC()
			c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "atomic-4417", Name: "Before", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_audit_4417 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='campaign_`+op+`' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`); err != nil {
				t.Fatal(err)
			}
			c.Name = "After"
			if op == "update" {
				_, err = s.UpdateCampaignKey4402(ctx, c, "operator", "key-4417")
			} else {
				err = s.DisableCampaignKey4399(ctx, c.ID, "operator", "key-4417")
			}
			if err == nil {
				t.Fatal("audit failure was accepted")
			}
			got, err := s.GetCampaign(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Name != "Before" || !got.Enabled {
				t.Fatalf("mutation escaped rollback: %+v", got)
			}
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE request_key='key-4417'`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("receipt count=%d err=%v", count, err)
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER reject_audit_4417`); err != nil {
				t.Fatal(err)
			}
			if op == "update" {
				_, err = s.UpdateCampaignKey4402(ctx, c, "operator", "key-4417")
			} else {
				err = s.DisableCampaignKey4399(ctx, c.ID, "operator", "key-4417")
			}
			if err != nil {
				t.Fatalf("retry after rollback: %v", err)
			}
		})
	}
}

func TestCampaign4418KeyedMutationReceiptFailureRollsBack(t *testing.T) {
	for _, op := range []string{"update", "disable"} {
		t.Run(op, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC()
			c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "atomic-4418", Name: "Before", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_receipt_4418 BEFORE INSERT ON admin_campaign_mutation_results WHEN NEW.operation='`+op+`' BEGIN SELECT RAISE(ABORT,'receipt unavailable'); END`); err != nil {
				t.Fatal(err)
			}
			c.Name = "After"
			if op == "update" {
				_, err = s.UpdateCampaignKey4402(ctx, c, "operator", "key-4418")
			} else {
				err = s.DisableCampaignKey4399(ctx, c.ID, "operator", "key-4418")
			}
			if err == nil {
				t.Fatal("receipt failure was accepted")
			}
			got, err := s.GetCampaign(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Name != "Before" || !got.Enabled {
				t.Fatalf("mutation escaped rollback: %+v", got)
			}
			var audits int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action=?`, c.ID, "campaign_"+op).Scan(&audits); err != nil || audits != 0 {
				t.Fatalf("audit count=%d err=%v", audits, err)
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER reject_receipt_4418`); err != nil {
				t.Fatal(err)
			}
			if op == "update" {
				_, err = s.UpdateCampaignKey4402(ctx, c, "operator", "key-4418")
			} else {
				err = s.DisableCampaignKey4399(ctx, c.ID, "operator", "key-4418")
			}
			if err != nil {
				t.Fatalf("retry after rollback: %v", err)
			}
		})
	}
}

func TestCampaign4419DisableCancelledDoesNotConsumeKey(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "atomic-4419", Name: "Before", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err = s.DisableCampaignKey4399(cancelled, c.ID, "operator", "key-4419"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled disable: %v", err)
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled {
		t.Fatal("cancelled disable changed campaign")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE request_key='key-4419'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("receipt count=%d err=%v", count, err)
	}
	if err = s.DisableCampaignKey4399(ctx, c.ID, "operator", "key-4419"); err != nil {
		t.Fatal(err)
	}
}
