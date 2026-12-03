package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Simulate a database with receipts written before migration 075. The new
// extension must not fabricate a digest or an operation kind for old rows.
func TestOwnerCampaign6043Pre075ReceiptsSurviveUpgrade(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "owner-pre075.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	owner, c := ownerCampaignSeed6025(t, s, "6043old")
	if _, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "old-create-6043"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", formatTimeFromStore6043(t, s, c.ID), "old-noop-6043"); err != nil {
		t.Fatal(err)
	}
	// Roll back the synthetic schema to pre-075, including all later guards.
	for _, trigger := range []string{"trg_owner_campaign_receipt_sealed_delete_077", "trg_owner_campaign_receipt_sealed_identity_078", "trg_owner_campaign_receipt_sealed_replace_079"} {
		if _, err = s.db.ExecContext(ctx, `DROP TRIGGER IF EXISTS `+trigger); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER IF EXISTS trg_owner_campaign_receipt_evidence_immutable_075`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `ALTER TABLE owner_campaign_request_results DROP COLUMN receipt_sha256`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `ALTER TABLE owner_campaign_request_results DROP COLUMN receipt_kind`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name IN ('075_owner_campaign_receipt_evidence.sql','076_owner_campaign_receipt_evidence_immutable.sql','077_owner_campaign_receipt_sealed_delete_guard.sql','078_owner_campaign_receipt_sealed_identity_guard.sql','079_owner_campaign_receipt_sealed_replace_guard.sql')`); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	defer s.Close()
	for _, key := range []string{"old-create-6043", "old-noop-6043"} {
		var kind, seal string
		if err = s.db.QueryRowContext(ctx, `SELECT receipt_kind,receipt_sha256 FROM owner_campaign_request_results WHERE request_key=?`, key).Scan(&kind, &seal); err != nil {
			t.Fatal(err)
		}
		if kind != "" || seal != "" {
			t.Fatalf("fabricated evidence %s: kind=%q seal=%q", key, kind, seal)
		}
	}
	if _, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "old-create-6043"); err != nil {
		t.Fatalf("historical create replay: %v", err)
	}
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", formatTimeFromStore6043(t, s, c.ID), "old-noop-6043"); err != nil {
		t.Fatalf("historical noop replay: %v", err)
	}
	var marker int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name='075_owner_campaign_receipt_evidence.sql'`).Scan(&marker); err != nil || marker != 1 {
		t.Fatalf("migration marker=%d %v", marker, err)
	}
}

func formatTimeFromStore6043(t *testing.T, s *Store, id string) string {
	t.Helper()
	var v string
	if err := s.db.QueryRowContext(context.Background(), `SELECT updated_at FROM campaigns WHERE id=?`, id).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestOwnerCampaign6044NewReceiptKindsAndTamperedSeal(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	owner, c := ownerCampaignSeed6025(t, s, "6044")
	created, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "create-6044")
	if err != nil {
		t.Fatal(err)
	}
	expected := formatTime(created.UpdatedAt)
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", expected, "noop-6044"); err != nil {
		t.Fatal(err)
	}
	changed := c
	changed.Name = "Changed"
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, changed, "owner", expected, "update-6044"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "disable-6044"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ key, kind string }{{"create-6044", "create"}, {"noop-6044", "noop"}, {"update-6044", "update"}, {"disable-6044", "disable"}} {
		var kind, seal string
		if err = s.db.QueryRowContext(ctx, `SELECT receipt_kind,receipt_sha256 FROM owner_campaign_request_results WHERE request_key=?`, tc.key).Scan(&kind, &seal); err != nil {
			t.Fatal(err)
		}
		if kind != tc.kind || len(seal) != 64 {
			t.Fatalf("%s: kind=%q digest length=%d", tc.key, kind, len(seal))
		}
	}
	// Verify a live disable replay succeeds before mutating only the seal.
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "disable-6044"); err != nil {
		t.Fatalf("intact disable replay: %v", err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET receipt_kind='noop' WHERE request_key='disable-6044'`); err == nil {
		t.Fatal("sealed operation marker was mutable")
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "disable-6044"); err != nil {
		t.Fatalf("immutable receipt stopped replay: %v", err)
	}
}

// A fresh receipt should reject evidence metadata written without a digest.
func TestOwnerCampaign6045HalfWrittenEvidenceCannotDowngradeToLegacy(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	owner, c := ownerCampaignSeed6025(t, s, "6045")
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "create-6045"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET receipt_kind='', receipt_sha256='' WHERE request_key='create-6045'`); err == nil {
		t.Fatal("sealed receipt could be downgraded to legacy")
	}
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "create-6045"); err != nil {
		t.Fatalf("protected receipt replay: %v", err)
	}
	// Sanity: the request itself did not become an invalid campaign.
	if c.Scope != domain.CampaignScopePublic {
		t.Fatal("fixture changed")
	}
}
