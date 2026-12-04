package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
)

// A narrow whitelist, not an SQL expression evaluator. It accepts equivalent
// zero literal spellings without accepting arbitrary expressions/functions.
var abuseZeroDefault6239 = regexp.MustCompile(`(?i)^[+-]?(?:0x0+|(?:0+(?:\.0*)?|\.0+)(?:e[+-]?[0-9]+)?)$`)

func abuseDefaultExpression6239(raw string) string {
	raw = strings.TrimSpace(raw)
	// SQLite retains (sometimes nested) constant-expression parentheses in
	// pragma_table_info; these do not alter an empty string or numeric zero.
	for len(raw) >= 2 && raw[0] == '(' && raw[len(raw)-1] == ')' {
		raw = strings.TrimSpace(raw[1 : len(raw)-1])
	}
	return raw
}

// verifyAbuseMaintenanceDefaults6239 protects the original migration 003
// implicit evidence values. Column shape and indexes alone do not catch an
// external rebuild that silently substitutes an IP, address or abuse score.
// This check deliberately does not attempt to validate arbitrary SQL DEFAULT
// expressions and does not change any historical schema or data.
func (s *Store) verifyAbuseMaintenanceDefaults6239(ctx context.Context) error {
	expected := map[string]string{
		"id": "absent", "kind": "absent", "address": "empty", "remote_ip": "empty",
		"fingerprint": "empty", "user_agent": "empty", "claim_id": "empty",
		"reason": "empty", "score": "zero", "created_at": "absent",
	}
	rows, err := s.db.QueryContext(ctx, `SELECT name,dflt_value FROM pragma_table_info('abuse_signals')`)
	if err != nil {
		return fmt.Errorf("inspect abuse default values: %w", err)
	}
	found := make(map[string]bool, len(expected))
	for rows.Next() {
		var name string
		var defaultValue sql.NullString
		if err = rows.Scan(&name, &defaultValue); err != nil {
			rows.Close()
			return fmt.Errorf("scan abuse default value: %w", err)
		}
		name = strings.ToLower(name)
		kind, relevant := expected[name]
		if !relevant {
			continue
		} // Legitimate later-added columns are allowed.
		found[name] = true
		expression := abuseDefaultExpression6239(defaultValue.String)
		valid := false
		switch kind {
		case "absent":
			valid = !defaultValue.Valid
		case "empty":
			valid = defaultValue.Valid && expression == `''`
		case "zero":
			valid = defaultValue.Valid && abuseZeroDefault6239.MatchString(expression)
		}
		if !valid {
			rows.Close()
			return fmt.Errorf("abuse_signals column %s has incompatible migration 003 DEFAULT", name)
		}
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate abuse default values: %w", err)
	}
	if err = rows.Close(); err != nil {
		return fmt.Errorf("close abuse default values: %w", err)
	}
	for name := range expected {
		if !found[name] {
			return fmt.Errorf("abuse_signals column %s missing from default audit", name)
		}
	}
	return nil
}
