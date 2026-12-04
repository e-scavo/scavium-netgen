package sqlite

import (
	"context"
	"fmt"
)

// verifyAbuseMaintenanceConstraints6242 checks additions that a marker 003
// cannot attest: any externally added UNIQUE index or foreign key can cause
// previously valid abuse evidence inserts to fail. The original migration
// contains neither. Additive nonunique indexes remain allowed.
func (s *Store) verifyAbuseMaintenanceConstraints6242(ctx context.Context) error {
	var uniqueIndexes int
	if err := s.db.QueryRowContext(ctx,
		`SELECT count(*) FROM pragma_index_list('abuse_signals') WHERE "unique" <> 0`).Scan(&uniqueIndexes); err != nil {
		return fmt.Errorf("inspect abuse unique indexes: %w", err)
	}
	if uniqueIndexes != 0 {
		return fmt.Errorf("abuse_signals has %d unexpected UNIQUE indexes", uniqueIndexes)
	}
	var foreignKeys int
	if err := s.db.QueryRowContext(ctx,
		`SELECT count(*) FROM pragma_foreign_key_list('abuse_signals')`).Scan(&foreignKeys); err != nil {
		return fmt.Errorf("inspect abuse foreign keys: %w", err)
	}
	if foreignKeys != 0 {
		return fmt.Errorf("abuse_signals has %d unexpected foreign-key references", foreignKeys)
	}
	// Iter6244: the original evidence table has no CHECK constraints. An
	// added CHECK could reject valid abuse signals without changing columns,
	// DEFAULT values or index keys. Tokenize to ignore SQL comments and
	// string literals containing the text CHECK.
	var ddl string
	if err := s.db.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE type='table' AND name='abuse_signals'`).Scan(&ddl); err != nil {
		return fmt.Errorf("inspect abuse constraint DDL: %w", err)
	}
	tokens, err := migrationDDLTokens6132(ddl)
	if err != nil {
		return fmt.Errorf("tokenize abuse constraint DDL: %w", err)
	}
	for _, token := range tokens {
		if token == "CHECK" {
			return fmt.Errorf("abuse_signals has an unexpected CHECK restriction")
		}
	}
	return nil
}
