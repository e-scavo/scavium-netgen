package sqlite

import (
	"context"
	"fmt"
)

// verifyMaintenanceMarkerKey6291 checks the *effective* name-key equality.
// A declared TEXT PRIMARY KEY may be rebuilt with NOCASE or RTRIM while
// pragma_table_info continues reporting the same type and PK ordinal.
func (s *Store) verifyMaintenanceMarkerKey6291(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM pragma_index_list('schema_migrations') WHERE origin='pk'`)
	if err != nil {
		return fmt.Errorf("inspect schema_migrations primary index: %w", err)
	}
	var indexes []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return fmt.Errorf("scan migration primary index: %w", err)
		}
		indexes = append(indexes, name)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate migration primary indexes: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close migration primary indexes: %w", err)
	}
	if len(indexes) != 1 {
		return fmt.Errorf("schema_migrations requires exactly one primary key index")
	}

	keyRows, err := s.db.QueryContext(ctx, `SELECT name,coll,"desc" FROM pragma_index_xinfo(?) WHERE "key"=1`, indexes[0])
	if err != nil {
		return fmt.Errorf("inspect schema_migrations key columns: %w", err)
	}
	count := 0
	for keyRows.Next() {
		var name, collation string
		var descending int
		if err := keyRows.Scan(&name, &collation, &descending); err != nil {
			keyRows.Close()
			return fmt.Errorf("scan migration primary key column: %w", err)
		}
		count++
		if count != 1 || name != "name" || collation != "BINARY" || descending != 0 {
			keyRows.Close()
			return fmt.Errorf("schema_migrations key changed collation, direction or columns")
		}
	}
	if err := keyRows.Err(); err != nil {
		keyRows.Close()
		return fmt.Errorf("iterate migration primary key columns: %w", err)
	}
	if err := keyRows.Close(); err != nil {
		return fmt.Errorf("close migration primary key columns: %w", err)
	}
	if count != 1 {
		return fmt.Errorf("schema_migrations requires one binary ascending name key")
	}
	return nil
}
