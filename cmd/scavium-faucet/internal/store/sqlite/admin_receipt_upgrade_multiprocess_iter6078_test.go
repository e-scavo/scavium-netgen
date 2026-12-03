package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Read all persisted receipt columns, not just request keys. This verifies
// that upgrading older databases adds guards without rewriting receipt rows.
func receiptSnapshot6078(t *testing.T, s *Store, table string) string {
	t.Helper()
	rows, err := s.db.QueryContext(context.Background(), "SELECT * FROM "+table+" ORDER BY 1,2")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var result strings.Builder
	for rows.Next() {
		raw := make([]sql.RawBytes, len(columns))
		dest := make([]any, len(columns))
		for i := range raw {
			dest[i] = &raw[i]
		}
		if err = rows.Scan(dest...); err != nil {
			t.Fatal(err)
		}
		for _, b := range raw {
			fmt.Fprintf(&result, "%q|", b)
		}
		result.WriteByte('\n')
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	return result.String()
}

func TestAdminReceipt6078UpgradeChild(t *testing.T) {
	path := os.Getenv("SCAVIUM_RECEIPT_6078_DB")
	if path == "" {
		return
	}
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open concurrent upgrade: %v", err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestAdminReceipt6078ConcurrentUpgradePreservesOriginalRows(t *testing.T) {
	if os.Getenv("SCAVIUM_RECEIPT_6078_DB") != "" {
		return
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "receipts-pre080.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	token := domain.FaucetTokenCatalogEntry{ID: "receipt6078-token", Symbol: "GRD", Name: "guard", Type: domain.TokenTypeNative, Enabled: true, Source: "admin", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0)}
	if _, err = s.CreateFaucetTokenWithAuditKey(ctx, token, "receipt6078", "key6078-token"); err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "receipt6078-campaign", Name: "guard", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if _, err = s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	invitation := domain.InvitationCode{Code: "receipt6078-invite", CampaignID: c.ID, MaxUses: 3, Enabled: true}
	if _, err = s.CreateInvitationCodeWithAuditKey(ctx, invitation, "receipt6078", "key6078-invite"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableCampaignKey4399(ctx, c.ID, "receipt6078", "key6078-campaign"); err != nil {
		t.Fatal(err)
	}
	tables := []string{"admin_token_request_results", "admin_invitation_request_results", "admin_campaign_mutation_results"}
	// Preserve the actual receipt bytes: upgrade must not synthesize/backfill old evidence.
	rows := make([]string, len(tables))
	for i, table := range tables {
		rows[i] = receiptSnapshot6078(t, s, table)
	}
	names := []string{
		"080_admin_token_receipt_no_delete.sql", "081_admin_invitation_receipt_no_delete.sql", "082_admin_campaign_mutation_receipt_no_delete.sql",
		"083_admin_token_receipt_identity_guard.sql", "084_admin_invitation_receipt_identity_guard.sql", "085_admin_campaign_mutation_receipt_identity_guard.sql",
		"086_admin_token_receipt_replace_guard.sql", "087_admin_invitation_receipt_replace_guard.sql", "088_admin_campaign_mutation_receipt_replace_guard.sql",
	}
	triggers := []string{
		"trg_admin_token_receipt_no_delete_080", "trg_admin_invitation_receipt_no_delete_081", "trg_admin_campaign_mutation_receipt_no_delete_082",
		"trg_admin_token_receipt_identity_083", "trg_admin_invitation_receipt_identity_084", "trg_admin_campaign_mutation_receipt_identity_085",
		"trg_admin_token_receipt_no_replace_086", "trg_admin_invitation_receipt_no_replace_087", "trg_admin_campaign_mutation_receipt_no_replace_088",
	}
	for _, trigger := range triggers {
		if _, err = s.db.ExecContext(ctx, "DROP TRIGGER "+trigger); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range names {
		if _, err = s.db.ExecContext(ctx, "DELETE FROM schema_migrations WHERE name=?", name); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}

	const count = 3
	var wg sync.WaitGroup
	failures := make(chan string, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestAdminReceipt6078UpgradeChild$")
			cmd.Env = append(os.Environ(), "SCAVIUM_RECEIPT_6078_DB="+path)
			output, runErr := cmd.CombinedOutput()
			if runErr != nil {
				failures <- runErr.Error() + ": " + string(output)
			} else {
				failures <- ""
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(25 * time.Second):
		t.Fatal("multiprocess upgrade deadlock")
	}
	close(failures)
	for result := range failures {
		if strings.TrimSpace(result) != "" {
			t.Error(result)
		}
	}
	checked, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer checked.Close()
	for i, name := range names {
		var n int
		if err = checked.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name=?", name).Scan(&n); err != nil || n != 1 {
			t.Fatalf("marker %s count=%d err=%v", name, n, err)
		}
		if current := receiptSnapshot6078(t, checked, tables[i%3]); current != rows[i%3] {
			t.Fatalf("receipt altered by upgrade for %s", tables[i%3])
		}
	}
	if _, err = checked.CreateFaucetTokenWithAuditKey(ctx, token, "receipt6078", "key6078-token"); err != nil {
		t.Fatalf("token replay after upgrade: %v", err)
	}
	if _, err = checked.CreateInvitationCodeWithAuditKey(ctx, invitation, "receipt6078", "key6078-invite"); err != nil {
		t.Fatalf("invitation replay after upgrade: %v", err)
	}
	if err = checked.DisableCampaignKey4399(ctx, c.ID, "receipt6078", "key6078-campaign"); err != nil {
		t.Fatalf("campaign replay after upgrade: %v", err)
	}
	for i, table := range tables {
		if _, err = checked.db.ExecContext(ctx, "DELETE FROM "+table); err == nil {
			t.Fatalf("missing delete guard for %s", table)
		}
		if _, err = checked.db.ExecContext(ctx, "INSERT OR REPLACE INTO "+table+" SELECT * FROM "+table); err == nil {
			t.Fatalf("missing replace guard for %s", table)
		}
		change := "actor='other-6078'"
		if i == 2 {
			change = "operation='update'"
		}
		if _, err = checked.db.ExecContext(ctx, "UPDATE "+table+" SET "+change); err == nil {
			t.Fatalf("missing identity guard for %s", table)
		}
	}
}
