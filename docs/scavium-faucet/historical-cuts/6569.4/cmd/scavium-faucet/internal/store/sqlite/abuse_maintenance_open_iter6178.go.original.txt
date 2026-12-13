package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/migrations"
)

// VerifyExistingAbuseIPMaintenance performs only read-only verification of the
// embedded schema marker inventory and security guards. It is suitable for a
// preflight ahead of a deliberately scheduled backfill; it never creates WAL,
// schema tables, or pending migrations on its own.
func VerifyExistingAbuseIPMaintenance(path string) error {
	return VerifyExistingAbuseIPMaintenanceContext(context.Background(), path)
}

// VerifyExistingAbuseIPMaintenanceContext propagates operator cancellation
// through the schema inventory and guard queries, including before opening.
func VerifyExistingAbuseIPMaintenanceContext(ctx context.Context, path string) error {
	if ctx == nil {
		return errors.New("maintenance preflight requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	escaped := (&url.URL{Path: path}).EscapedPath()
	readonly, err := sql.Open("sqlite", "file:"+escaped+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return fmt.Errorf("open maintenance preflight: %w", err)
	}
	preflight := New(readonly)
	checkErr := preflight.verifyAbuseMaintenanceSchema6178(ctx)
	closeErr := readonly.Close()
	if checkErr != nil {
		return fmt.Errorf("maintenance requires a fully migrated, unchanged schema: %w", checkErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close maintenance preflight: %w", closeErr)
	}
	return nil
}

// OpenAbuseIPMaintenance opens a fully migrated existing faucet DB for
// explicitly authorized abuse-IP maintenance. Unlike Open it NEVER creates a
// schema_migrations table, replays a migration, or repairs a missing marker.
// A read-only preflight precedes any read-write connection (and its WAL pragma),
// so empty/incomplete files are rejected without initialization. This does not
// replace the operator's requirement for a consistent backup or exclusive
// maintenance window.
// OpenAbuseIPPreview is a read-only maintenance connection that deliberately
// never switches to WAL or migration mode. It is separate from the writer
// opened by OpenAbuseIPMaintenance.
func OpenAbuseIPPreview(path string) (*Store, error) {
	return OpenAbuseIPPreviewContext(context.Background(), path)
}

func OpenAbuseIPPreviewContext(ctx context.Context, path string) (*Store, error) {
	if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
		return nil, err
	}
	escaped := (&url.URL{Path: path}).EscapedPath()
	db, err := sql.Open("sqlite", "file:"+escaped+"?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open legacy IP preview readonly: %w", err)
	}
	s := New(db)
	if err := s.verifyAbuseMaintenanceSchema6178(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("recheck readonly legacy IP preview schema: %w", err)
	}
	return s, nil
}

func OpenAbuseIPMaintenance(path string) (*Store, error) {
	return OpenAbuseIPMaintenanceContext(context.Background(), path)
}

func OpenAbuseIPMaintenanceContext(ctx context.Context, path string) (*Store, error) {
	if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
		return nil, err
	}
	// File creation is forbidden even if the file disappears after preflight.
	// The operational file must already exist when SQLite opens the writer.
	db, err := sql.Open("sqlite", abuseMaintenanceWriterDSN6192(path))
	if err != nil {
		return nil, fmt.Errorf("open maintenance database: %w", err)
	}
	s := New(db)
	// Recheck on the actual writable handle, without ever invoking Migrate.
	if err := s.verifyAbuseMaintenanceSchema6178(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("recheck maintenance schema: %w", err)
	}
	return s, nil
}

// verifyMaintenanceMarkerTable6283 checks the physical migration inventory,
// not only its returned marker values. A VIEW or a rebuilt PK-less table can
// impersonate a complete migration history while breaking future migrations.
func (s *Store) verifyMaintenanceMarkerTable6283(ctx context.Context) error {
	var kind string
	if err := s.db.QueryRowContext(ctx, `SELECT type FROM sqlite_master WHERE name='schema_migrations' COLLATE BINARY`).Scan(&kind); err != nil {
		return fmt.Errorf("inspect schema_migrations physical table: %w", err)
	}
	if kind != "table" {
		return fmt.Errorf("schema_migrations must be a physical table")
	}
	var nameType string
	var namePK int
	if err := s.db.QueryRowContext(ctx, `SELECT type,pk FROM pragma_table_info('schema_migrations') WHERE name='name'`).Scan(&nameType, &namePK); err != nil {
		return fmt.Errorf("inspect schema_migrations key: %w", err)
	}
	var timestampType string
	var timestampNotNull int
	if err := s.db.QueryRowContext(ctx, `SELECT type,"notnull" FROM pragma_table_info('schema_migrations') WHERE name='applied_at'`).Scan(&timestampType, &timestampNotNull); err != nil {
		return fmt.Errorf("inspect schema_migrations timestamp: %w", err)
	}
	if !strings.EqualFold(nameType, "TEXT") || namePK != 1 || !strings.EqualFold(timestampType, "TEXT") || timestampNotNull != 1 {
		return fmt.Errorf("schema_migrations has incompatible key or timestamp columns")
	}
	return s.verifyMaintenanceMarkerKey6291(ctx)
}

func (s *Store) verifyAbuseMaintenanceSchema6178(ctx context.Context) error {
	if err := s.verifyMaintenanceMarkerTable6283(ctx); err != nil {
		return err
	}
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("read embedded migrations: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT name,typeof(name),typeof(applied_at),applied_at FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("read existing migration markers: %w", err)
	}
	recorded := make(map[string]bool, len(entries))
	for rows.Next() {
		var name, nameType, timestampType, appliedAt string
		if err := rows.Scan(&name, &nameType, &timestampType, &appliedAt); err != nil {
			rows.Close()
			return fmt.Errorf("scan migration marker: %w", err)
		}
		// Iter6279: printable BLOB values can scan as Go strings. Require
		// the original physical storage classes of persisted metadata.
		if nameType != "text" || timestampType != "text" {
			rows.Close()
			return fmt.Errorf("migration marker %q has incompatible SQLite storage", name)
		}
		// Iter6289: do not certify a fictitious migration inventory.
		// Validate format and chronology, without requiring identical SQL
		// text formatting across legitimate historical installations.
		instant, parseErr := time.Parse(time.RFC3339Nano, appliedAt)
		if parseErr != nil || instant.After(time.Now()) {
			rows.Close()
			return fmt.Errorf("migration marker %q has invalid or future applied_at", name)
		}
		recorded[name] = true
	}
	scanErr := rows.Err()
	closeErr := rows.Close()
	if scanErr != nil {
		return fmt.Errorf("iterate migration markers: %w", scanErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close migration markers: %w", closeErr)
	}
	// Iter6277: a later or foreign migration is not understood by this
	// maintenance binary. Checking only that our own markers are present
	// allows an old backfill tool to write into a newer, incompatible DB.
	expected := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		expected[entry.Name()] = true
		if !recorded[entry.Name()] {
			return fmt.Errorf("missing applied migration marker %s", entry.Name())
		}
	}
	for name := range recorded {
		if !expected[name] {
			return fmt.Errorf("unknown applied migration marker %s", name)
		}
	}
	// The operation's target must still have its expected physical identity.
	// Migration markers and unrelated guard triggers alone do not prove that
	// the abuse table survived an out-of-band DROP/RECREATE.
	var tableKind string
	if err := s.db.QueryRowContext(ctx, `SELECT type FROM sqlite_master WHERE name='abuse_signals' COLLATE NOCASE`).Scan(&tableKind); err != nil {
		return fmt.Errorf("inspect maintenance target abuse_signals: %w", err)
	}
	if tableKind != "table" {
		return fmt.Errorf("maintenance target abuse_signals must be a physical table, got %q", tableKind)
	}
	var idType, ipType string
	var idPK, ipNotNull int
	if err := s.db.QueryRowContext(ctx, `SELECT type, pk FROM pragma_table_info('abuse_signals') WHERE name='id'`).Scan(&idType, &idPK); err != nil {
		return fmt.Errorf("inspect abuse_signals primary identity: %w", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT type, "notnull" FROM pragma_table_info('abuse_signals') WHERE name='remote_ip'`).Scan(&ipType, &ipNotNull); err != nil {
		return fmt.Errorf("inspect abuse_signals IP column: %w", err)
	}
	if !strings.EqualFold(idType, "INTEGER") || idPK != 1 || !strings.EqualFold(ipType, "TEXT") || ipNotNull != 1 {
		return fmt.Errorf("maintenance target abuse_signals differs from required ID/IP column shape")
	}
	// Verify the complete physical target shape: a migration marker and the
	// ID/IP pair cannot certify that an out-of-band rebuild retained the other
	// evidence columns needed by the running faucet.
	if err := s.verifyAbuseMaintenanceTargetColumns6203(ctx); err != nil {
		return err
	}
	if err := s.verifyAbuseMaintenanceAutoincrement6219(ctx); err != nil {
		return err
	}
	if err := s.verifyAbuseMaintenanceSequence6299(ctx); err != nil {
		return err
	}
	if err := s.verifyAbuseMaintenanceDefaults6239(ctx); err != nil {
		return err
	}
	if err := s.verifyAbuseMaintenanceConstraints6242(ctx); err != nil {
		return err
	}
	// Marker 003 is not sufficient proof that anti-abuse lookups remain
	// indexed. A same-named index on the wrong column or with a WHERE
	// predicate is not the physical invariant expected by the faucet.
	if err := s.verifyAbuseMaintenanceIndexes6205(ctx); err != nil {
		return err
	}
	if err := s.verifySignedRecoveryGuards6116(ctx); err != nil {
		return err
	}
	if err := s.verifyHistoricalReceiptGuards6145(ctx); err != nil {
		return err
	}
	if err := s.verifyLegacySecurityGuards6154(ctx); err != nil {
		return err
	}
	if err := s.verifyReconciliationActionIndex6157(ctx); err != nil {
		return err
	}
	return nil
}

// abuseMaintenanceWriterDSN6192 treats the path as an OS filename, not URI
// query parameters, and forbids silent file creation after the preflight.
func abuseMaintenanceWriterDSN6192(path string) string {
	escaped := (&url.URL{Path: path}).EscapedPath()
	return "file:" + escaped + "?mode=rw&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
}

// verifyAbuseMaintenanceIPIndex6202 checks the actual indexed keys instead of
// relying on a migration marker or an index name alone. It deliberately
// permits equivalent SQL whitespace/quoting while rejecting partial/UNIQUE
// substitutes, composite indexes, and expression-based lookalikes.
func (s *Store) verifyAbuseMaintenanceIPIndex6202(ctx context.Context) error {
	return s.verifyAbuseMaintenanceIndexKeys6205(ctx, "idx_abuse_signals_remote_ip", "remote_ip")
}

// verifyAbuseMaintenanceIndexes6205 checks the six index definitions from the
// original abuse migration, without forcing a cosmetic DDL string match.
func (s *Store) verifyAbuseMaintenanceIndexes6205(ctx context.Context) error {
	for _, required := range [][2]string{
		{"idx_abuse_signals_kind", "kind"},
		{"idx_abuse_signals_address", "address"},
		{"idx_abuse_signals_remote_ip", "remote_ip"},
		{"idx_abuse_signals_fingerprint", "fingerprint"},
		{"idx_abuse_signals_claim_id", "claim_id"},
		{"idx_abuse_signals_created_at", "created_at"},
	} {
		if err := s.verifyAbuseMaintenanceIndexKeys6205(ctx, required[0], required[1]); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) verifyAbuseMaintenanceIndexKeys6205(ctx context.Context, indexName, expectedColumn string) error {
	var unique, partial int
	err := s.db.QueryRowContext(ctx, `SELECT "unique", partial FROM pragma_index_list('abuse_signals') WHERE name = ?`, indexName).Scan(&unique, &partial)
	if err != nil {
		return fmt.Errorf("inspect maintenance abuse index %s: %w", indexName, err)
	}
	if unique != 0 || partial != 0 {
		return fmt.Errorf("maintenance abuse index %s has unexpected uniqueness/partial predicate", indexName)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT name, coll, "desc" FROM pragma_index_xinfo(?) WHERE key = 1 ORDER BY seqno`, indexName)
	if err != nil {
		return fmt.Errorf("inspect maintenance abuse index keys %s: %w", indexName, err)
	}
	var names []string
	for rows.Next() {
		var name, collation sql.NullString
		var descending int
		if err = rows.Scan(&name, &collation, &descending); err != nil {
			rows.Close()
			return fmt.Errorf("scan maintenance abuse index keys %s: %w", indexName, err)
		}
		if !strings.EqualFold(collation.String, "BINARY") || descending != 0 {
			rows.Close()
			return fmt.Errorf("maintenance abuse index %s uses unexpected collation/direction", indexName)
		}
		names = append(names, name.String)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate maintenance abuse index keys %s: %w", indexName, err)
	}
	if err = rows.Close(); err != nil {
		return fmt.Errorf("close maintenance abuse index keys %s: %w", indexName, err)
	}
	if len(names) != 1 || !strings.EqualFold(names[0], expectedColumn) {
		return fmt.Errorf("maintenance abuse index %s keys differ from expected %s: %v", indexName, expectedColumn, names)
	}
	return nil
}

// verifyAbuseMaintenanceTargetColumns6203 only checks the physical columns
// defined by the historical 003 migration. It is not a general full-schema
// verifier, and additional columns from later migrations are permitted.
func (s *Store) verifyAbuseMaintenanceTargetColumns6203(ctx context.Context) error {
	type column struct {
		typ         string
		notNull, pk int
	}
	expected := map[string]column{
		"id":          {"INTEGER", 0, 1},
		"kind":        {"TEXT", 1, 0},
		"address":     {"TEXT", 1, 0},
		"remote_ip":   {"TEXT", 1, 0},
		"fingerprint": {"TEXT", 1, 0},
		"user_agent":  {"TEXT", 1, 0},
		"claim_id":    {"TEXT", 1, 0},
		"reason":      {"TEXT", 1, 0},
		"score":       {"INTEGER", 1, 0},
		"created_at":  {"TEXT", 1, 0},
	}
	rows, err := s.db.QueryContext(ctx, `SELECT name, type, "notnull", pk FROM pragma_table_info('abuse_signals')`)
	if err != nil {
		return fmt.Errorf("inspect maintenance abuse evidence columns: %w", err)
	}
	seen := make(map[string]bool, len(expected))
	for rows.Next() {
		var name, typ string
		var notNull, pk int
		if err = rows.Scan(&name, &typ, &notNull, &pk); err != nil {
			rows.Close()
			return fmt.Errorf("scan maintenance abuse evidence column: %w", err)
		}
		name = strings.ToLower(name)
		if want, ok := expected[name]; ok {
			if !strings.EqualFold(typ, want.typ) || notNull != want.notNull || pk != want.pk {
				rows.Close()
				return fmt.Errorf("maintenance abuse evidence column %q has incompatible type/nullability/identity", name)
			}
			seen[name] = true
		}
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate maintenance abuse evidence columns: %w", err)
	}
	if err = rows.Close(); err != nil {
		return fmt.Errorf("close maintenance abuse evidence columns: %w", err)
	}
	for name := range expected {
		if !seen[name] {
			return fmt.Errorf("maintenance abuse evidence column %q is missing", name)
		}
	}
	return nil
}

// verifyAbuseMaintenanceAutoincrement6219 protects the row-ID high-water
// invariant. An out-of-band rebuild with INTEGER PRIMARY KEY but without
// AUTOINCREMENT could recycle the largest deleted ID across preview/apply
// runs, despite PRAGMA table_info reporting an identical PK shape.
// This lexical check is limited to the ID column, ignoring comments and
// strings; it does not claim general semantic schema certification.
func (s *Store) verifyAbuseMaintenanceAutoincrement6219(ctx context.Context) error {
	var ddl string
	if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name='abuse_signals'`).Scan(&ddl); err != nil {
		return fmt.Errorf("read maintenance abuse table DDL: %w", err)
	}
	tokens, err := migrationColumnDefinitionTokens6148(ddl, "id")
	if err != nil {
		return fmt.Errorf("parse maintenance abuse ID definition: %w", err)
	}
	want := []string{"INTEGER", "PRIMARY", "KEY", "AUTOINCREMENT"}
	if len(tokens) != len(want)+1 || !migrationIdentifierMatches6148(tokens[0], "id") {
		return fmt.Errorf("maintenance abuse ID definition differs from AUTOINCREMENT primary key")
	}
	for i, t := range want {
		if tokens[i+1] != t {
			return fmt.Errorf("maintenance abuse ID definition differs from AUTOINCREMENT primary key")
		}
	}
	return nil
}
