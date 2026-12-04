package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"

	"scavium-netgen/cmd/scavium-faucet/migrations"
)

// verifyHistoricalReceiptGuards6145 checks the persisted DDL, not just the
// migration markers or trigger names. Receipt identities must stay reserved
// across ordinary SQL writers, including INSERT OR REPLACE. The list is
// deliberately bounded to the immutable historical 076-095 migrations: it
// does not impose a new universal hash policy on earlier legacy schemas.
func (s *Store) verifyHistoricalReceiptGuards6145(ctx context.Context) error {
	guards := [...]struct{ migration, trigger string }{
		{"076_owner_campaign_receipt_evidence_immutable.sql", "trg_owner_campaign_receipt_evidence_immutable_075"},
		{"077_owner_campaign_receipt_sealed_delete_guard.sql", "trg_owner_campaign_receipt_sealed_delete_077"},
		{"078_owner_campaign_receipt_sealed_identity_guard.sql", "trg_owner_campaign_receipt_sealed_identity_078"},
		{"079_owner_campaign_receipt_sealed_replace_guard.sql", "trg_owner_campaign_receipt_sealed_replace_079"},
		{"080_admin_token_receipt_no_delete.sql", "trg_admin_token_receipt_no_delete_080"},
		{"081_admin_invitation_receipt_no_delete.sql", "trg_admin_invitation_receipt_no_delete_081"},
		{"082_admin_campaign_mutation_receipt_no_delete.sql", "trg_admin_campaign_mutation_receipt_no_delete_082"},
		{"083_admin_token_receipt_identity_guard.sql", "trg_admin_token_receipt_identity_083"},
		{"084_admin_invitation_receipt_identity_guard.sql", "trg_admin_invitation_receipt_identity_084"},
		{"085_admin_campaign_mutation_receipt_identity_guard.sql", "trg_admin_campaign_mutation_receipt_identity_085"},
		{"086_admin_token_receipt_replace_guard.sql", "trg_admin_token_receipt_no_replace_086"},
		{"087_admin_invitation_receipt_replace_guard.sql", "trg_admin_invitation_receipt_no_replace_087"},
		{"088_admin_campaign_mutation_receipt_replace_guard.sql", "trg_admin_campaign_mutation_receipt_no_replace_088"},
		{"089_blocklist_receipt_replace_guard.sql", "trg_blocklist_receipt_no_replace_089"},
		{"090_allowlist_receipt_replace_guard.sql", "trg_allowlist_receipt_no_replace_090"},
		{"091_claim_receipt_replace_guard.sql", "trg_claim_receipt_no_replace_091"},
		{"092_policy_receipt_replace_guard.sql", "trg_policy_receipt_no_replace_092"},
		{"093_mode_receipt_replace_guard.sql", "trg_mode_receipt_no_replace_093"},
		{"094_registration_receipt_replace_guard.sql", "trg_registration_receipt_no_replace_094"},
		{"095_activation_receipt_replace_guard.sql", "trg_activation_receipt_no_replace_095"},
	}
	for _, guard := range guards {
		var installed string
		err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?`, guard.trigger).Scan(&installed)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("receipt recovery schema missing required trigger %s", guard.trigger)
		}
		if err != nil {
			return fmt.Errorf("inspect receipt recovery guard %s: %w", guard.trigger, err)
		}
		embedded, err := fs.ReadFile(migrations.FS, guard.migration)
		if err != nil {
			return fmt.Errorf("read receipt recovery guard %s: %w", guard.trigger, err)
		}
		expected, err := migrationTriggerTokens6131(string(embedded))
		if err != nil {
			return fmt.Errorf("parse embedded receipt recovery guard %s: %w", guard.trigger, err)
		}
		actual, err := migrationTriggerTokens6131(installed)
		if err != nil {
			return fmt.Errorf("parse installed receipt recovery guard %s: %w", guard.trigger, err)
		}
		if len(actual) != len(expected) {
			return fmt.Errorf("receipt recovery schema trigger definition mismatch %s", guard.trigger)
		}
		for i := range expected {
			if actual[i] != expected[i] {
				return fmt.Errorf("receipt recovery schema trigger definition mismatch %s", guard.trigger)
			}
		}
	}
	return nil
}
