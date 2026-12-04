package sqlite

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A migration marker and a trigger name alone do not prove that the
// historical administrative and owner receipt idempotency guards still work.
func TestMigration6144HistoricalReceiptGuardDriftRejected(t *testing.T) {
	guards := []struct{ name, table string }{
		{"trg_owner_campaign_receipt_evidence_immutable_075", "owner_campaign_request_results"},
		{"trg_owner_campaign_receipt_sealed_delete_077", "owner_campaign_request_results"},
		{"trg_admin_token_receipt_no_delete_080", "admin_token_request_results"},
		{"trg_admin_campaign_mutation_receipt_no_replace_088", "admin_campaign_mutation_results"},
		{"trg_activation_receipt_no_replace_095", "admin_verified_activation_results"},
	}
	for _, guard := range guards {
		t.Run(guard.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "historical-guards.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, "DROP TRIGGER "+guard.name); err != nil {
				t.Fatal(err)
			}
			fake := fmt.Sprintf("CREATE TRIGGER %s BEFORE INSERT ON %s BEGIN SELECT 1; END", guard.name, guard.table)
			if _, err = s.db.ExecContext(ctx, fake); err != nil {
				t.Fatal(err)
			}
			if err = s.Migrate(ctx); err == nil || !strings.Contains(err.Error(), guard.name) {
				t.Errorf("Migrate accepted same-name forged receipt guard %s: %v", guard.name, err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err == nil {
				_ = reopened.Close()
				t.Fatalf("Open accepted forged receipt guard %s", guard.name)
			}
		})
	}
}
