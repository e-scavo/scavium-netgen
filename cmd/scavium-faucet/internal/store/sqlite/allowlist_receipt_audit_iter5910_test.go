package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAllowlist5910KeyedReplayRequiresOriginalAudit(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"deleted", `DELETE FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target='allow5910'`},
		{"actor", `UPDATE admin_audit_logs SET actor='other' WHERE action='campaign_allowlist_add' AND target='allow5910'`},
		{"duplicate", `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target='allow5910'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "allow5910", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "operator"); err != nil {
				t.Fatal(err)
			}
			entry := domain.CampaignAllowlistEntry{CampaignID: "allow5910", Address: common.HexToAddress("0x0000000000000000000000000000000000005910"), Note: "first"}
			call := func() error { return s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "key5910") }
			if err := call(); err != nil {
				t.Fatal(err)
			}
			if err := call(); err != nil {
				t.Fatalf("valid replay: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutation); err != nil {
				t.Fatal(err)
			}
			if err := call(); !errors.Is(err, ErrAllowlistReplayStateConflict) {
				t.Fatalf("missing/altered/duplicate audit replay accepted: %v", err)
			}
		})
	}
}

func TestAllowlist5911NoOpReceiptWithUnauditedLegacyRow(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "allow5911", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "operator"); err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "allow5911", Address: common.HexToAddress("0x0000000000000000000000000000000000005911"), Note: "existing"}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO campaign_allowlist(campaign_id,address,note,created_at) VALUES(?,?,?,'2020-01-01T00:00:00Z')`, entry.CampaignID, entry.Address.Hex(), entry.Note); err != nil {
		t.Fatal(err)
	}
	call := func() error { return s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "noop5911") }
	if err := call(); err != nil {
		t.Fatal(err)
	}
	if err := call(); err != nil {
		t.Fatalf("no-op receipt should replay without a new audit: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target='allow5911'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("no-op generated audit count=%d err=%v", count, err)
	}
}

func TestAllowlist5913NoOpReplayCannotHideOriginalKeyedAuditLoss(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "allow5913", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "admin"); err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "allow5913", Address: common.HexToAddress("0x0000000000000000000000000000000000005913"), Note: "original"}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "owner", "original5913"); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "other-admin", "noop5913"); err != nil {
		t.Fatal(err)
	}
	replay := func() error { return s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "other-admin", "noop5913") }
	if err := replay(); err != nil {
		t.Fatalf("valid no-op replay: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET actor='tampered' WHERE action='campaign_allowlist_add' AND target='allow5913'`); err != nil {
		t.Fatal(err)
	}
	if err := replay(); !errors.Is(err, ErrAllowlistReplayStateConflict) {
		t.Fatalf("no-op masked missing original keyed audit: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET actor='owner' WHERE action='campaign_allowlist_add' AND target='allow5913'`); err != nil {
		t.Fatal(err)
	}
	if err := replay(); err != nil {
		t.Fatalf("no-op replay after original audit repair: %v", err)
	}
}

func TestAllowlist5914NoOpReceiptCannotPredatePersistedEntry(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "allow5914", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "admin"); err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "allow5914", Address: common.HexToAddress("0x0000000000000000000000000000000000005914"), Note: "legacy"}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO campaign_allowlist(campaign_id,address,note,created_at) VALUES(?,?,?,'2026-01-01T00:00:00Z')`, entry.CampaignID, entry.Address.Hex(), entry.Note); err != nil {
		t.Fatal(err)
	}
	call := func() error { return s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "admin", "noop5914") }
	if err := call(); err != nil {
		t.Fatal(err)
	}
	if err := call(); err != nil {
		t.Fatalf("valid replay: %v", err)
	}
	// The schema prevents ordinary receipt edits. A damaged/imported receipt
	// with an impossible chronology must still fail closed.
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER admin_allowlist_receipt_no_update`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_allowlist_request_results SET created_at='2025-01-01T00:00:00Z' WHERE request_key='noop5914'`); err != nil {
		t.Fatal(err)
	}
	if err := call(); !errors.Is(err, ErrAllowlistReplayStateConflict) {
		t.Fatalf("replayed no-op receipt predating its entry: %v", err)
	}
}
