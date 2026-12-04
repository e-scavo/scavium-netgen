package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/migrations"
)

// A deliberately bounded inventory of pre-076 replay, journal and audit
// fences. Older optional/performance indexes and arbitrary legacy tables are
// not subjected to a blanket DDL hash policy. Each named trigger must match
// the SQL that originally established the invariant.
var legacySecurityTriggers6154 = []struct {
	file  string
	names []string
}{
	{"021_signed_reservation_version_immutable.sql", []string{"requests_signed_reservation_version_immutable_2582"}},
	{"022_signed_payout_economic_immutable.sql", []string{"requests_signed_economic_immutable_2584"}},
	{"023_signed_journal_identity_immutable.sql", []string{"signed_attempt_identity_immutable_2586"}},
	{"024_signed_journal_delete_fence.sql", []string{"signed_attempt_delete_fence_2587"}},
	{"025_signed_claim_delete_fence.sql", []string{"signed_claim_delete_fence_2588"}},
	{"026_signed_journal_resolution_monotonic.sql", []string{"signed_journal_resolution_monotonic_2589"}},
	{"027_signed_journal_resolution_nonempty.sql", []string{"signed_journal_resolution_nonempty_2590"}},
	{"028_signed_journal_insert_unresolved.sql", []string{"signed_journal_insert_unresolved_2591"}},
	{"029_signed_journal_insert_prepared_timestamp.sql", []string{"signed_journal_insert_prepared_timestamp_2592"}},
	{"030_signed_journal_resolution_timestamp.sql", []string{"signed_journal_resolution_timestamp_2593"}},
	{"031_signed_resolution_not_before_preparation.sql", []string{"signed_resolution_not_before_preparation_2594"}},
	{"032_signed_journal_insert_identity_shape.sql", []string{"signed_journal_insert_identity_shape_2595"}},
	{"035_claim_approval_policy_immutable_update.sql", []string{"approval_snapshot_3300_no_update"}},
	{"036_claim_approval_policy_immutable_delete.sql", []string{"approval_snapshot_3300_no_delete"}},
	{"048_admin_list_receipt_immutability.sql", []string{"admin_blocklist_receipt_no_update", "admin_blocklist_receipt_no_delete", "admin_allowlist_receipt_no_update", "admin_allowlist_receipt_no_delete"}},
	{"051_admin_claim_control_receipt_immutability.sql", []string{"admin_claim_control_receipt_no_update", "admin_claim_control_receipt_no_delete"}},
	{"053_admin_policy_revision_trigger.sql", []string{"admin_policy_revision_audit_insert"}},
	{"054_admin_policy_receipt_immutability.sql", []string{"admin_policy_receipt_no_update", "admin_policy_receipt_no_delete"}},
	{"056_admin_mode_receipt_immutability.sql", []string{"admin_mode_receipt_no_update", "admin_mode_receipt_no_delete"}},
	{"057_admin_registration_review_results.sql", []string{"admin_registration_review_receipt_no_update", "admin_registration_review_receipt_no_delete"}},
	{"058_admin_verified_activation_results.sql", []string{"admin_verified_activation_results_no_update", "admin_verified_activation_results_no_delete"}},
	{"065_extraordinary_revocation_receipt_immutable_update.sql", []string{"extraordinary_revocation_immutable_update"}},
	{"066_extraordinary_revocation_receipt_immutable_delete.sql", []string{"extraordinary_revocation_immutable_delete"}},
	{"068_extraordinary_revocation_receipt_immutable_replace.sql", []string{"extraordinary_revocation_immutable_nonce_replacement"}},
}

// embeddedTriggers6154 extracts complete CREATE TRIGGER statements from a
// historical migration that may also contain CREATE TABLE or multiple trigger
// definitions (057/058/048). Its lexer ignores comments and protects string
// literals. CASE/END pairs are tracked to avoid mistaking their END for the
// trigger's final END; an unsupported shape returns an error, never a match.
func embeddedTriggers6154(source string) (map[string][]string, error) {
	tokens, err := migrationDDLTokens6132(source)
	if err != nil {
		return nil, err
	}
	result := make(map[string][]string)
	for i := 0; i+1 < len(tokens); i++ {
		if tokens[i] != "CREATE" || tokens[i+1] != "TRIGGER" {
			continue
		}
		begin := -1
		for j := i + 2; j < len(tokens); j++ {
			if tokens[j] == "BEGIN" {
				begin = j
				break
			}
			if tokens[j] == "CREATE" || tokens[j] == ";" {
				return nil, errors.New("trigger missing BEGIN")
			}
		}
		if begin < 0 {
			return nil, errors.New("trigger missing BEGIN")
		}
		end, caseDepth := -1, 0
		for j := begin + 1; j < len(tokens); j++ {
			switch tokens[j] {
			case "CASE":
				caseDepth++
			case "END":
				if caseDepth > 0 {
					caseDepth--
					continue
				}
				if j+1 < len(tokens) && tokens[j+1] != ";" {
					return nil, errors.New("trigger END lacks statement terminator")
				}
				end = j
			}
			if end >= 0 {
				break
			}
		}
		if end < 0 {
			return nil, errors.New("trigger missing final END")
		}
		stmt, err := migrationTriggerTokens6131(strings.Join(tokens[i:end+1], " "))
		if err != nil {
			return nil, err
		}
		if len(stmt) < 4 {
			return nil, errors.New("trigger name absent")
		}
		name := stmt[2]
		if _, exists := result[name]; exists {
			return nil, fmt.Errorf("duplicate embedded trigger %s", name)
		}
		result[name] = stmt
		i = end
	}
	return result, nil
}

func (s *Store) verifyLegacySecurityGuards6154(ctx context.Context) error {
	for _, entry := range legacySecurityTriggers6154 {
		raw, err := fs.ReadFile(migrations.FS, entry.file)
		if err != nil {
			return fmt.Errorf("read legacy guard migration %s: %w", entry.file, err)
		}
		embedded, err := embeddedTriggers6154(string(raw))
		if err != nil {
			return fmt.Errorf("parse legacy guard migration %s: %w", entry.file, err)
		}
		if len(embedded) != len(entry.names) {
			return fmt.Errorf("legacy guard inventory mismatch in %s: expected %d, parsed %d", entry.file, len(entry.names), len(embedded))
		}
		for _, name := range entry.names {
			expected, exists := embedded[strings.ToUpper(name)]
			if !exists {
				return fmt.Errorf("legacy guard %s not found in %s", name, entry.file)
			}
			var installed string
			err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?`, name).Scan(&installed)
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("legacy security schema missing required trigger %s", name)
			}
			if err != nil {
				return fmt.Errorf("inspect legacy security guard %s: %w", name, err)
			}
			actual, err := migrationTriggerTokens6131(installed)
			if err != nil {
				return fmt.Errorf("parse installed legacy security guard %s: %w", name, err)
			}
			if len(actual) != len(expected) {
				return fmt.Errorf("legacy security trigger definition mismatch %s", name)
			}
			for i := range expected {
				if actual[i] != expected[i] {
					return fmt.Errorf("legacy security trigger definition mismatch %s", name)
				}
			}
		}
	}
	return nil
}
