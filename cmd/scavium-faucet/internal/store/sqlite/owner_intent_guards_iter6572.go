package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"reflect"
	"regexp"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/migrations"
)

var intentDDL6572 = regexp.MustCompile(`(?ms)^CREATE (?:UNIQUE )?(TABLE|INDEX|TRIGGER) ([a-z0-9_]+)\b.*?(?:^BEGIN[^\n]*END;|;\n)`)

// Verify actual SQL definitions, not just migration marker names. The same
// check will be required by the future production Open/capability adapter.
// This snapshot check protects the development primitives themselves even
// when a test opens an already-migrated file through a separate connection.
func verifyIntentGuards6572(ctx context.Context, tx *sql.Tx) error {
	data, e := fs.ReadFile(migrations.FS, "116_owner_intent_6572.sql")
	if e != nil {
		return e
	}
	matches := intentDDL6572.FindAllStringSubmatch(string(data), -1)
	if len(matches) != 18 {
		return fmt.Errorf("owner intent expected 18 DDL objects, got %d", len(matches))
	}
	for _, m := range matches {
		var installed string
		if e = tx.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type=? AND name=?`, strings.ToLower(m[1]), m[2]).Scan(&installed); e != nil {
			return fmt.Errorf("owner intent guard %s: %w", m[2], e)
		}
		want, e := migrationDDLTokens6132(m[0])
		if e != nil {
			return e
		}
		got, e := migrationDDLTokens6132(installed)
		if e != nil {
			return e
		}
		if !reflect.DeepEqual(want, got) {
			return fmt.Errorf("owner intent guard definition mismatch %s", m[2])
		}
	}
	var count int
	if e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_intent_writer_6572 WHERE id=1 AND guard=1`).Scan(&count); e != nil || count != 1 {
		return errIntentIntegrity6572
	}
	return nil
}
