package sqlite

import (
	"context"
	"fmt"
	"io/fs"
	"reflect"
	"regexp"
	"scavium-netgen/cmd/scavium-faucet/migrations"
	"strings"
)

var catalogDDL6569 = regexp.MustCompile(`(?ms)^CREATE (TABLE|INDEX|TRIGGER) IF NOT EXISTS ([a-z0-9_]+)\b.*?(?:^BEGIN[^\n]*END;|;\n)`)

func (s *Store) verifyOwnerCatalogGuards6569(ctx context.Context) error {
	data, err := fs.ReadFile(migrations.FS, "115_owner_catalog_6569.sql")
	if err != nil {
		return err
	}
	matches := catalogDDL6569.FindAllStringSubmatch(string(data), -1)
	if len(matches) != 15 {
		return fmt.Errorf("owner catalog expected 15 DDL objects, got %d", len(matches))
	}
	for _, m := range matches {
		var installed string
		if err = s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type=? AND name=?`, strings.ToLower(m[1]), m[2]).Scan(&installed); err != nil {
			return fmt.Errorf("catalog guard %s: %w", m[2], err)
		}
		expected, e := migrationDDLTokens6132(m[0])
		if e != nil {
			return e
		}
		actual, e := migrationDDLTokens6132(installed)
		if e != nil {
			return e
		}
		expected = append(expected[:2], expected[5:]...)
		if !reflect.DeepEqual(expected, actual) {
			return fmt.Errorf("catalog guard definition mismatch %s", m[2])
		}
	}
	return nil
}
