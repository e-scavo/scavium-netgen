package sqlite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestOwnerCampaign6049UpgradeProcess(t *testing.T) {
	path := os.Getenv("SCAVIUM_OWNER_RECEIPT_6049_DB")
	if path == "" {
		return
	}
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestOwnerCampaign6049ConcurrentOpenUpgrade075And076(t *testing.T) {
	if os.Getenv("SCAVIUM_OWNER_RECEIPT_6049_DB") != "" {
		return
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "owner-migration6049.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	owner, c := ownerCampaignSeed6025(t, s, "6049pre")
	if _, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "legacy6049"); err != nil {
		t.Fatal(err)
	}
	// Recreate a pre-075 database that already contains a keyed owner receipt.
	for _, sqlText := range []string{
		`DROP TRIGGER IF EXISTS trg_owner_campaign_receipt_sealed_delete_077`,
		`DROP TRIGGER IF EXISTS trg_owner_campaign_receipt_sealed_identity_078`,
		`DROP TRIGGER IF EXISTS trg_owner_campaign_receipt_sealed_replace_079`,
		`DROP TRIGGER IF EXISTS trg_owner_campaign_receipt_evidence_immutable_075`,
		`ALTER TABLE owner_campaign_request_results DROP COLUMN receipt_sha256`,
		`ALTER TABLE owner_campaign_request_results DROP COLUMN receipt_kind`,
		`DELETE FROM schema_migrations WHERE name IN ('075_owner_campaign_receipt_evidence.sql','076_owner_campaign_receipt_evidence_immutable.sql','077_owner_campaign_receipt_sealed_delete_guard.sql','078_owner_campaign_receipt_sealed_identity_guard.sql','079_owner_campaign_receipt_sealed_replace_guard.sql')`,
	} {
		if _, err = s.db.ExecContext(ctx, sqlText); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	const count = 3
	var wg sync.WaitGroup
	out := make(chan string, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestOwnerCampaign6049UpgradeProcess$")
			cmd.Env = append(os.Environ(), "SCAVIUM_OWNER_RECEIPT_6049_DB="+path)
			output, err := cmd.CombinedOutput()
			if err != nil {
				out <- err.Error() + ": " + string(output)
			} else {
				out <- ""
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(25 * time.Second):
		t.Fatal("concurrent owner receipt migrations hung")
	}
	close(out)
	for msg := range out {
		if strings.TrimSpace(msg) != "" {
			t.Error(msg)
		}
	}
	verified, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer verified.Close()
	for _, name := range []string{
		"075_owner_campaign_receipt_evidence.sql",
		"076_owner_campaign_receipt_evidence_immutable.sql",
		"077_owner_campaign_receipt_sealed_delete_guard.sql",
		"078_owner_campaign_receipt_sealed_identity_guard.sql",
		"079_owner_campaign_receipt_sealed_replace_guard.sql",
	} {
		var n int
		if err = verified.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name=?`, name).Scan(&n); err != nil || n != 1 {
			t.Fatalf("migration %s marker=%d %v", name, n, err)
		}
	}
	var kind, seal string
	if err = verified.db.QueryRowContext(ctx, `SELECT receipt_kind,receipt_sha256 FROM owner_campaign_request_results WHERE request_key='legacy6049'`).Scan(&kind, &seal); err != nil || kind != "" || seal != "" {
		t.Fatalf("legacy overwritten: %q %q %v", kind, seal, err)
	}
	if _, err = verified.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "legacy6049"); err != nil {
		t.Fatalf("legacy replay after multiprocess upgrade: %v", err)
	}
	// The multiprocess upgrade must also install executable guards: marker
	// rows alone do not prove the schema survived all simultaneous openings.
	fresh := c
	fresh.ID += "-new"
	if _, err = verified.CreateOwnerCampaignWithAuditKey(ctx, owner, fresh, "owner", "fresh-6049"); err != nil {
		t.Fatalf("create post-upgrade sealed receipt: %v", err)
	}
	if _, err = verified.db.ExecContext(ctx, `DELETE FROM owner_campaign_request_results WHERE request_key='fresh-6049'`); err == nil {
		t.Fatal("post-upgrade sealed delete guard missing")
	}
	if _, err = verified.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET request_key='moved-6049' WHERE request_key='fresh-6049'`); err == nil {
		t.Fatal("post-upgrade sealed identity guard missing")
	}
	if _, err = verified.db.ExecContext(ctx, `INSERT OR REPLACE INTO owner_campaign_request_results (owner_address,request_key,request_hash,result_json,created_at,receipt_kind,receipt_sha256) SELECT owner_address,request_key,'forged',result_json,created_at,'','' FROM owner_campaign_request_results WHERE request_key='fresh-6049'`); err == nil {
		t.Fatal("post-upgrade sealed replace guard missing")
	}
}
