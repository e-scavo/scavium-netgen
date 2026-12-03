package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAllowlist6001Upgrade074KeepsPreexistingReceiptLineage(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "allowlist-upgrade.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign6001", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "operator"); err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "campaign6001", Address: common.HexToAddress("0x0000000000000000000000000000000000006001"), Note: "original"}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "insert6001"); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "other", "noop6001"); err != nil {
		t.Fatal(err)
	}
	// Emulate pre-074: both durable receipts exist but contain no kind column.
	if _, err := s.db.ExecContext(ctx, `ALTER TABLE admin_allowlist_request_results DROP COLUMN receipt_kind`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name='074_admin_allowlist_receipt_origin_kind.sql'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatalf("upgrade pre074: %v", err)
	}
	defer s.Close()
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("idempotent migrate: %v", err)
	}
	for _, key := range []string{"insert6001", "noop6001"} {
		var kind string
		if err := s.db.QueryRowContext(ctx, `SELECT receipt_kind FROM admin_allowlist_request_results WHERE request_key=?`, key).Scan(&kind); err != nil || kind != "" {
			t.Fatalf("historical marker %s: kind=%q err=%v", key, kind, err)
		}
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "insert6001"); err != nil {
		t.Fatalf("historic insertion replay: %v", err)
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "other", "noop6001"); err != nil {
		t.Fatalf("historic no-op replay: %v", err)
	}
	newer := domain.CampaignAllowlistEntry{CampaignID: entry.CampaignID, Address: common.HexToAddress("0x0000000000000000000000000000000000006002"), Note: "new"}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, newer, "operator", "insert6002"); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, newer, "other", "noop6002"); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"insert6002": "insert", "noop6002": "noop"} {
		var kind string
		if err := s.db.QueryRowContext(ctx, `SELECT receipt_kind FROM admin_allowlist_request_results WHERE request_key=?`, key).Scan(&kind); err != nil || kind != want {
			t.Fatalf("new marker %s: kind=%q want=%q err=%v", key, kind, want, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, newer, "operator", "insert6002"); err != nil {
		t.Fatalf("durable insertion: %v", err)
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, newer, "other", "noop6002"); err != nil {
		t.Fatalf("durable no-op: %v", err)
	}
}

func TestAllowlist6002UnknownReceiptKindFailsClosed(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign6002", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "operator"); err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "campaign6002", Address: common.HexToAddress("0x0000000000000000000000000000000000006002"), Note: "original"}
	call := func() error { return s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "key6002") }
	if err := call(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER admin_allowlist_receipt_no_update`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_allowlist_request_results SET receipt_kind='bad' WHERE request_key='key6002'`); err != nil {
		t.Fatal(err)
	}
	if err := call(); !errors.Is(err, ErrAllowlistReplayStateConflict) {
		t.Fatalf("unknown kind accepted: %v", err)
	}
}

// A no-op cannot persist an invalid receipt against an entry whose generation
// is newer than the proposed administrative observation.
func TestAllowlist6002FutureGenerationDoesNotPoisonRequestKey(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign6002future", Name: "future", Scope: domain.CampaignScopeAllowlist}, "operator"); err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "campaign6002future", Address: common.HexToAddress("0x0000000000000000000000000000000000006012"), Note: "future"}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO campaign_allowlist(campaign_id,address,note,created_at) VALUES(?,?,?,'2040-01-01T00:00:00Z')`, entry.CampaignID, entry.Address.Hex(), entry.Note); err != nil {
		t.Fatal(err)
	}
	call := func() error { return s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "future6002") }
	if err := call(); !errors.Is(err, ErrAllowlistReplayStateConflict) {
		t.Fatalf("future generation accepted: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_allowlist_request_results WHERE request_key='future6002'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("invalid no-op receipt count=%d err=%v", count, err)
	}
}
