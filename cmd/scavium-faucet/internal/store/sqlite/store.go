// Package sqlite provides a SQLite-backed faucet persistence implementation.
package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"math/big"
	"net/url"
	"os"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/ethereum/go-ethereum/common"
	_ "modernc.org/sqlite"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/migrations"
)

var _ domain.ClaimStore = (*Store)(nil)
var _ domain.DailyBudgetStore = (*Store)(nil)
var _ domain.RateLimiter = (*Store)(nil)
var _ domain.AbuseSignalRecorder = (*Store)(nil)
var _ domain.AbuseSignalCounter = (*Store)(nil)
var _ domain.AbuseSignalDistinctCounter = (*Store)(nil)
var _ domain.AbuseSignalPruner = (*Store)(nil)
var _ domain.AbuseSignalReporter = (*Store)(nil)
var _ domain.QueueStore = (*Store)(nil)
var _ domain.RuntimePolicyStore = (*Store)(nil)
var _ domain.CampaignStore = (*Store)(nil)

// rollbackImmediateConnection4951 is used by the three manual BEGIN IMMEDIATE
// claim writers. A failed COMMIT can leave SQLite's underlying transaction
// open even when the caller has received an error. The rollback must run on
// the pinned connection, not on the pool. If SQLite refuses the rollback, the
// connection is unsafe to reuse: tell database/sql to discard its driver
// connection instead of handing an unknown transaction state to another claim.
func rollbackImmediateConnection4951(conn *sql.Conn) {
	if conn == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := conn.ExecContext(ctx, `ROLLBACK`); err != nil {
		// A missing transaction is harmless, but an actual failed cleanup
		// cannot be distinguished reliably from an interrupted rollback.
		// Discard conservatively. Raw propagates ErrBadConn to database/sql.
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	}
}

// ErrNotFound reports that the requested record does not exist.
var ErrNotFound = domain.ErrNotFound

// ErrAuthorityRevalidationRequired prevents activation of automatically approved
// wallet tokens until a fresh on-chain authority gate is implemented.
var ErrAuthorityRevalidationRequired = errors.New("on-chain authority revalidation required before token activation")

// ErrVerifiedTokenIdentityImmutable protects the authority binding recorded at approval.
var ErrVerifiedTokenIdentityImmutable = errors.New("on-chain verified token identity cannot be changed")

// Store persists faucet state in SQLite and implements the domain store contracts.
type Store struct {
	db              *sql.DB
	broadcastLockMu sync.Mutex
	broadcastLock   *os.File
}

// Open opens a SQLite database file and applies embedded migrations.
// WAL mode and a 5-second busy timeout are enabled to allow concurrent access
// from the HTTP handler and the background worker without SQLITE_BUSY errors.
//
// The path argument may include SQLite URI query parameters. This is used by
// tests to opt into faster temporary-database pragmas without weakening the
// production default DSN.
func Open(path string) (*Store, error) {
	dsn := sqliteDSN(path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	store := &Store{db: db}
	if err := store.Migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func sqliteDSN(path string) string {
	// A literal # in a filesystem path must be percent-escaped. Otherwise
	// SQLite treats it as a URI fragment and opens a different database.
	// Preserve the existing optional SQLite query-parameter contract.
	filePath, customQuery, hasQuery := strings.Cut(path, "?")
	// Keep the historical file:/absolute/path DSN contract. url.URL.String
	// renders file:///absolute/path, which is accepted by SQLite but breaks
	// callers and regression tests relying on the existing DSN representation.
	// Escaping only the path prevents # and % from changing URI semantics.
	escapedPath := (&url.URL{Path: filePath}).EscapedPath()
	dsn := "file:" + escapedPath
	if hasQuery {
		dsn += "?" + customQuery + "&"
	} else {
		dsn += "?"
	}
	return dsn + "_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
}

// New wraps an existing sql.DB as a faucet Store.
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// Close refuses to close a Store owning an active network submission. Closing
// the OS lock before EndSignedBroadcast would make a live RPC indistinguishable
// from a crashed sender, allowing a recovery process to clear its durable
// marker. The caller must wait for the RPC to return and end its window first.
// After a process crash the kernel releases the lock automatically, while the
// SQLite marker remains for evidence-based recovery.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return errors.New("nil sqlite store")
	}
	s.broadcastLockMu.Lock()
	defer s.broadcastLockMu.Unlock()
	if s.broadcastLock != nil {
		return errors.New("cannot close sqlite store during active signed RPC broadcast")
	}
	return s.db.Close()
}

// Ping verifies that the database connection is usable.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// PingQueue verifies that queue-related request columns are accessible.
func (s *Store) PingQueue(ctx context.Context) error {
	// Iter1820: readiness is a schema/accessibility probe, not a scheduler.
	// Comparing next_attempt_at via julianday() could silently misclassify
	// nanosecond deadlines; COUNT(*) also scans the queue unnecessarily.
	// This zero-row query verifies both required columns even for an empty queue
	// without changing claim eligibility or consuming a reservation.
	rows, err := s.db.QueryContext(ctx, `SELECT status, next_attempt_at FROM requests LIMIT 0`)
	if err != nil {
		return err
	}
	return rows.Close()
}

// Migrate applies pending embedded schema migrations in lexical order.
func (s *Store) Migrate(ctx context.Context) error {
	// Ensure migration-tracking table exists before running any migrations.
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			name       TEXT PRIMARY KEY,
			applied_at TEXT NOT NULL
		)
	`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		var count int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name = ?`, name).Scan(&count); err != nil {
			return fmt.Errorf("check migration %s: %w", name, err)
		}
		if count > 0 {
			continue // already applied
		}

		sqlText, err := fs.ReadFile(migrations.FS, name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		if err := s.applyMigration(ctx, name, string(sqlText)); err != nil {
			return err
		}
	}

	// Iter6116: marker-only checks silently accepted missing signed-payout
	// recovery guards after a partial external schema repair. Do not repair
	// them by fabricating history; refuse to open until the schema is restored.
	if err := s.verifySignedRecoveryGuards6116(ctx); err != nil {
		return err
	}
	// Iter6145: a completed administrative or owner receipt migration also
	// requires its actual persisted trigger body; a same-name no-op is drift.
	if err := s.verifyHistoricalReceiptGuards6145(ctx); err != nil {
		return err
	}
	// Iter6154: earlier versioned-payout, receipt and audit fences must
	// also match their historical DDL, not just migration marker names.
	if err := s.verifyOwnerCatalogGuards6569(ctx); err != nil {
		return err
	}
	if err := s.verifyLegacySecurityGuards6154(ctx); err != nil {
		return err
	}
	// Iter6157: protect the historical one-shot reconciliation constraint.
	if err := s.verifyReconciliationActionIndex6157(ctx); err != nil {
		return err
	}
	// Iter6227: physical anti-abuse indexes must remain intact on ordinary
	// production Open, not only in the separate IP maintenance preflight.
	// A recorded migration 003 is not proof of installed index keys or order.
	if err := s.verifyAbuseMaintenanceIndexes6205(ctx); err != nil {
		return fmt.Errorf("verify production abuse indexes: %w", err)
	}
	// Iter6229: the index names can survive an out-of-band rebuild that
	// drops column evidence or removes AUTOINCREMENT from the high-water ID.
	// Reuse the read-only, strict shape checks already established by the
	// maintenance preflight; never silently repair a completed migration.
	if err := s.verifyAbuseMaintenanceTargetColumns6203(ctx); err != nil {
		return fmt.Errorf("verify production abuse columns: %w", err)
	}
	if err := s.verifyAbuseMaintenanceAutoincrement6219(ctx); err != nil {
		return fmt.Errorf("verify production abuse identity: %w", err)
	}
	// Iter6239: the migration 003 defaults are as important as column types.
	// Out-of-band rebuilds must not silently inject a different IP or score.
	if err := s.verifyAbuseMaintenanceDefaults6239(ctx); err != nil {
		return fmt.Errorf("verify production abuse defaults: %w", err)
	}
	// Iter6242: extra UNIQUE/FK constraints can silently prevent new evidence.
	if err := s.verifyAbuseMaintenanceConstraints6242(ctx); err != nil {
		return fmt.Errorf("verify production abuse constraints: %w", err)
	}
	// Iter6488.16: never start on a database with missing operator quarantine
	// guards; a replay could otherwise bypass permanent incident containment.
	if err := s.VerifyOperatorQuarantineGuards6488_16(ctx); err != nil {
		return fmt.Errorf("verify operator quarantine guards: %w", err)
	}

	return s.verifyOwner6572Schema(ctx)
}

// verifySignedRecoveryGuards6116 validates the critical signed-payout SQL
// barriers introduced in 096-101. A recorded migration without its trigger
// must not be interpreted as a complete upgrade.
// Recovery guards are checked against the embedded migration DDL, not just
// their names. An out-of-band trigger with an identical name but a harmless
// body must not silently disable the signed payout fences. This is a schema
// drift check, not an external cryptographic attestation.
func (s *Store) verifySignedRecoveryGuards6116(ctx context.Context) error {
	guards := [...]struct{ filename, name string }{
		{"096_signed_journal_versioned_replace_guard.sql", "trg_signed_journal_versioned_no_replace_096"},
		{"097_approval_snapshot_replace_guard.sql", "trg_approval_snapshot_no_replace_097"},
		{"098_versioned_signed_claim_replace_guard.sql", "trg_versioned_signed_claim_no_replace_098"},
		{"099_signed_journal_update_replace_collision_guard.sql", "trg_signed_journal_update_replace_collision_099"},
		{"100_versioned_claim_update_replace_collision_guard.sql", "trg_versioned_claim_update_replace_collision_100"},
		{"101_journaled_claim_identity_immutable.sql", "trg_journaled_claim_identity_immutable_101"},
	}
	for _, guard := range guards {
		var installed string
		if err := s.db.QueryRowContext(ctx,
			`SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?`, guard.name).Scan(&installed); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("signed recovery schema missing required trigger %s", guard.name)
			}
			return fmt.Errorf("verify signed recovery guard %s: %w", guard.name, err)
		}
		embedded, err := fs.ReadFile(migrations.FS, guard.filename)
		if err != nil {
			return fmt.Errorf("read signed recovery guard %s: %w", guard.name, err)
		}
		want, err := migrationTriggerTokens6131(string(embedded))
		if err != nil {
			return fmt.Errorf("parse expected signed recovery guard %s: %w", guard.name, err)
		}
		got, err := migrationTriggerTokens6131(installed)
		if err != nil {
			return fmt.Errorf("parse installed signed recovery guard %s: %w", guard.name, err)
		}
		if len(got) != len(want) {
			return fmt.Errorf("signed recovery schema trigger definition mismatch %s", guard.name)
		}
		for i := range want {
			if got[i] != want[i] {
				return fmt.Errorf("signed recovery schema trigger definition mismatch %s", guard.name)
			}
		}
	}
	if err := s.verifySignedUnresolvedIndex6135(ctx); err != nil {
		return err
	}
	return nil
}

// verifySignedUnresolvedIndex6135 checks the unique partial index that
// enforces a single unresolved signed transaction across all SQLite writers.
// A recorded 012/013 migration is insufficient when the index was removed or
// replaced with a non-unique one under the same name.
func (s *Store) verifySignedUnresolvedIndex6135(ctx context.Context) error {
	const name = "idx_signed_attempts_single_unresolved"
	var installed string
	if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='index' AND name=?`, name).Scan(&installed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("signed recovery schema missing required index %s", name)
		}
		return fmt.Errorf("inspect signed recovery index %s: %w", name, err)
	}
	embedded, err := fs.ReadFile(migrations.FS, "013_repair_single_unresolved_signed_attempt.sql")
	if err != nil {
		return fmt.Errorf("read signed recovery index %s: %w", name, err)
	}
	want, err := migrationDDLTokens6132(string(embedded))
	if err != nil {
		return fmt.Errorf("parse expected signed recovery index %s: %w", name, err)
	}
	got, err := migrationDDLTokens6132(installed)
	if err != nil {
		return fmt.Errorf("parse installed signed recovery index %s: %w", name, err)
	}
	// SQLite removes IF NOT EXISTS from persisted index SQL.
	if len(want) > 6 && want[0] == "CREATE" && want[1] == "UNIQUE" && want[2] == "INDEX" && want[3] == "IF" && want[4] == "NOT" && want[5] == "EXISTS" {
		want = append(want[:3], want[6:]...)
	}
	if len(got) != len(want) {
		return fmt.Errorf("signed recovery index definition mismatch %s", name)
	}
	for i := range want {
		if got[i] != want[i] {
			return fmt.Errorf("signed recovery index definition mismatch %s", name)
		}
	}
	return nil
}

// migrationTriggerTokens6131 compares SQLite trigger DDL lexically: it ignores
// formatting and SQL comments while keeping identifiers and literal values as
// separate tokens. This avoids relying on fragile strings.Fields comparisons
// or comparing only names. The embedded 096-101 migrations each define one
// CREATE TRIGGER. Trailing semicolons are not retained by sqlite_master.
func migrationTriggerTokens6131(input string) ([]string, error) {
	tokens, err := migrationDDLTokens6132(input)
	if err != nil {
		return nil, err
	}
	if len(tokens) < 3 || tokens[0] != "CREATE" || tokens[1] != "TRIGGER" {
		return nil, errors.New("expected CREATE TRIGGER SQL")
	}
	// SQLite strips IF NOT EXISTS from the stored trigger DDL.
	if len(tokens) >= 6 && tokens[2] == "IF" && tokens[3] == "NOT" && tokens[4] == "EXISTS" {
		tokens = append(tokens[:2], tokens[5:]...)
	}
	return tokens, nil
}

// Tokenize DDL without treating SQL comments and literals as executable
// constraints. Preserving token boundaries prevents substring-based checks
// from being spoofed by text in a DEFAULT value or a preceding comment.
func migrationDDLTokens6132(input string) ([]string, error) {
	tokens := make([]string, 0, 100)
	for i := 0; i < len(input); {
		c := input[i]
		if c == ' ' || c == '\n' || c == '\r' || c == '\t' {
			i++
			continue
		}
		if i+1 < len(input) && c == '-' && input[i+1] == '-' {
			i += 2
			for i < len(input) && input[i] != '\n' {
				i++
			}
			continue
		}
		if i+1 < len(input) && c == '/' && input[i+1] == '*' {
			end := strings.Index(input[i+2:], "*/")
			if end == -1 {
				return nil, errors.New("unterminated trigger SQL comment")
			}
			i += end + 4
			continue
		}
		if c == '\'' || c == '"' || c == '`' || c == '[' {
			start := i
			end := c
			if c == '[' {
				end = ']'
			}
			i++
			done := false
			for i < len(input) {
				if input[i] == end {
					i++
					if end != ']' && i < len(input) && input[i] == end {
						i++
						continue
					}
					done = true
					break
				}
				i++
			}
			if !done {
				return nil, errors.New("unterminated quoted trigger SQL")
			}
			tokens = append(tokens, input[start:i])
			continue
		}
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' {
			start := i
			for i < len(input) {
				x := input[i]
				if x >= 'A' && x <= 'Z' || x >= 'a' && x <= 'z' || x >= '0' && x <= '9' || x == '_' {
					i++
				} else {
					break
				}
			}
			tokens = append(tokens, strings.ToUpper(input[start:i]))
			continue
		}
		tokens = append(tokens, string(c))
		i++
	}
	for len(tokens) > 0 && tokens[len(tokens)-1] == ";" {
		tokens = tokens[:len(tokens)-1]
	}
	return tokens, nil
}

func (s *Store) applyMigration(ctx context.Context, name string, sqlText string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", name, err)
	}
	defer tx.Rollback()

	// Iter6015: claim this migration inside the SAME transaction as its DDL.
	// The first write obtains SQLite's writer reservation and serializes
	// concurrent Open/Migrate processes that both observed a missing marker.
	// A committed peer wins the conflict and this transaction skips its DDL;
	// if our DDL fails, rolling back also removes our provisional marker.
	claim, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(name, applied_at)
		VALUES (?, ?) ON CONFLICT(name) DO NOTHING`, name, formatTime(time.Now().UTC()))
	if err != nil {
		return fmt.Errorf("claim migration %s: %w", name, err)
	}
	inserted, err := claim.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect migration claim %s: %w", name, err)
	}
	if inserted == 0 {
		return nil // another migrator has already committed it
	}

	// Iter2582: SQLite trigger bodies contain internal semicolons. A migration
	// explicitly marked as a single statement must be executed whole; the
	// legacy splitter remains unchanged for existing migrations.
	statements, parseErr := splitMigrationStatementsChecked6117(sqlText)
	if parseErr != nil {
		return fmt.Errorf("parse migration %s: %w", name, parseErr)
	}
	// Iter6121: comments and whitespace are not a successful schema change.
	// Otherwise an empty migration can permanently claim its version marker.
	if len(statements) == 0 {
		return fmt.Errorf("migration %s contains no executable SQL", name)
	}
	if migrationSingleStatement6115(sqlText) {
		statements = []string{sqlText}
	}
	for _, stmt := range statements {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			if isAlreadyAppliedAddColumn(stmt, err) {
				// Iter6119: an existing column can be a mismatched out-of-band
				// definition. Verify its declared shape before treating a
				// duplicate as a safe partial migration repair.
				if shapeErr := verifyDuplicateColumnShape6119(ctx, tx, stmt); shapeErr == nil {
					continue
				} else {
					return fmt.Errorf("apply migration %s: incompatible pre-existing column in %q: %w", name, stmt, shapeErr)
				}
			}
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %s: %w", name, err)
	}
	return nil
}

// migrationSingleStatement6115 recognizes opt-in markers only in actual SQL
// line comments (including those after preceding DDL, as in migration 057).
// A quoted text payload cannot impersonate the directive.
func migrationSingleStatement6115(sqlText string) bool {
	const (
		normal = iota
		single
		double
		backtick
		bracket
		block
	)
	state := normal
	for i := 0; i < len(sqlText); i++ {
		c := sqlText[i]
		next := byte(0)
		if i+1 < len(sqlText) {
			next = sqlText[i+1]
		}
		switch state {
		case block:
			if c == '*' && next == '/' {
				state = normal
				i++
			}
		case single, double, backtick:
			q := byte('\'')
			if state == double {
				q = '"'
			} else if state == backtick {
				q = '`'
			}
			if c == q {
				if next == q {
					i++
				} else {
					state = normal
				}
			}
		case bracket:
			if c == ']' {
				state = normal
			}
		default:
			switch {
			case c == '-' && next == '-':
				end := strings.IndexByte(sqlText[i:], '\n')
				if end < 0 {
					end = len(sqlText) - i
				}
				if strings.TrimSpace(sqlText[i:i+end]) == "-- migration:single-statement" {
					return true
				}
				i += end - 1
			case c == '/' && next == '*':
				state = block
				i++
			case c == '\'':
				state = single
			case c == '"':
				state = double
			case c == '`':
				state = backtick
			case c == '[':
				state = bracket
			}
		}
	}
	return false
}

// splitMigrationStatements respects quoted strings/identifiers and both SQL
// comment forms. Splitting on raw semicolons used to corrupt strings in data
// migrations and could mark a partially parsed migration as applied.
// Trigger bodies remain explicitly opted into the single-statement protocol.
func splitMigrationStatements(sqlText string) []string {
	statements, _ := splitMigrationStatementsChecked6117(sqlText)
	return statements
}

// The checked path is used by migrations so unfinished comments or strings
// cannot turn a partially executed script into a committed schema marker.
func splitMigrationStatementsChecked6117(sqlText string) ([]string, error) {
	const (
		normal = iota
		singleQuote
		doubleQuote
		backtickQuote
		bracketQuote
		lineComment
		blockComment
	)
	state := normal
	var statement strings.Builder
	result := make([]string, 0, 4)
	flush := func() {
		if s := strings.TrimSpace(statement.String()); s != "" {
			result = append(result, s)
		}
		statement.Reset()
	}
	for i := 0; i < len(sqlText); i++ {
		ch := sqlText[i]
		next := byte(0)
		if i+1 < len(sqlText) {
			next = sqlText[i+1]
		}
		switch state {
		case lineComment:
			if ch == '\n' {
				statement.WriteByte('\n')
				state = normal
			}
		case blockComment:
			if ch == '*' && next == '/' {
				i++
				statement.WriteByte(' ')
				state = normal
			}
		case singleQuote, doubleQuote, backtickQuote:
			statement.WriteByte(ch)
			quote := byte('\'')
			if state == doubleQuote {
				quote = '"'
			} else if state == backtickQuote {
				quote = '`'
			}
			if ch == quote {
				if next == quote { // SQLite escapes quotes by doubling.
					statement.WriteByte(next)
					i++
				} else {
					state = normal
				}
			}
		case bracketQuote:
			statement.WriteByte(ch)
			if ch == ']' {
				state = normal
			}
		default:
			switch {
			case ch == '-' && next == '-':
				state = lineComment
				statement.WriteByte(' ')
				i++
			case ch == '/' && next == '*':
				state = blockComment
				statement.WriteByte(' ')
				i++
			case ch == '\'':
				state = singleQuote
				statement.WriteByte(ch)
			case ch == '"':
				state = doubleQuote
				statement.WriteByte(ch)
			case ch == '`':
				state = backtickQuote
				statement.WriteByte(ch)
			case ch == '[':
				state = bracketQuote
				statement.WriteByte(ch)
			case ch == ';':
				flush()
			default:
				statement.WriteByte(ch)
			}
		}
	}
	if state != normal && state != lineComment {
		return nil, fmt.Errorf("unterminated quoted literal or block comment in migration SQL")
	}
	flush()
	return result, nil
}

// verifyDuplicateColumnShape6119 allows the historical partial-upgrade
// repair path only when SQLite reports the same column type, nullability and
// simple DEFAULT expression that the intended ADD COLUMN declares. All
// embedded migrations currently use unquoted table/column names and simple
// defaults; unsupported shapes fail closed rather than inventing a repair.
func verifyDuplicateColumnShape6119(ctx context.Context, tx *sql.Tx, stmt string) error {
	// Iter6167: use SQL tokens rather than strings.Fields. The latter splits
	// a quoted DEFAULT with spaces and can treat CHECK text inside a literal
	// as an executable column constraint. Unknown ADD COLUMN shapes fail
	// closed; this deliberately is not an arbitrary SQL expression parser.
	fields, err := migrationDDLTokens6132(stmt)
	if err != nil {
		return fmt.Errorf("tokenize ADD COLUMN: %w", err)
	}
	if len(fields) < 7 || fields[0] != "ALTER" || fields[1] != "TABLE" || fields[3] != "ADD" || fields[4] != "COLUMN" {
		return errors.New("unsupported add-column syntax")
	}
	tableName, columnName, columnType := fields[2], fields[5], fields[6]
	var expectedNotNull bool
	var expectedDefault sql.NullString
	var checks [][]string
	for i := 7; i < len(fields); {
		switch fields[i] {
		case "NOT":
			if expectedNotNull || i+1 >= len(fields) || fields[i+1] != "NULL" {
				return errors.New("unsupported NOT NULL constraint")
			}
			expectedNotNull = true
			i += 2
		case "DEFAULT":
			if expectedDefault.Valid {
				return errors.New("duplicate DEFAULT expression")
			}
			var next int
			expectedDefault, next, err = migrationDefaultLiteral6182(fields, i+1)
			if err != nil {
				return fmt.Errorf("parse column DEFAULT: %w", err)
			}
			i = next
		case "CHECK":
			if i+1 >= len(fields) || fields[i+1] != "(" {
				return errors.New("malformed column CHECK")
			}
			start, depth := i, 0
			i++ // skip CHECK; count balanced parentheses from its opening token
			for i < len(fields) {
				switch fields[i] {
				case "(":
					depth++
				case ")":
					depth--
				}
				i++
				if depth < 0 {
					return errors.New("unbalanced column CHECK")
				}
				if depth == 0 {
					break
				}
			}
			if depth != 0 {
				return errors.New("unterminated column CHECK")
			}
			checks = append(checks, fields[start:i])
		default:
			return fmt.Errorf("unsupported ADD COLUMN modifier %q", fields[i])
		}
	}
	var actualType string
	var actualNotNull int
	var actualDefault sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT type, "notnull", dflt_value FROM pragma_table_info(?) WHERE name=? COLLATE NOCASE`, tableName, columnName).Scan(&actualType, &actualNotNull, &actualDefault)
	if err != nil {
		return fmt.Errorf("inspect existing column %s.%s: %w", tableName, columnName, err)
	}
	if !strings.EqualFold(actualType, columnType) || (actualNotNull != 0) != expectedNotNull || !migrationDefaultsMatch6182(expectedDefault, actualDefault) {
		return fmt.Errorf("column %s.%s differs: expected type=%q not-null=%t default=%v, got type=%q not-null=%d default=%v", tableName, columnName, columnType, expectedNotNull, expectedDefault, actualType, actualNotNull, actualDefault)
	}
	if len(checks) == 0 {
		return nil
	}
	var createSQL string
	if err := tx.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name=? COLLATE NOCASE`, tableName).Scan(&createSQL); err != nil {
		return fmt.Errorf("inspect CHECK on table %s: %w", tableName, err)
	}
	tokens, err := migrationColumnDefinitionTokens6148(createSQL, columnName)
	if err != nil {
		return fmt.Errorf("parse column DDL %s.%s: %w", tableName, columnName, err)
	}
	for _, want := range checks {
		found := false
		for j := 0; j+len(want) <= len(tokens); j++ {
			match := true
			for k := range want {
				if tokens[j+k] != want[k] {
					match = false
					break
				}
			}
			if match {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("column %s.%s is missing required CHECK %s", tableName, columnName, strings.Join(want, " "))
		}
	}
	return nil
}

func isAlreadyAppliedAddColumn(stmt string, err error) bool {
	if err == nil {
		return false
	}
	normalized := strings.ToUpper(strings.Join(strings.Fields(stmt), " "))
	if !strings.HasPrefix(normalized, "ALTER TABLE ") || !strings.Contains(normalized, " ADD COLUMN ") {
		return false
	}
	errText := strings.ToLower(err.Error())
	return strings.Contains(errText, "duplicate column name")
}

// RecordAbuseSignal persists a production-safe anti-abuse signal.  Signal
// writes are intentionally best-effort at the service layer, but this method
// returns errors so tests and future admin tooling can surface storage issues.
func (s *Store) RecordAbuseSignal(ctx context.Context, signal domain.AbuseSignal) error {
	if signal.Kind == "" {
		return errors.New("abuse signal kind is required")
	}
	if signal.CreatedAt.IsZero() {
		signal.CreatedAt = time.Now().UTC()
	}
	address := ""
	if signal.Address != (common.Address{}) {
		address = signal.Address.Hex()
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO abuse_signals (
			kind, address, remote_ip, fingerprint, user_agent, claim_id, reason, score, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		string(signal.Kind),
		address,
		canonicalAbuseSignalIP6160(signal.RemoteIP),
		strings.TrimSpace(signal.Fingerprint),
		strings.TrimSpace(signal.UserAgent),
		strings.TrimSpace(signal.ClaimID),
		strings.TrimSpace(signal.Reason),
		signal.Score,
		formatTime(signal.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("record abuse signal: %w", err)
	}
	return nil
}

// CountRecentAbuseSignals returns a scoped count of abuse signals after the
// filter's Since timestamp.  Empty key fields are ignored so callers can count
// by IP, address, or fingerprint without exposing raw signal rows.
func (s *Store) CountRecentAbuseSignals(ctx context.Context, filter domain.AbuseSignalFilter) (int, error) {
	clauses, args, ok := abuseSignalWhere(filter)
	if !ok {
		return 0, nil
	}
	query := "SELECT COUNT(*) FROM abuse_signals WHERE " + strings.Join(clauses, " AND ")
	var count int
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count recent abuse signals: %w", err)
	}
	return count, nil
}

func (s *Store) CountDistinctRecentAbuseSignalValues(ctx context.Context, filter domain.AbuseSignalFilter, field string) (int, error) {
	column := ""
	switch field {
	case "address":
		column = "address"
	case "remote_ip":
		column = "remote_ip"
	case "fingerprint":
		column = "fingerprint"
	default:
		return 0, fmt.Errorf("unsupported abuse signal distinct field %q", field)
	}
	clauses, args, ok := abuseSignalWhere(filter)
	if !ok {
		return 0, nil
	}
	clauses = append(clauses, column+" <> ''")
	query := "SELECT COUNT(DISTINCT " + column + ") FROM abuse_signals WHERE " + strings.Join(clauses, " AND ")
	var count int
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count distinct recent abuse signal values: %w", err)
	}
	return count, nil
}

func abuseSignalWhere(filter domain.AbuseSignalFilter) ([]string, []any, bool) {
	if filter.Since.IsZero() || len(filter.Kinds) == 0 {
		return nil, nil, false
	}
	clauses := []string{"created_at >= ?"}
	args := []any{formatTime(filter.Since.UTC())}
	kindPlaceholders := make([]string, 0, len(filter.Kinds))
	for _, kind := range filter.Kinds {
		if kind == "" {
			continue
		}
		kindPlaceholders = append(kindPlaceholders, "?")
		args = append(args, string(kind))
	}
	if len(kindPlaceholders) == 0 {
		return nil, nil, false
	}
	clauses = append(clauses, "kind IN ("+strings.Join(kindPlaceholders, ",")+")")
	if remoteIP := strings.TrimSpace(filter.RemoteIP); remoteIP != "" {
		canonical := canonicalAbuseSignalIP6160(remoteIP)
		if canonical != remoteIP {
			// Preserve an exact-match path for historical noncanonical rows
			// while all new writes use one canonical IP identity.
			clauses = append(clauses, "remote_ip IN (?, ?)")
			args = append(args, canonical, remoteIP)
		} else {
			clauses = append(clauses, "remote_ip = ?")
			args = append(args, canonical)
		}
	}
	if filter.Address != (common.Address{}) {
		clauses = append(clauses, "address = ?")
		args = append(args, filter.Address.Hex())
	}
	if fingerprint := strings.TrimSpace(filter.Fingerprint); fingerprint != "" {
		clauses = append(clauses, "fingerprint = ?")
		args = append(args, fingerprint)
	}
	if len(clauses) <= 2 {
		return nil, nil, false
	}
	return clauses, args, true
}

// ListAbuseSignals returns recent abuse signals for tests and future admin
// diagnostics.  It is deliberately not exposed on the public API.
func (s *Store) ListAbuseSignals(ctx context.Context, limit int) ([]domain.AbuseSignal, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, kind, address, remote_ip, fingerprint, user_agent, claim_id, reason, score, created_at
		FROM abuse_signals
		ORDER BY id ASC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list abuse signals: %w", err)
	}
	defer rows.Close()

	var out []domain.AbuseSignal
	for rows.Next() {
		var signal domain.AbuseSignal
		var kind, address, createdAt string
		if err := rows.Scan(
			&signal.ID,
			&kind,
			&address,
			&signal.RemoteIP,
			&signal.Fingerprint,
			&signal.UserAgent,
			&signal.ClaimID,
			&signal.Reason,
			&signal.Score,
			&createdAt,
		); err != nil {
			return nil, err
		}
		signal.Kind = domain.AbuseSignalKind(kind)
		if address != "" {
			signal.Address = common.HexToAddress(address)
		}
		created, err := parseTime(createdAt)
		if err != nil {
			return nil, fmt.Errorf("invalid abuse signal created_at: %w", err)
		}
		signal.CreatedAt = created
		out = append(out, signal)
	}
	return out, rows.Err()
}

// PruneAbuseSignals removes abuse signals older than olderThan.  Retention is
// intentionally keyed by created_at so operational cleanup never touches claim
// or transaction records.
func (s *Store) PruneAbuseSignals(ctx context.Context, olderThan time.Time) (int64, error) {
	if olderThan.IsZero() {
		return 0, errors.New("abuse signal prune cutoff is required")
	}
	result, err := s.db.ExecContext(ctx, `DELETE FROM abuse_signals WHERE created_at < ?`, formatTime(olderThan.UTC()))
	if err != nil {
		return 0, fmt.Errorf("prune abuse signals: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("prune abuse signals rows affected: %w", err)
	}
	return rows, nil
}

// ListAbuseSignalSummaries returns internal aggregate counts grouped by signal
// kind.  It is designed for operator diagnostics and is not exposed publicly.
func (s *Store) ListAbuseSignalSummaries(ctx context.Context, since time.Time, limit int) ([]domain.AbuseSignalSummary, error) {
	if since.IsZero() {
		return nil, errors.New("abuse signal summary since timestamp is required")
	}
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT kind, COUNT(*) AS count
		FROM abuse_signals
		WHERE created_at >= ?
		GROUP BY kind
		ORDER BY count DESC, kind ASC
		LIMIT ?
	`, formatTime(since.UTC()), limit)
	if err != nil {
		return nil, fmt.Errorf("list abuse signal summaries: %w", err)
	}
	defer rows.Close()

	var summaries []domain.AbuseSignalSummary
	for rows.Next() {
		var summary domain.AbuseSignalSummary
		var kind string
		if err := rows.Scan(&kind, &summary.Count); err != nil {
			return nil, err
		}
		summary.Kind = domain.AbuseSignalKind(kind)
		summaries = append(summaries, summary)
	}
	return summaries, rows.Err()
}

func (s *Store) CreateClaim(ctx context.Context, claim domain.Claim) (domain.Claim, error) {
	return s.CreateClaimWithIdempotency(ctx, claim, "")
}

func sameIdempotentClaimIdentity(existing, requested domain.Claim) bool {
	if existing.Address != requested.Address || existing.TokenID != requested.TokenID ||
		strings.TrimSpace(existing.CampaignID) != strings.TrimSpace(requested.CampaignID) ||
		strings.TrimSpace(existing.InvitationCode) != strings.TrimSpace(requested.InvitationCode) {
		return false
	}
	// A key identifies one payout, not merely one recipient. Reusing it with
	// a different amount or token contract must never return the old claim.
	if existing.TokenType != requested.TokenType || existing.TokenAddress != requested.TokenAddress ||
		existing.TokenDecimals != requested.TokenDecimals {
		return false
	}
	// Insert normalizes a missing amount to zero. Apply the same normalization
	// to idempotent replays so an omitted zero cannot spuriously conflict.
	// Nonzero amounts remain strictly distinguished.
	if existing.AmountWei == nil {
		return requested.AmountWei == nil || requested.AmountWei.Sign() == 0
	}
	if requested.AmountWei == nil {
		return existing.AmountWei.Sign() == 0
	}
	return existing.AmountWei.Cmp(requested.AmountWei) == 0
}

// canonicalClaimKey4603 prevents different callers from persisting or recovering
// an ambiguous key. Empty keys remain valid only for legacy unkeyed writers.
func canonicalClaimKey4603(key string, allowEmpty bool) bool {
	if key == "" {
		return allowEmpty
	}
	if len(key) > 128 || key != strings.TrimSpace(key) {
		return false
	}
	for _, b := range []byte(key) {
		if b < 0x21 || b > 0x7e || b == ',' {
			return false
		}
	}
	return true
}

func (s *Store) CreateClaimWithIdempotency(ctx context.Context, claim domain.Claim, idempotencyKey string) (domain.Claim, error) {
	// Iter4600: a write key must match the canonical recovery key exactly.
	if !canonicalClaimKey4603(idempotencyKey, true) {
		return domain.Claim{}, errors.New("noncanonical claim idempotency key")
	}

	// Iter4587: reject malformed identities and invalid callers before the
	// idempotency lookup; neither may alias an existing payout.
	if s == nil || s.db == nil || ctx == nil {
		return domain.Claim{}, errors.New("claim creation requires sqlite store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	if claim.ID == "" || claim.ID != strings.TrimSpace(claim.ID) {
		return domain.Claim{}, errors.New("claim id must be canonical")
	}
	// Iter3699: invitation identity must also be canonical before persistence;
	// otherwise trimming during INSERT changes the idempotent claim identity.
	// Iter3696: the compatibility writer participates in shared token/campaign
	// accounting. Persisting padded identities would hide claims from scoped
	// budget readers; reject rather than silently normalizing caller input.
	if claim.TokenID != strings.TrimSpace(claim.TokenID) || claim.CampaignID != strings.TrimSpace(claim.CampaignID) || claim.InvitationCode != strings.TrimSpace(claim.InvitationCode) {
		return domain.Claim{}, fmt.Errorf("noncanonical claim accounting identity")
	}
	// Iter3572: this unbudgeted compatibility writer is also reachable from
	// the service when policy budgets are disabled. It must not persist a
	// status the shared reader and budget accounting cannot interpret.
	if !domain.IsValidClaimStatus(claim.Status) {
		return domain.Claim{}, fmt.Errorf("invalid claim status %q", claim.Status)
	}
	if claim.AmountWei != nil && claim.AmountWei.Sign() < 0 {
		return domain.Claim{}, fmt.Errorf("invalid negative claim amount")
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return domain.Claim{}, err
	}
	defer conn.Close() //nolint:errcheck
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return domain.Claim{}, fmt.Errorf("begin idempotent claim tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			rollbackImmediateConnection4951(conn)
		}
	}()
	if idempotencyKey != "" {
		row := conn.QueryRowContext(ctx, `
			SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
			FROM requests WHERE idempotency_key = NULLIF(?, '')
		`, idempotencyKey)
		existing, err := scanClaim(row)
		if err == nil {
			if !sameIdempotentClaimIdentity(existing, claim) {
				return domain.Claim{}, fmt.Errorf("idempotency key already used for a different claim")
			}
			if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
				return domain.Claim{}, fmt.Errorf("commit idempotent claim tx: %w", err)
			}
			committed = true
			return existing, nil
		}
		if !errors.Is(err, ErrNotFound) {
			return domain.Claim{}, err
		}
	}
	// Iter3693: capture the direct writer accounting instant once.
	// A second clock read at INSERT can cross the accounting-day boundary.
	accountingNow3693 := time.Now().UTC()
	if claim.AmountWei == nil {
		claim.AmountWei = big.NewInt(0)
	}
	if claim.CreatedAt.IsZero() {
		claim.CreatedAt = accountingNow3693
	}
	if claim.UpdatedAt.IsZero() {
		claim.UpdatedAt = claim.CreatedAt
	}
	_, err = conn.ExecContext(ctx, `
		INSERT INTO requests (
			id, address, token_id, token_symbol, token_type, token_address, token_decimals,
			amount_wei, status, reason, idempotency_key, campaign_id, invitation_code, created_at, updated_at, accounting_at_3675, signed_payout_reservation_version
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, 1)
	`, claim.ID, claim.Address.Hex(), claim.TokenID, claim.TokenSymbol, string(claim.TokenType),
		tokenAddressHex(claim.TokenAddress), claim.TokenDecimals, claim.AmountWei.String(),
		string(claim.Status), claim.Reason, idempotencyKey, strings.TrimSpace(claim.CampaignID),
		strings.TrimSpace(claim.InvitationCode), formatTime(claim.CreatedAt), formatTime(claim.UpdatedAt), formatTime(accountingNow3693))
	if err != nil {
		return domain.Claim{}, err
	}
	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return domain.Claim{}, fmt.Errorf("commit idempotent claim tx: %w", err)
	}
	committed = true
	return claim, nil
}

// CreateClaimWithIdempotencyAndDailyBudget checks the UTC-day budget and inserts
// the claim in one SQLite write transaction.
func (s *Store) CreateClaimWithIdempotencyAndDailyBudget(ctx context.Context, claim domain.Claim, idempotencyKey string, dayStart, dayEnd time.Time, budgetWei *big.Int, statuses []domain.ClaimStatus) (domain.Claim, *big.Int, bool, error) {
	return s.createClaimWithBudget(ctx, claim, idempotencyKey, "", dayStart, dayEnd, budgetWei, statuses)
}

// CreateClaimWithIdempotencyAndDailyBudgetForToken checks a UTC-day budget scoped
// to the given token_id and inserts the claim in one SQLite write transaction.
func (s *Store) CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, budgetWei *big.Int, statuses []domain.ClaimStatus) (domain.Claim, *big.Int, bool, error) {
	// Iter3631: this public entry point is explicitly token-scoped. Reject
	// blank/whitespace identifiers rather than falling back to global usage.
	// Iter4588: token-scoped accounting must not silently change its key.
	if tokenID == "" || tokenID != strings.TrimSpace(tokenID) {
		return domain.Claim{}, nil, false, fmt.Errorf("canonical token id required for token-scoped budget")
	}
	return s.createClaimWithBudget(ctx, claim, idempotencyKey, tokenID, dayStart, dayEnd, budgetWei, statuses)
}

// CreateClaimWithIdempotencyAndBudgets checks daily and campaign budgets in one
// SQLite write transaction before inserting a claim. It returns exceededReason
// as "daily_budget_exceeded" or "campaign_budget_exceeded" when a budget blocks
// insertion; an empty reason means the returned claim was inserted or reused via
// idempotency.
// effectivePolicyBudgetInTx reads runtime policy overrides under the same SQLite
// write lock as claim creation. A preflight budget may become stale when an
// administrator changes a policy concurrently. The token override takes
// precedence over the global override; absence retains the caller's fallback.
func effectivePolicyBudgetInTx(ctx context.Context, conn *sql.Conn, tokenID string, fallback *big.Int) (*big.Int, error) {
	var tokenValue, globalValue sql.NullString
	err := conn.QueryRowContext(ctx, `SELECT
        (SELECT value FROM runtime_policy WHERE key = ?),
        (SELECT value FROM runtime_policy WHERE key = ?)`,
		runtimePolicyTokenBudgetPrefix+strings.TrimSpace(tokenID), runtimePolicyDailyBudgetWei).Scan(&tokenValue, &globalValue)
	if err != nil {
		return nil, err
	}
	for _, value := range []sql.NullString{tokenValue, globalValue} {
		if !value.Valid {
			continue
		}
		parsed, ok := new(big.Int).SetString(strings.TrimSpace(value.String), 10)
		if !ok || parsed.Sign() < 0 {
			return nil, fmt.Errorf("invalid persisted runtime daily budget")
		}
		return parsed, nil
	}
	return fallback, nil
}

// effectiveCooldownInTx5622 follows the same runtime-policy precedence used
// by the read API, but on the locked database snapshot. Invalid/nonpositive
// overrides preserve the configured fallback (the existing policy contract).
func effectiveCooldownInTx5622(ctx context.Context, conn *sql.Conn, fallback int) (int, error) {
	if fallback < 0 || fallback > domain.MaxCooldownSeconds {
		return 0, fmt.Errorf("invalid cooldown seconds: out of duration range")
	}
	var raw sql.NullString
	if err := conn.QueryRowContext(ctx, `SELECT value FROM runtime_policy WHERE key = ?`, runtimePolicyCooldownSeconds).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fallback, nil
		}
		return 0, err
	}
	if raw.Valid {
		if seconds := parseRuntimePolicyInt(raw.String); seconds > 0 {
			if seconds > domain.MaxCooldownSeconds {
				return 0, fmt.Errorf("invalid runtime cooldown seconds: out of duration range")
			}
			return seconds, nil
		}
	}
	return fallback, nil
}

// effectiveCatalogBudgetInTx returns the current enabled dynamic token budget.
// NULL means the token inherits its configured/global fallback.
func effectiveCatalogBudgetInTx(ctx context.Context, conn *sql.Conn, tokenID string, fallback *big.Int) (*big.Int, error) {
	if strings.TrimSpace(tokenID) == "" {
		return fallback, nil
	}
	var budget sql.NullString
	err := conn.QueryRowContext(ctx, `SELECT daily_budget_wei FROM faucet_tokens WHERE id = ? AND enabled = 1`, strings.TrimSpace(tokenID)).Scan(&budget)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("dynamic token disabled or missing during claim creation")
	}
	if err != nil {
		return nil, err
	}
	if !budget.Valid || strings.TrimSpace(budget.String) == "" {
		return fallback, nil
	}
	value, ok := new(big.Int).SetString(strings.TrimSpace(budget.String), 10)
	if !ok || value.Sign() < 0 {
		return nil, fmt.Errorf("invalid dynamic token daily budget")
	}
	return value, nil
}

func (s *Store) CreateClaimWithIdempotencyAndBudgets(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, dailyBudgetWei *big.Int, campaignID string, campaignBudgetWei *big.Int, statuses []domain.ClaimStatus) (domain.Claim, *big.Int, string, error) {
	return s.createClaimWithBudgets(ctx, claim, idempotencyKey, tokenID, dayStart, dayEnd, dailyBudgetWei, campaignID, campaignBudgetWei, statuses, false, false)
}

// CreateClaimWithCatalogBudget re-reads dynamic token budgets under the claim write lock.
// Static token IDs retain their configuration precedence.
func (s *Store) CreateClaimWithCatalogBudget(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, dailyBudgetWei *big.Int, campaignID string, campaignBudgetWei *big.Int, statuses []domain.ClaimStatus, staticToken bool) (domain.Claim, *big.Int, string, error) {
	return s.createClaimWithBudgetsAndWallet(ctx, claim, idempotencyKey, tokenID, dayStart, dayEnd, dailyBudgetWei, campaignID, campaignBudgetWei, statuses, true, staticToken, "", time.Time{}, 0, true)
}

// CreateClaimWithCatalogBudgetAndCooldown checks the token-scoped cooldown
// under the same BEGIN IMMEDIATE that guards the claim, budget and invitation.
// This also applies when no daily budget is configured.
func (s *Store) CreateClaimWithCatalogBudgetAndCooldown(ctx context.Context, claim domain.Claim, key, tokenID string, dayStart, dayEnd time.Time, budget *big.Int, campaignID string, campaignBudget *big.Int, statuses []domain.ClaimStatus, staticToken bool, baseCooldownSeconds int) (domain.Claim, *big.Int, string, error) {
	return s.createClaimWithBudgetsAndWallet(ctx, claim, key, tokenID, dayStart, dayEnd, budget, campaignID, campaignBudget, statuses, true, staticToken, "", time.Time{}, baseCooldownSeconds, true)
}

// CreateClaimWithWalletChallengeAndCooldown guarantees one-use proof and
// cooldown admission are checked together. No proof is burned on a rejection.
func (s *Store) CreateClaimWithWalletChallengeAndCooldown(ctx context.Context, claim domain.Claim, key, tokenID string, dayStart, dayEnd time.Time, budget *big.Int, campaignID string, campaignBudget *big.Int, statuses []domain.ClaimStatus, staticToken bool, challengeID string, now time.Time, baseCooldownSeconds int) (domain.Claim, *big.Int, string, error) {
	if challengeID == "" || challengeID != strings.TrimSpace(challengeID) || now.IsZero() {
		return domain.Claim{}, nil, "", domain.ErrWalletChallengeInvalid
	}
	return s.createClaimWithBudgetsAndWallet(ctx, claim, key, tokenID, dayStart, dayEnd, budget, campaignID, campaignBudget, statuses, true, staticToken, challengeID, now, baseCooldownSeconds, true)
}

// CreateClaimWithWalletChallenge commits challenge consumption, campaign and
// invitation checks, budgets and claim insertion under one SQLite write lock.
func (s *Store) CreateClaimWithWalletChallenge(ctx context.Context, claim domain.Claim, idempotencyKey, tokenID string, dayStart, dayEnd time.Time, dailyBudgetWei *big.Int, campaignID string, campaignBudgetWei *big.Int, statuses []domain.ClaimStatus, staticToken bool, challengeID string, now time.Time) (domain.Claim, *big.Int, string, error) {
	// This exported writer must never silently fall back to a proofless claim.
	// Non-Wallet claims use the dedicated budget-aware writers instead.
	if challengeID == "" || challengeID != strings.TrimSpace(challengeID) || now.IsZero() {
		return domain.Claim{}, nil, "", domain.ErrWalletChallengeInvalid
	}
	return s.createClaimWithBudgetsAndWallet(ctx, claim, idempotencyKey, tokenID, dayStart, dayEnd, dailyBudgetWei, campaignID, campaignBudgetWei, statuses, true, staticToken, challengeID, now, 0, true)
}

func (s *Store) createClaimWithBudgets(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, dailyBudgetWei *big.Int, campaignID string, campaignBudgetWei *big.Int, statuses []domain.ClaimStatus, resolveCatalog bool, staticToken bool) (domain.Claim, *big.Int, string, error) {
	return s.createClaimWithBudgetsAndWallet(ctx, claim, idempotencyKey, tokenID, dayStart, dayEnd, dailyBudgetWei, campaignID, campaignBudgetWei, statuses, resolveCatalog, staticToken, "", time.Time{}, 0, false)
}

func (s *Store) createClaimWithBudgetsAndWallet(ctx context.Context, claim domain.Claim, idempotencyKey, tokenID string, dayStart, dayEnd time.Time, dailyBudgetWei *big.Int, campaignID string, campaignBudgetWei *big.Int, statuses []domain.ClaimStatus, resolveCatalog, staticToken bool, challengeID string, now time.Time, baseCooldownSeconds int, verifyCatalogSnapshot bool) (domain.Claim, *big.Int, string, error) {
	// Iter4600: a write key must match the canonical recovery key exactly.
	if !canonicalClaimKey4603(idempotencyKey, true) {
		return domain.Claim{}, nil, "invalid_idempotency_key", nil
	}

	// Iter4589: all budget/Wallet writers share the same immutable claim identity.
	if s == nil || s.db == nil || ctx == nil {
		return domain.Claim{}, nil, "invalid_context", errors.New("claim budget writer requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, nil, "invalid_context", err
	}
	// Iter4574: the write path must never reinterpret a challenge or invitation
	// alias after idempotent recovery or before redeeming a code.
	if challengeID != strings.TrimSpace(challengeID) {
		return domain.Claim{}, nil, "invalid_wallet_challenge", nil
	}
	if claim.InvitationCode != strings.TrimSpace(claim.InvitationCode) {
		return domain.Claim{}, nil, "invalid_invitation_code", nil
	}
	// The budget and campaign scope must be the same as the persisted claim.
	// Otherwise callers could account for one token/campaign while inserting
	// a claim for another. Reject before opening the write transaction.
	// Iter3641: approval-time token identity must be canonical on both sides.
	// Otherwise a whitespace-padded persisted token can escape accounting
	// performed by other writers using the canonical catalog identifier.
	if tokenID == "" || tokenID != strings.TrimSpace(tokenID) ||
		claim.TokenID != strings.TrimSpace(claim.TokenID) || tokenID != claim.TokenID {
		return domain.Claim{}, nil, "invalid_token", nil
	}
	// Iter3651: a padded campaign identity must not bypass the canonical
	// campaign accounting key used by other approval writers.
	if campaignID != strings.TrimSpace(campaignID) ||
		claim.CampaignID != strings.TrimSpace(claim.CampaignID) || campaignID != claim.CampaignID {
		return domain.Claim{}, nil, "invalid_campaign", nil
	}
	if claim.ID == "" || claim.ID != strings.TrimSpace(claim.ID) {
		return domain.Claim{}, nil, "invalid_claim", nil
	}
	// Iter3466: status filters are immutable approval evidence. A duplicate
	// or unknown status would create a snapshot that the historical reader
	// correctly rejects, even if the SQL query happened to execute.
	seenStatuses3466 := make(map[domain.ClaimStatus]struct{}, len(statuses))
	for _, status := range statuses {
		if !domain.IsValidClaimStatus(status) {
			return domain.Claim{}, nil, "invalid_budget_statuses", nil
		}
		if _, exists := seenStatuses3466[status]; exists {
			return domain.Claim{}, nil, "invalid_budget_statuses", nil
		}
		seenStatuses3466[status] = struct{}{}
	}
	// Use one transaction timestamp for campaign eligibility, invitation redemption
	// and Wallet challenge expiry. A proof-bearing request already supplies its
	// verified timestamp; proofless writers use the current UTC time.
	transactionNow := now.UTC()
	if transactionNow.IsZero() {
		transactionNow = time.Now().UTC()
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return domain.Claim{}, nil, "", err
	}
	defer conn.Close() //nolint:errcheck

	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return domain.Claim{}, nil, "", fmt.Errorf("begin budget tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			rollbackImmediateConnection4951(conn)
		}
	}()

	if idempotencyKey != "" {
		row := conn.QueryRowContext(ctx, `
			SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
			FROM requests
			WHERE idempotency_key = NULLIF(?, '')
		`, idempotencyKey)
		existing, err := scanClaim(row)
		if err == nil {
			if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
				return domain.Claim{}, nil, "", fmt.Errorf("commit existing idempotent claim: %w", err)
			}
			committed = true
			if !sameIdempotentClaimIdentity(existing, claim) {
				return domain.Claim{}, nil, "idempotency_key_conflict", nil
			}
			return existing, big.NewInt(0), "", nil
		}
		if !errors.Is(err, ErrNotFound) {
			return domain.Claim{}, nil, "", err
		}
	}

	// Iter3508: a new approval must persist a known state, even when the
	// effective cap is zero and no status membership check would run.
	if !domain.IsValidClaimStatus(claim.Status) {
		return domain.Claim{}, nil, "invalid_claim_status", nil
	}

	// Iter3473: the structural accounting window is required for a NEW
	// approval, not for returning an already committed idempotent result.
	// Keep the identity check above, but do not require a replay caller to
	// reconstruct a historical budget window that is already persisted.
	if dayStart.IsZero() || dayEnd.IsZero() || !dayStart.Before(dayEnd) {
		return domain.Claim{}, nil, "invalid_budget_window", nil
	}
	// Iter3472: an idempotent replay returns the already persisted approval
	// without making a new budget decision. Check the current approval-time
	// window only after the replay lookup: otherwise a retry after midnight
	// (or a delayed retry using the original window) incorrectly fails despite
	// the original request having been committed successfully.
	if transactionNow.Before(dayStart) || !transactionNow.Before(dayEnd) {
		return domain.Claim{}, nil, "invalid_budget_window", nil
	}
	// Iter3488: a caller-controlled future creation timestamp would place a
	// newly approved claim outside the consumption window, allowing later
	// budget checks to overlook it. Historical timestamps are retained for
	// compatibility, but future timestamps cannot authorize a new approval.
	if !claim.CreatedAt.IsZero() && claim.CreatedAt.After(transactionNow) {
		return domain.Claim{}, nil, "invalid_claim_timestamp", nil
	}
	// Iter3680: independent approval accounting permits historical CreatedAt.

	var capturedCampaignScope, capturedCampaignToken string
	var capturedCampaignStart, capturedCampaignEnd interface{}
	capturedEligibility := "none"
	// Revalidate campaign eligibility under the same SQLite write lock used
	// for budget accounting and claim creation. Preflight may have raced with
	// an administrator disabling the campaign or changing its scope.
	campaignID = strings.TrimSpace(campaignID)
	if campaignID != "" {
		var scope, campaignToken string
		var currentCampaignBudget sql.NullString
		var enabled int
		var startsAt, endsAt sql.NullString
		err := conn.QueryRowContext(ctx, `SELECT scope, token_id, enabled, starts_at, ends_at, budget_wei FROM campaigns WHERE id = ?`, campaignID).Scan(&scope, &campaignToken, &enabled, &startsAt, &endsAt, &currentCampaignBudget)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Claim{}, nil, "invalid_campaign", nil
		}
		if err != nil {
			return domain.Claim{}, nil, "", err
		}
		valid := enabled == 1 && (campaignToken == "" || campaignToken == claim.TokenID)
		if startsAt.Valid {
			start, err := parseTime(startsAt.String)
			if err != nil {
				return domain.Claim{}, nil, "", err
			}
			valid = valid && !transactionNow.Before(start)
		}
		if endsAt.Valid {
			end, err := parseTime(endsAt.String)
			if err != nil {
				return domain.Claim{}, nil, "", err
			}
			valid = valid && transactionNow.Before(end)
		}
		switch scope {
		case "public":
			valid = valid && strings.TrimSpace(claim.InvitationCode) == ""
		case "invite":
			valid = valid && strings.TrimSpace(claim.InvitationCode) != ""
		case "allowlist":
			var allowed int
			err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_allowlist WHERE campaign_id = ? AND lower(address) = lower(?)`, campaignID, claim.Address.Hex()).Scan(&allowed)
			if err != nil {
				return domain.Claim{}, nil, "", err
			}
			valid = valid && allowed > 0 && strings.TrimSpace(claim.InvitationCode) == ""
		default:
			valid = false
		}
		if !valid {
			return domain.Claim{}, nil, "invalid_campaign", nil
		}
		capturedCampaignScope, capturedCampaignToken = scope, campaignToken
		// Iter3304: preserve the actual eligibility branch and campaign window
		// checked under the write lock, not mutable campaign state at read time.
		capturedEligibility = scope
		if startsAt.Valid {
			capturedCampaignStart = startsAt.String
		}
		if endsAt.Valid {
			capturedCampaignEnd = endsAt.String
		}
		// Use the budget from the same write transaction as the claim insert.
		// A preflight snapshot may have been replaced by an administrator.
		campaignBudgetWei = nil
		if currentCampaignBudget.Valid && strings.TrimSpace(currentCampaignBudget.String) != "" {
			parsed, ok := new(big.Int).SetString(strings.TrimSpace(currentCampaignBudget.String), 10)
			if !ok || parsed.Sign() < 0 {
				return domain.Claim{}, nil, "", fmt.Errorf("invalid persisted campaign budget")
			}
			campaignBudgetWei = parsed
		}
	}

	// Iter3460: a caller-supplied campaign limit has no authority when there
	// is no campaign. Do not persist it as approval-time campaign policy.
	if campaignID == "" {
		campaignBudgetWei = nil
	}

	// Resolve the current catalog budget before runtime policy overrides.
	if resolveCatalog && !staticToken {
		dailyBudgetWei, err = effectiveCatalogBudgetInTx(ctx, conn, tokenID, dailyBudgetWei)
		if err != nil {
			return domain.Claim{}, nil, "", err
		}
	}
	// Resolve the effective runtime override under the claim's write lock.
	dailyBudgetWei, err = effectivePolicyBudgetInTx(ctx, conn, tokenID, dailyBudgetWei)
	if err != nil {
		return domain.Claim{}, nil, "", err
	}

	// Iter3469: a negative effective limit cannot mean "unlimited". The
	// historical reader rejects negative budget evidence; reject it before
	// writing a claim, including when supplied by a proofless caller.
	if dailyBudgetWei != nil && dailyBudgetWei.Sign() < 0 {
		return domain.Claim{}, nil, "invalid_daily_budget", nil
	}

	// Iter3493: an active daily limit with no accounted statuses would
	// always see zero historical consumption. Reject this fail-open policy
	// rather than allowing repeated approvals to exceed the configured cap.
	if dailyBudgetWei != nil && dailyBudgetWei.Sign() > 0 && len(statuses) == 0 {
		return domain.Claim{}, nil, "invalid_budget_statuses", nil
	}

	// Iter3495: campaign-only limits must also have a nonempty accounting
	// status set; otherwise campaign usage always reads as zero.
	if campaignID != "" && campaignBudgetWei != nil && campaignBudgetWei.Sign() > 0 && len(statuses) == 0 {
		return domain.Claim{}, nil, "invalid_budget_statuses", nil
	}

	// Iter3497: a positive cap must account for the status that this writer
	// actually persists. A nonempty filter containing only unrelated states
	// would otherwise exclude every newly queued claim and silently bypass
	// both daily and campaign limits on subsequent approvals.
	if (dailyBudgetWei != nil && dailyBudgetWei.Sign() > 0) ||
		(campaignID != "" && campaignBudgetWei != nil && campaignBudgetWei.Sign() > 0) {
		if _, ok := seenStatuses3466[claim.Status]; !ok {
			return domain.Claim{}, nil, "invalid_budget_statuses", nil
		}
	}

	claimAmount := big.NewInt(0)
	if claim.AmountWei != nil {
		claimAmount = new(big.Int).Set(claim.AmountWei)
	}
	if claimAmount.Sign() < 0 {
		return domain.Claim{}, nil, "invalid_amount", nil
	}

	var dailyUsed, campaignUsed *big.Int
	if dailyBudgetWei != nil && dailyBudgetWei.Sign() > 0 {
		dailyUsed, err = claimAmountWeiForToken(ctx, conn, tokenID, dayStart, dayEnd, statuses)
		if err != nil {
			return domain.Claim{}, nil, "", err
		}
		if new(big.Int).Add(dailyUsed, claimAmount).Cmp(dailyBudgetWei) > 0 {
			if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
				return domain.Claim{}, nil, "", fmt.Errorf("commit exceeded daily budget check: %w", err)
			}
			committed = true
			return domain.Claim{}, dailyUsed, "daily_budget_exceeded", nil
		}
	}

	campaignID = strings.TrimSpace(campaignID)
	if campaignID != "" && campaignBudgetWei != nil && campaignBudgetWei.Sign() > 0 {
		campaignUsed, err = claimAmountWeiForCampaign(ctx, conn, campaignID, statuses)
		if err != nil {
			return domain.Claim{}, nil, "", err
		}
		if new(big.Int).Add(campaignUsed, claimAmount).Cmp(campaignBudgetWei) > 0 {
			if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
				return domain.Claim{}, nil, "", fmt.Errorf("commit exceeded campaign budget check: %w", err)
			}
			committed = true
			return domain.Claim{}, campaignUsed, "campaign_budget_exceeded", nil
		}
	}

	// Iter5622: preflight cooldown is advisory. Another process can commit
	// after preflight but before this BEGIN IMMEDIATE. Use the same write lock
	// for the final admission decision, before invitation or Wallet consumption.
	cooldownSeconds, err := effectiveCooldownInTx5622(ctx, conn, baseCooldownSeconds)
	if err != nil {
		return domain.Claim{}, nil, "", err
	}
	if cooldownSeconds > 0 {
		approved, cooldownErr := readLastCooldownApproval5633(ctx, conn, claim.Address, tokenID)
		if cooldownErr != nil && !errors.Is(cooldownErr, ErrNotFound) {
			return domain.Claim{}, nil, "", cooldownErr
		}
		if cooldownErr == nil {
			remaining := approved.Add(time.Duration(cooldownSeconds) * time.Second).Sub(transactionNow)
			if remaining > 0 {
				return domain.Claim{}, nil, "", &domain.ClaimCooldownError{RetryAfterSeconds: int(math.Ceil(remaining.Seconds()))}
			}
		}
	}

	// Iter5725: validate the full dynamic payout snapshot after the existing
	// authoritative budget/cooldown decisions but BEFORE redeeming a proof or
	// invitation. This ordering preserves legacy budget-exceeded responses for
	// an already unaffordable payout and still prevents stale metadata inserts.
	if resolveCatalog && !staticToken && verifyCatalogSnapshot {
		matching, validationErr := validateDynamicPayoutSnapshot5707(ctx, conn, claim)
		if validationErr != nil {
			return domain.Claim{}, nil, "", validationErr
		}
		if !matching {
			return domain.Claim{}, nil, "invalid_token", nil
		}
	}

	// Redeem an invitation under the same write lock as claim creation.
	// A stale preflight check must not allow more than max_uses claims.
	if code := strings.TrimSpace(claim.InvitationCode); code != "" {
		res, err := conn.ExecContext(ctx, `
			UPDATE invitation_codes SET uses = uses + 1, updated_at = ?
			WHERE code = ? AND campaign_id = ? AND enabled = 1
			  -- Iter1792: the atomic claim writer must enforce the same counter and
			  -- SQLite storage invariants as standalone invitation redemption.
			  -- Without this, a corrupted unlimited counter can overflow, or a
			  -- malformed finite counter can be coerced into an extra claim.
			  AND typeof(uses) = 'integer' AND uses >= 0 AND uses < ?
			  AND typeof(max_uses) = 'integer' AND max_uses >= 0
			  AND (max_uses = 0 OR uses < max_uses)
			  AND typeof(enabled) = 'integer' AND enabled = 1
			  AND typeof(code) = 'text' AND typeof(campaign_id) = 'text'
			  AND typeof(created_at) = 'text' AND typeof(updated_at) = 'text'
			  AND EXISTS (SELECT 1 FROM campaigns WHERE id = ? AND enabled = 1 AND scope = 'invite')
		`, formatTime(transactionNow), code, strings.TrimSpace(claim.CampaignID), int64(math.MaxInt64), strings.TrimSpace(claim.CampaignID))
		if err != nil {
			return domain.Claim{}, nil, "", err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return domain.Claim{}, nil, "", err
		}
		if n != 1 {
			return domain.Claim{}, nil, "invalid_invitation_code", nil
		}
	}

	if claim.AmountWei == nil {
		claim.AmountWei = big.NewInt(0)
	}
	if claim.CreatedAt.IsZero() {
		claim.CreatedAt = transactionNow
	}
	if claim.UpdatedAt.IsZero() {
		claim.UpdatedAt = claim.CreatedAt
	}
	// Iter3511: a new approval must not create an inverted claim timeline.
	// Keep historical CreatedAt values intact, but reject contradictory
	// UpdatedAt evidence before persisting the request and its snapshot.
	if claim.UpdatedAt.Before(claim.CreatedAt) || claim.UpdatedAt.After(transactionNow) {
		return domain.Claim{}, nil, "invalid_claim_timestamp", nil
	}

	// 6562: protect campaign token and gas allocation under the existing
	// BEGIN IMMEDIATE. The challenge is still unconsumed at this point.
	managedFunding6562, fundingErr6562 := s.reserveOwnerClaim6562(ctx, conn, claim)
	if fundingErr6562 != nil {
		if errors.Is(fundingErr6562, funding.ErrInsufficient) {
			return domain.Claim{}, nil, "campaign_funding_required", nil
		}
		return domain.Claim{}, nil, "", fundingErr6562
	}

	if challengeID != "" {
		// Iter1815: compare exact RFC3339 instants before consuming. SQLite
		// julianday() rounds to milliseconds and cannot enforce nanosecond expiry.
		var expiryText, createdText, nonce, message string
		if err := conn.QueryRowContext(ctx, `SELECT expires_at, created_at, nonce, message FROM wallet_challenges WHERE id = ? AND address = ? COLLATE NOCASE AND consumed_at IS NULL AND typeof(id) = 'text' AND typeof(address) = 'text' AND typeof(nonce) = 'text' AND typeof(message) = 'text' AND typeof(expires_at) = 'text' AND typeof(created_at) = 'text'`, strings.TrimSpace(challengeID), claim.Address.Hex()).Scan(&expiryText, &createdText, &nonce, &message); err != nil {
			return domain.Claim{}, nil, "", domain.ErrWalletChallengeInvalid
		}
		expiry, expiryErr := parseTime(expiryText)
		created, createdErr := parseTime(createdText)
		serverNow := time.Now().UTC()
		if expiryErr != nil || createdErr != nil || strings.TrimSpace(nonce) == "" || strings.TrimSpace(message) == "" ||
			created.IsZero() || !expiry.After(created) || created.After(now) || created.After(serverNow) ||
			!expiry.After(now) || !expiry.After(serverNow) {
			return domain.Claim{}, nil, "", domain.ErrWalletChallengeInvalid
		}
		result, err := conn.ExecContext(ctx, `UPDATE wallet_challenges SET consumed_at = ? WHERE id = ? AND address = ? COLLATE NOCASE AND consumed_at IS NULL`, formatTime(serverNow), strings.TrimSpace(challengeID), claim.Address.Hex())
		if err != nil {
			return domain.Claim{}, nil, "", err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return domain.Claim{}, nil, "", err
		}
		if affected != 1 {
			return domain.Claim{}, nil, "", domain.ErrWalletChallengeInvalid
		}
	}

	_, err = conn.ExecContext(ctx, `
		INSERT INTO requests (
			id, address, token_id, token_symbol, token_type, token_address, token_decimals,
			amount_wei, status, reason, idempotency_key, campaign_id, invitation_code, created_at, updated_at, accounting_at_3675, signed_payout_reservation_version
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, 1)
	`,
		claim.ID,
		claim.Address.Hex(),
		claim.TokenID,
		claim.TokenSymbol,
		string(claim.TokenType),
		tokenAddressHex(claim.TokenAddress),
		claim.TokenDecimals,
		claim.AmountWei.String(),
		string(claim.Status),
		claim.Reason,
		idempotencyKey,
		strings.TrimSpace(claim.CampaignID),
		strings.TrimSpace(claim.InvitationCode),
		formatTime(claim.CreatedAt),
		formatTime(claim.UpdatedAt),
		formatTime(transactionNow),
	)
	if err != nil {
		return domain.Claim{}, nil, "", err
	}

	if err := s.insertOwnerClaimFunding6562(ctx, conn, claim, managedFunding6562); err != nil {
		return domain.Claim{}, nil, "", fmt.Errorf("reserve owner claim funding: %w", err)
	}

	// Iter3320: the status set is part of the approval-time accounting policy.
	// Capture the exact statuses supplied to the budget queries; a later
	// configuration change must not rewrite the historical basis of the sum.
	// Iter3325: a nil filter means no statuses, not an unknown policy.
	// Persist a canonical JSON array so the historical reader can reject
	// corrupt scalar/null values without rejecting legitimate empty filters.
	if statuses == nil {
		statuses = []domain.ClaimStatus{}
	}
	countedStatusesJSON3320, err := json.Marshal(statuses)
	if err != nil {
		return domain.Claim{}, nil, "", fmt.Errorf("encode approval accounting statuses: %w", err)
	}

	// Iter3300: record exactly the campaign and effective budget values checked
	// under this transaction's write lock. Do not reconstruct them later from
	// mutable campaign/runtime rows. This is a partial approval-time policy
	// snapshot; it deliberately does not claim to cover unrelated policy gates.
	var snapshotDaily, snapshotCampaign interface{}
	if dailyBudgetWei != nil {
		snapshotDaily = dailyBudgetWei.String()
	}
	if campaignBudgetWei != nil {
		snapshotCampaign = campaignBudgetWei.String()
	}
	if _, err := conn.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300
		(claim_id, campaign_id, campaign_scope, campaign_token_id, daily_budget_wei, campaign_budget_wei, approved_at,
		 eligibility_branch_3304, campaign_starts_at_3304, campaign_ends_at_3304,
		 budget_window_start_3309, budget_window_end_3309, wallet_challenge_verified_3309,
		 daily_budget_enforced_3313, campaign_budget_enforced_3313, invitation_redeemed_3313, enforcement_evidence_version_3313, daily_used_before_3318, campaign_used_before_3318, usage_evidence_version_3318, counted_statuses_json_3320, status_evidence_version_3320)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, 1, ?, 1)`, claim.ID, campaignID, capturedCampaignScope,
		capturedCampaignToken, snapshotDaily, snapshotCampaign, formatTime(transactionNow),
		capturedEligibility, capturedCampaignStart, capturedCampaignEnd,
		formatTime(dayStart), formatTime(dayEnd), challengeID != "",
		dailyBudgetWei != nil && dailyBudgetWei.Sign() > 0,
		campaignID != "" && campaignBudgetWei != nil && campaignBudgetWei.Sign() > 0,
		strings.TrimSpace(claim.InvitationCode) != "", nullableBigInt3318(dailyUsed), nullableBigInt3318(campaignUsed), string(countedStatusesJSON3320)); err != nil {
		return domain.Claim{}, nil, "", fmt.Errorf("persist approval-time policy snapshot: %w", err)
	}

	// The caller's signature-verification timestamp is not commit authority.
	// A slow budget/campaign write must not create a claim after its wallet
	// challenge has expired. Check the durable expiry under the same write lock.
	if challengeID != "" {
		if err := validateClaimChallengeAtCommit1020(ctx, conn, challengeID, claim.Address); err != nil {
			return domain.Claim{}, nil, "", err
		}
	}
	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return domain.Claim{}, nil, "", fmt.Errorf("commit budget claim create: %w", err)
	}
	committed = true
	return claim, dailyUsed, "", nil
}

// validateClaimChallengeAtCommit1020 checks the consumed challenge on the
// transaction's pinned connection; rejection rolls back claim and redemption.
func validateClaimChallengeAtCommit1020(ctx context.Context, conn *sql.Conn, challengeID string, address common.Address) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var expiry, created string
	if err := conn.QueryRowContext(ctx, `SELECT expires_at, created_at FROM wallet_challenges WHERE id = ? AND address = ? COLLATE NOCASE AND consumed_at IS NOT NULL AND typeof(consumed_at) = 'text' AND typeof(id) = 'text' AND typeof(address) = 'text' AND typeof(nonce) = 'text' AND typeof(message) = 'text' AND typeof(expires_at) = 'text' AND typeof(created_at) = 'text' AND length(trim(nonce)) > 0 AND length(trim(message)) > 0`, strings.TrimSpace(challengeID), address.Hex()).Scan(&expiry, &created); err != nil {
		return domain.ErrWalletChallengeInvalid
	}
	until, err := parseTime(expiry)
	if err != nil {
		return domain.ErrWalletChallengeInvalid
	}
	from, err := parseTime(created)
	if err != nil || from.IsZero() || !until.After(from) || time.Now().UTC().Before(from) || !time.Now().UTC().Before(until) {
		return domain.ErrWalletChallengeInvalid
	}
	return ctx.Err()
}

func (s *Store) createClaimWithBudget(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, budgetWei *big.Int, statuses []domain.ClaimStatus) (domain.Claim, *big.Int, bool, error) {
	return s.createClaimWithBudgetResolved(ctx, claim, idempotencyKey, tokenID, dayStart, dayEnd, budgetWei, statuses, false, false)
}

func (s *Store) CreateClaimWithDailyCatalogBudget(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, budgetWei *big.Int, statuses []domain.ClaimStatus, staticToken bool) (domain.Claim, *big.Int, bool, error) {
	// Iter3636: catalog budgets are token-scoped; an empty identifier must
	// never fall through to the legacy global accounting query.
	// Iter4591: catalog token scope must be exact, not normalized.
	if tokenID == "" || tokenID != strings.TrimSpace(tokenID) {
		return domain.Claim{}, nil, false, fmt.Errorf("canonical token id required for catalog budget")
	}
	return s.createClaimWithBudgetResolved(ctx, claim, idempotencyKey, tokenID, dayStart, dayEnd, budgetWei, statuses, true, staticToken)
}

func (s *Store) createClaimWithBudgetResolved(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, budgetWei *big.Int, statuses []domain.ClaimStatus, resolveCatalog bool, staticToken bool) (domain.Claim, *big.Int, bool, error) {
	// Iter4600: a write key must match the canonical recovery key exactly.
	if idempotencyKey != strings.TrimSpace(idempotencyKey) {
		return domain.Claim{}, nil, false, errors.New("noncanonical claim idempotency key")
	}

	// Iter4590: the legacy daily-budget writer must not create an alias claim.
	if s == nil || s.db == nil || ctx == nil {
		return domain.Claim{}, nil, false, errors.New("daily budget writer requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, nil, false, err
	}
	if claim.ID == "" || claim.ID != strings.TrimSpace(claim.ID) {
		return domain.Claim{}, nil, false, errors.New("claim id must be canonical")
	}
	// Iter3478: a token-scoped daily budget cannot be evaluated against a
	// different token than the one persisted in the claim. The unscoped
	// legacy entry point deliberately passes an empty tokenID.
	// Iter3632: a scoped writer must compare canonical token identifiers;
	// the deliberately unscoped legacy writer still supplies an empty ID.
	if tokenID != "" && tokenID != claim.TokenID {
		return domain.Claim{}, nil, false, fmt.Errorf("daily budget token mismatch")
	}
	// Iter4575: the unscoped legacy writer must also preserve canonical
	// accounting identities, including campaign and invitation references.
	if claim.TokenID != strings.TrimSpace(claim.TokenID) ||
		claim.CampaignID != strings.TrimSpace(claim.CampaignID) ||
		claim.InvitationCode != strings.TrimSpace(claim.InvitationCode) {
		return domain.Claim{}, nil, false, fmt.Errorf("noncanonical claim accounting identity")
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return domain.Claim{}, nil, false, err
	}
	defer conn.Close() //nolint:errcheck

	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return domain.Claim{}, nil, false, fmt.Errorf("begin daily budget tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			rollbackImmediateConnection4951(conn)
		}
	}()

	if idempotencyKey != "" {
		row := conn.QueryRowContext(ctx, `
			SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
			FROM requests
			WHERE idempotency_key = NULLIF(?, '')
		`, idempotencyKey)
		existing, err := scanClaim(row)
		if err == nil {
			if !sameIdempotentClaimIdentity(existing, claim) {
				return domain.Claim{}, nil, false, fmt.Errorf("idempotency key already used for a different claim")
			}
			if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
				return domain.Claim{}, nil, false, fmt.Errorf("commit existing idempotent claim: %w", err)
			}
			committed = true
			return existing, big.NewInt(0), false, nil
		}
		if !errors.Is(err, ErrNotFound) {
			return domain.Claim{}, nil, false, err
		}
	}

	// Iter3509: preserve replay compatibility but reject invalid states for
	// newly inserted claims, including unlimited-budget configurations.
	if !domain.IsValidClaimStatus(claim.Status) {
		return domain.Claim{}, nil, false, fmt.Errorf("invalid claim status")
	}

	// Iter3480: validate the accounting window for a NEW legacy-budget claim.
	// Replays above deliberately retain their historical idempotent result.
	if dayStart.IsZero() || dayEnd.IsZero() || !dayStart.Before(dayEnd) {
		return domain.Claim{}, nil, false, fmt.Errorf("invalid daily budget window")
	}
	// Iter3486: a structurally valid but expired/future accounting window
	// cannot authorize a NEW claim. Keep this after the idempotency lookup
	// so a committed retry can still recover its original result.
	approvalNow3486 := time.Now().UTC()
	if approvalNow3486.Before(dayStart) || !approvalNow3486.Before(dayEnd) {
		return domain.Claim{}, nil, false, fmt.Errorf("daily budget window does not include approval time")
	}
	// Iter3489: reject future-dated new claims on the legacy budget path as
	// well; otherwise their created_at falls outside the accounting window.
	if !claim.CreatedAt.IsZero() && claim.CreatedAt.After(approvalNow3486) {
		return domain.Claim{}, nil, false, fmt.Errorf("claim creation timestamp is in the future")
	}
	// Iter3680: budget usage is charged to approval time, not CreatedAt.

	// Iter3481: prevent unknown or duplicate status filters from silently
	// changing which prior claims are counted against the daily limit.
	seenBudgetStatuses3481 := make(map[domain.ClaimStatus]struct{}, len(statuses))
	for _, status := range statuses {
		if !domain.IsValidClaimStatus(status) {
			return domain.Claim{}, nil, false, fmt.Errorf("invalid daily budget status")
		}
		if _, exists := seenBudgetStatuses3481[status]; exists {
			return domain.Claim{}, nil, false, fmt.Errorf("duplicate daily budget status")
		}
		seenBudgetStatuses3481[status] = struct{}{}
	}

	// Reject malformed amounts even when no daily budget is configured.
	if claim.AmountWei != nil && claim.AmountWei.Sign() < 0 {
		return domain.Claim{}, nil, false, fmt.Errorf("invalid negative claim amount")
	}

	// Iter5722: a catalog-aware legacy daily writer must validate the payout
	// identity under its own BEGIN IMMEDIATE as well. A caller's preflight
	// cannot authorize obsolete amount or token metadata after an admin edit.
	// The idempotency lookup above intentionally remains first.
	if resolveCatalog && !staticToken {
		matching, snapshotErr := validateDynamicPayoutSnapshot5707(ctx, conn, claim)
		if snapshotErr != nil {
			return domain.Claim{}, nil, false, snapshotErr
		}
		if !matching {
			return domain.Claim{}, nil, false, fmt.Errorf("invalid dynamic token payout snapshot")
		}
		budgetWei, err = effectiveCatalogBudgetInTx(ctx, conn, tokenID, budgetWei)
		if err != nil {
			return domain.Claim{}, nil, false, err
		}
	}
	budgetWei, err = effectivePolicyBudgetInTx(ctx, conn, tokenID, budgetWei)
	if err != nil {
		return domain.Claim{}, nil, false, err
	}

	// Iter3477: the legacy daily-budget entry point must not silently treat
	// a negative effective limit as unlimited. The campaign-aware writer
	// already rejects this value; keep the two paths consistent.
	if budgetWei != nil && budgetWei.Sign() < 0 {
		return domain.Claim{}, nil, false, fmt.Errorf("invalid negative daily budget")
	}

	// Iter3494: the legacy daily-budget writer must not treat an empty
	// accounting status set as an unlimited allowance when a cap is active.
	if budgetWei != nil && budgetWei.Sign() > 0 && len(statuses) == 0 {
		return domain.Claim{}, nil, false, fmt.Errorf("empty daily budget statuses")
	}

	// Iter3498: the legacy daily cap has the same fail-open risk when the
	// selected accounting states omit the status being inserted.
	if budgetWei != nil && budgetWei.Sign() > 0 {
		if _, ok := seenBudgetStatuses3481[claim.Status]; !ok {
			return domain.Claim{}, nil, false, fmt.Errorf("daily budget statuses exclude new claim status")
		}
	}

	used, err := claimAmountWeiForToken(ctx, conn, tokenID, dayStart, dayEnd, statuses)
	if err != nil {
		return domain.Claim{}, nil, false, err
	}
	if budgetWei != nil && budgetWei.Sign() > 0 {
		claimAmount := big.NewInt(0)
		if claim.AmountWei != nil {
			claimAmount = new(big.Int).Set(claim.AmountWei)
		}
		if new(big.Int).Add(used, claimAmount).Cmp(budgetWei) > 0 {
			if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
				return domain.Claim{}, nil, false, fmt.Errorf("commit exceeded daily budget check: %w", err)
			}
			committed = true
			return domain.Claim{}, used, true, nil
		}
	}

	if claim.AmountWei == nil {
		claim.AmountWei = big.NewInt(0)
	}
	if claim.CreatedAt.IsZero() {
		// Iter3503: bind the persisted accounting timestamp to the same
		// approval instant whose membership in [dayStart, dayEnd) was
		// verified above. A second wall-clock read after budget evaluation
		// could cross the end boundary and leave an approved claim uncounted.
		claim.CreatedAt = approvalNow3486
	}
	if claim.UpdatedAt.IsZero() {
		claim.UpdatedAt = claim.CreatedAt
	}
	// Iter3512: apply the same timeline integrity to the legacy writer.
	if claim.UpdatedAt.Before(claim.CreatedAt) || claim.UpdatedAt.After(approvalNow3486) {
		return domain.Claim{}, nil, false, fmt.Errorf("invalid claim update timestamp")
	}

	_, err = conn.ExecContext(ctx, `
		INSERT INTO requests (
			id, address, token_id, token_symbol, token_type, token_address, token_decimals,
			amount_wei, status, reason, idempotency_key, campaign_id, invitation_code, created_at, updated_at, accounting_at_3675, signed_payout_reservation_version
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, 1)
	`,
		claim.ID,
		claim.Address.Hex(),
		claim.TokenID,
		claim.TokenSymbol,
		string(claim.TokenType),
		tokenAddressHex(claim.TokenAddress),
		claim.TokenDecimals,
		claim.AmountWei.String(),
		string(claim.Status),
		claim.Reason,
		idempotencyKey,
		strings.TrimSpace(claim.CampaignID),
		strings.TrimSpace(claim.InvitationCode),
		formatTime(claim.CreatedAt),
		formatTime(claim.UpdatedAt),
		formatTime(approvalNow3486),
	)
	if err != nil {
		return domain.Claim{}, nil, false, err
	}

	// Iter3568: even the legacy daily-budget writer is a NEW approval, not a
	// historical import. Persist its approval instant atomically so subsequent
	// budget reads cannot charge an old caller-supplied CreatedAt to another day.
	// The snapshot is intentionally minimal: do not fabricate campaign,
	// eligibility or wallet-proof evidence absent from this legacy API.
	var snapshotDaily3568 interface{}
	if budgetWei != nil {
		snapshotDaily3568 = budgetWei.String()
	}
	if _, err := conn.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300
		(claim_id, campaign_id, campaign_scope, campaign_token_id, daily_budget_wei, campaign_budget_wei, approved_at)
		VALUES (?, '', '', '', ?, NULL, ?)`, claim.ID, snapshotDaily3568, formatTime(approvalNow3486)); err != nil {
		return domain.Claim{}, nil, false, fmt.Errorf("persist legacy daily approval time: %w", err)
	}

	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return domain.Claim{}, nil, false, fmt.Errorf("commit daily budget claim create: %w", err)
	}
	committed = true
	return claim, used, false, nil
}

// GetClaimByIdempotencyKey returns the claim previously created for idempotencyKey.
func (s *Store) GetClaimByIdempotencyKey(ctx context.Context, idempotencyKey string) (domain.Claim, error) {
	if s == nil || s.db == nil || ctx == nil || !canonicalClaimKey4603(idempotencyKey, false) {
		return domain.Claim{}, errors.New("claim idempotency lookup requires canonical key, store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	row := s.db.QueryRowContext(ctx, `
		SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
		FROM requests
		WHERE idempotency_key = NULLIF(?, '')
	`, idempotencyKey)

	claim, err := scanClaim(row)
	if err != nil {
		return domain.Claim{}, err
	}
	return claim, nil
}

func (s *Store) GetClaim(ctx context.Context, id string) (domain.Claim, error) {
	if s == nil || s.db == nil || ctx == nil || id == "" || id != strings.TrimSpace(id) {
		return domain.Claim{}, errors.New("claim lookup requires canonical id, store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	row := s.db.QueryRowContext(ctx, `
		SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
		FROM requests
		WHERE id = ?
	`, id)

	claim, err := scanClaim(row)
	if err != nil {
		return domain.Claim{}, err
	}
	return claim, nil
}

// UpdateClaimStatus is limited to rejecting an unsigned received or queued request.
// Payout, queue and terminal transitions belong to their dedicated fenced
// state machines; this legacy interface must not bypass the signed journal.
func (s *Store) UpdateClaimStatus(ctx context.Context, id string, status domain.ClaimStatus, reason string) (domain.Claim, error) {
	if s == nil || s.db == nil || ctx == nil {
		return domain.Claim{}, errors.New("claim status update requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	if id == "" || id != strings.TrimSpace(id) || status != domain.ClaimStatusRejected {
		return domain.Claim{}, errors.New("direct claim status update only permits unsigned rejection")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Claim{}, err
	}
	defer tx.Rollback() //nolint:errcheck
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return domain.Claim{}, fmt.Errorf("claim status update blocked: %w", err)
	}
	result, err := tx.ExecContext(ctx, `UPDATE requests
        SET status=?, reason=?, updated_at=?
        WHERE id=? AND status IN (?, ?)
          AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id=?)
          AND NOT EXISTS (SELECT 1 FROM transactions WHERE request_id=?)`,
		string(status), reason, formatTime(time.Now().UTC()), id, string(domain.ClaimStatusReceived), string(domain.ClaimStatusQueued), id, id)
	if err != nil {
		return domain.Claim{}, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return domain.Claim{}, err
	}
	if n != 1 {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id=?`, id).Scan(&exists); err != nil {
			return domain.Claim{}, err
		}
		if exists == 0 {
			return domain.Claim{}, ErrNotFound
		}
		return domain.Claim{}, errors.New("claim status update rejected: not an unsigned received or queued request")
	}
	claim, err := scanClaim(tx.QueryRowContext(ctx, `SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at FROM requests WHERE id=?`, id))
	if err != nil {
		return domain.Claim{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Claim{}, err
	}
	return claim, nil
}

func (s *Store) ListClaimsByAddress(ctx context.Context, address common.Address, limit int) ([]domain.Claim, error) {
	return s.ListClaimsByAddressPage(ctx, address, limit, 0)
}

// ListClaimsByAddressPage returns persisted claims for one address with bounded
// offset pagination in reverse creation order.
func (s *Store) ListClaimsByAddressPage(ctx context.Context, address common.Address, limit, offset int) ([]domain.Claim, error) {
	if s == nil || s.db == nil || ctx == nil {
		return nil, errors.New("claim address listing requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
		FROM requests
		WHERE address = ? COLLATE NOCASE
		ORDER BY unixepoch(substr(created_at, 1, 19) || CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) DESC, CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE substr(substr(created_at, instr(created_at, '.') + 1, length(created_at) - instr(created_at, '.') - CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id DESC
		LIMIT ? OFFSET ?
	`, address.Hex(), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var claims []domain.Claim
	for rows.Next() {
		claim, err := scanClaim(rows)
		if err != nil {
			return nil, err
		}
		claims = append(claims, claim)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return claims, nil
}

// DailyClaimAmountWeiForToken sums persisted claim amounts for one token in a UTC day window.
func (s *Store) DailyClaimAmountWeiForToken(ctx context.Context, tokenID string, dayStart, dayEnd time.Time, statuses []domain.ClaimStatus) (*big.Int, error) {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return nil, err
	}
	// Iter3617: a token-scoped budget lookup must never silently become an
	// all-token lookup when the caller supplies an empty identifier.
	// The unscoped DailyClaimAmountWei API remains available explicitly.
	if tokenID == "" || tokenID != strings.TrimSpace(tokenID) {
		return nil, fmt.Errorf("canonical token id required for token-scoped accounting")
	}
	return claimAmountWeiForToken(ctx, s.db, tokenID, dayStart, dayEnd, statuses)
}

// ListAdminClaims returns persisted claims for admin listing in reverse
// creation order.
func (s *Store) ListAdminClaims(ctx context.Context, limit, offset int) ([]domain.Claim, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
		FROM requests
		ORDER BY unixepoch(substr(created_at, 1, 19) || CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) DESC, CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE substr(substr(created_at, instr(created_at, '.') + 1, length(created_at) - instr(created_at, '.') - CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id DESC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list admin claims: %w", err)
	}
	defer rows.Close()

	var claims []domain.Claim
	for rows.Next() {
		claim, err := scanClaim(rows)
		if err != nil {
			return nil, err
		}
		claims = append(claims, claim)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return claims, nil
}

// AdminClaimCounts returns persisted claim counts grouped by status for the
// admin dashboard and queue snapshot.
func (s *Store) AdminClaimCounts(ctx context.Context) (map[string]int, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT status, COUNT(*)
		FROM requests
		GROUP BY status
	`)
	if err != nil {
		return nil, fmt.Errorf("admin claim counts: %w", err)
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		counts[status] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}

// AdminQueueCounts summarizes persisted queue state without exposing sensitive
// claim fields.
func (s *Store) AdminQueueCounts(ctx context.Context, now time.Time) (map[string]int, int, int, int, int, int, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return nil, 0, 0, 0, 0, 0, err
	}

	// Iter1816: evaluate queue readiness using Go instants, not julianday().
	// SQLite rounds submillisecond values and can classify a future retry as
	// ready. Reading all rows through one SELECT retains one statement snapshot.
	// Malformed non-NULL retry timestamps remain delayed (fail closed).
	rows, err := s.db.QueryContext(ctx, `SELECT status, next_attempt_at FROM requests`)
	if err != nil {
		return nil, 0, 0, 0, 0, 0, fmt.Errorf("admin queue snapshot: %w", err)
	}
	defer rows.Close()
	counts := make(map[string]int)
	var ready, delayed int
	for rows.Next() {
		var status string
		var next sql.NullString
		if err := rows.Scan(&status, &next); err != nil {
			return nil, 0, 0, 0, 0, 0, fmt.Errorf("scan admin queue snapshot: %w", err)
		}
		counts[status]++
		if status != string(domain.ClaimStatusQueued) {
			continue
		}
		if !next.Valid {
			ready++
			continue
		}
		instant, parseErr := time.Parse(time.RFC3339Nano, next.String)
		if parseErr == nil && !instant.After(now) {
			ready++
		} else {
			delayed++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, 0, 0, 0, fmt.Errorf("iterate admin queue snapshot: %w", err)
	}
	inFlight := counts[string(domain.ClaimStatusSending)]
	pendingTx := counts[string(domain.ClaimStatusSent)]
	terminal := counts[string(domain.ClaimStatusConfirmed)] + counts[string(domain.ClaimStatusFailed)] + counts[string(domain.ClaimStatusRejected)]
	return counts, ready, delayed, inFlight, pendingTx, terminal, nil
}

// ListAdminQueueClaims returns the bounded item slice used by the admin queue
// endpoint. Only queue-relevant persisted states are included.
func (s *Store) ListAdminQueueClaims(ctx context.Context, limit int) ([]domain.Claim, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 50
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
		FROM requests
		WHERE status IN (?, ?, ?, ?)
		-- Iter1804: preserve submillisecond update ordering for the bounded queue snapshot.
		ORDER BY unixepoch(substr(updated_at, 1, 19) || CASE WHEN substr(updated_at, -1) = 'Z' THEN 'Z' ELSE substr(updated_at, -6) END) DESC, CASE WHEN instr(updated_at, '.') = 0 THEN '000000000' ELSE substr(substr(updated_at, instr(updated_at, '.') + 1, length(updated_at) - instr(updated_at, '.') - CASE WHEN substr(updated_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id ASC
		LIMIT ?
	`,
		string(domain.ClaimStatusQueued),
		string(domain.ClaimStatusSending),
		string(domain.ClaimStatusSent),
		string(domain.ClaimStatusFailed),
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list admin queue claims: %w", err)
	}
	defer rows.Close()

	var claims []domain.Claim
	for rows.Next() {
		claim, err := scanClaim(rows)
		if err != nil {
			return nil, err
		}
		claims = append(claims, claim)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return claims, nil
}

// AdminRetryClaim re-queues an eligible failed/rejected claim for worker
// processing. next_attempt_at is cleared so the claim becomes immediately
// processable by DequeueBatch.
func (s *Store) AdminRetryClaim(ctx context.Context, id string) (bool, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return false, err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return false, fmt.Errorf("admin retry claim requires claim id")
	}
	// Iter1048: administrative queue transitions share the same SQLite
	// reconciliation fence as enqueue/dequeue/recovery. The fence inspection
	// and mutation must be in one transaction to exclude TOCTOU races.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin administrative claim transition: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return false, fmt.Errorf("administrative claim transition blocked: %w", err)
	}
	now := formatTime(time.Now().UTC())
	result, err := tx.ExecContext(ctx, `
		UPDATE requests
		SET status = ?, reason = '', next_attempt_at = NULL, updated_at = ?
		WHERE id = ? AND (status = ? OR (status = ? AND COALESCE(TRIM(reason), '') != ?))
          AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id = requests.id)
          AND NOT EXISTS (SELECT 1 FROM transactions WHERE request_id = requests.id)
	`,
		string(domain.ClaimStatusQueued),
		now,
		id,
		string(domain.ClaimStatusFailed),
		string(domain.ClaimStatusRejected),
		"cancelled by admin",
	)
	if err != nil {
		return false, fmt.Errorf("admin retry claim: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("admin retry rows affected: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit administrative claim transition: %w", err)
	}
	return rows > 0, nil
}

// AdminCancelClaim rejects an eligible not-yet-sent claim.
func (s *Store) AdminCancelClaim(ctx context.Context, id, reason string) (bool, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return false, err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return false, fmt.Errorf("admin cancel claim requires claim id")
	}
	// Administrative cancellation must use the same durable marker as the
	// audited path. Arbitrary reasons could otherwise make a cancelled claim
	// eligible for AdminRetryClaim, which recognizes the marker atomically.
	_ = reason // retained for the existing interface; never persisted verbatim.
	reason = "cancelled by admin"
	// Iter1048: administrative queue transitions share the same SQLite
	// reconciliation fence as enqueue/dequeue/recovery. The fence inspection
	// and mutation must be in one transaction to exclude TOCTOU races.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin administrative claim transition: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return false, fmt.Errorf("administrative claim transition blocked: %w", err)
	}
	now := formatTime(time.Now().UTC())
	result, err := tx.ExecContext(ctx, `
		UPDATE requests
		SET status = ?, reason = ?, next_attempt_at = NULL, updated_at = ?
		WHERE id = ? AND status IN (?, ?, ?, ?, ?)
          AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id = requests.id)
          AND NOT EXISTS (SELECT 1 FROM transactions WHERE request_id = requests.id)
	`,
		string(domain.ClaimStatusRejected),
		reason,
		now,
		id,
		string(domain.ClaimStatusReceived),
		string(domain.ClaimStatusValidated),
		string(domain.ClaimStatusQueued),
		string(domain.ClaimStatusFailed),
		string(domain.ClaimStatusPaused),
	)
	if err != nil {
		return false, fmt.Errorf("admin cancel claim: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("admin cancel rows affected: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit administrative claim transition: %w", err)
	}
	return rows > 0, nil
}

// AppendAdminAudit persists one admin audit entry.
func (s *Store) AppendAdminAudit(ctx context.Context, entry domain.AdminAuditEntry) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	// A successful administrative audit write must always identify both the
	// operation and its actor. Reject invalid entries before touching SQLite.
	if strings.TrimSpace(entry.Action) == "" || strings.TrimSpace(entry.Actor) == "" {
		return fmt.Errorf("append admin audit requires nonempty action and actor")
	}
	// Reject timestamps that would make the administrative audit timeline
	// ambiguous. Canonicalize offsets before persisting so new entries share
	// the same UTC representation as the other SQLite audit writers.
	createdAt, err := parseTime(strings.TrimSpace(entry.CreatedAt))
	if err != nil {
		return fmt.Errorf("append admin audit requires valid RFC3339 timestamp: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO admin_audit_logs (action, actor, target, detail, created_at)
		VALUES (?, ?, ?, ?, ?)
	`,
		strings.TrimSpace(entry.Action),
		strings.TrimSpace(entry.Actor),
		strings.TrimSpace(entry.Target),
		strings.TrimSpace(entry.Detail),
		formatTime(createdAt),
	)
	if err != nil {
		return fmt.Errorf("append admin audit: %w", err)
	}
	return nil
}

// LatestAuditedFaucetModeVersion returns the durable audit sequence used for
// optimistic cross-process mode updates. Zero means no prior mode transition.
func (s *Store) LatestAuditedFaucetModeVersion(ctx context.Context) (int64, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return 0, err
	}
	var version int64
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id),0) FROM admin_audit_logs WHERE action='set_mode' AND target='faucet'`).Scan(&version)
	return version, err
}

// AppendFaucetModeIfVersion atomically appends a transition only when the
// latest committed mode version still matches the caller's observation.
func (s *Store) AppendFaucetModeIfVersion(ctx context.Context, expected int64, entry domain.AdminAuditEntry) (bool, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return false, err
	}
	if expected < 0 || entry.Action != "set_mode" || entry.Target != "faucet" || strings.TrimSpace(entry.Actor) == "" || (entry.Detail != "active" && entry.Detail != "paused" && entry.Detail != "maintenance") {
		return false, fmt.Errorf("invalid mode CAS audit entry")
	}
	timestamp, err := parseTime(strings.TrimSpace(entry.CreatedAt))
	if err != nil {
		return false, err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs (action,actor,target,detail,created_at)
 SELECT 'set_mode', ?, 'faucet', ?, ? WHERE (SELECT COALESCE(MAX(id),0) FROM admin_audit_logs WHERE action='set_mode' AND target='faucet') = ?`, strings.TrimSpace(entry.Actor), entry.Detail, formatTime(timestamp), expected)
	if err != nil {
		return false, fmt.Errorf("append mode CAS: %w", err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// AppendFaucetModeWithRequestKey atomically commits the mode CAS audit and its
// durable idempotency receipt. A matching replay is only accepted while its
// audit remains the latest mode transition; older receipts remain reserved.
// status is one of committed, replay, conflict, or stale.
func (s *Store) AppendFaucetModeWithRequestKey(ctx context.Context, expected int64, entry domain.AdminAuditEntry, key string) (status string, err error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return "", err
	}
	if expected < 0 || entry.Action != "set_mode" || entry.Target != "faucet" || strings.TrimSpace(entry.Actor) == "" || (entry.Detail != "active" && entry.Detail != "paused" && entry.Detail != "maintenance") || !validAdminTokenKey4463(key) {
		return "", fmt.Errorf("invalid mode request")
	}
	timestamp, err := parseTime(strings.TrimSpace(entry.CreatedAt))
	if err != nil {
		return "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var savedMode string
	var savedAudit int64
	receiptErr := tx.QueryRowContext(ctx, `SELECT requested_mode,audit_id FROM admin_mode_request_results WHERE actor=? AND request_key=?`, strings.TrimSpace(entry.Actor), key).Scan(&savedMode, &savedAudit)
	if receiptErr != nil && !errors.Is(receiptErr, sql.ErrNoRows) {
		return "", receiptErr
	}
	var current int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(id),0) FROM admin_audit_logs WHERE action='set_mode' AND target='faucet'`).Scan(&current); err != nil {
		return "", err
	}
	if receiptErr == nil {
		if savedMode != entry.Detail {
			return "conflict", nil
		}
		if savedAudit != current {
			return "stale", nil
		}
		return "replay", nil
	}
	if current != expected {
		return "conflict", nil
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES('set_mode',?,'faucet',?,?)`, strings.TrimSpace(entry.Actor), entry.Detail, formatTime(timestamp))
	if err != nil {
		return "", err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO admin_mode_request_results(actor,request_key,requested_mode,audit_id,created_at) VALUES(?,?,?,?,?)`, strings.TrimSpace(entry.Actor), key, entry.Detail, id, formatTime(timestamp)); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return "committed", nil
}

// ListAdminAudit returns recent persisted admin audit entries in chronological
// order up to limit items.
// LatestAuditedFaucetMode returns the most recently committed mode transition.
// A dedicated query avoids truncating history when other admin actions dominate.
func (s *Store) LatestAuditedFaucetMode(ctx context.Context) (string, bool, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return "", false, err
	}
	var mode string
	err := s.db.QueryRowContext(ctx, `SELECT detail FROM admin_audit_logs
 WHERE action='set_mode' AND target='faucet'
 ORDER BY id DESC LIMIT 1`).Scan(&mode)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("latest audited faucet mode: %w", err)
	}
	return mode, true, nil
}

func (s *Store) ListAdminAudit(ctx context.Context, limit int) ([]domain.AdminAuditEntry, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 100
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT action, actor, target, detail, created_at
		FROM (
			SELECT id, action, actor, target, detail, created_at
			FROM admin_audit_logs
			-- Historical rows may contain RFC3339 offsets; lexical ordering
			-- is not chronological. Invalid legacy dates sort last.
			ORDER BY unixepoch(substr(created_at, 1, 19) || CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) DESC, CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE substr(substr(created_at, instr(created_at, '.') + 1, length(created_at) - instr(created_at, '.') - CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id DESC
			LIMIT ?
		)
		ORDER BY unixepoch(substr(created_at, 1, 19) || CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) ASC, CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE substr(substr(created_at, instr(created_at, '.') + 1, length(created_at) - instr(created_at, '.') - CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END ASC, id ASC
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list admin audit: %w", err)
	}
	defer rows.Close()

	// Iter2371: the caller controls LIMIT, but must not control the size of
	// an eager allocation. MaxInt used to panic before rows were scanned.
	// Grow on demand while retaining the requested SQL page semantics.
	initialCapacity := limit
	if initialCapacity > 128 {
		initialCapacity = 128
	}
	entries := make([]domain.AdminAuditEntry, 0, initialCapacity)
	for rows.Next() {
		var entry domain.AdminAuditEntry
		if err := rows.Scan(&entry.Action, &entry.Actor, &entry.Target, &entry.Detail, &entry.CreatedAt); err != nil {
			return nil, err
		}
		// Iter1841: a malformed persisted timestamp must not be presented
		// as trustworthy administrator audit evidence. Historical RFC3339
		// offsets are accepted; this read does not rewrite their bytes.
		parsedAt, parseErr := time.Parse(time.RFC3339Nano, entry.CreatedAt)
		if parseErr != nil || parsedAt.IsZero() {
			return nil, fmt.Errorf("invalid persisted admin audit timestamp for action %q", entry.Action)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

// ListAdminBlocklist returns persisted admin blocklist entries ordered by most
// recently blocked first.
func (s *Store) ListAdminBlocklist(ctx context.Context) ([]abuse.BlocklistEntry, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT key_type, key_value, reason, blocked_at
		FROM admin_blocklist
		ORDER BY unixepoch(substr(blocked_at, 1, 19) || CASE WHEN substr(blocked_at, -1) = 'Z' THEN 'Z' ELSE substr(blocked_at, -6) END) DESC, CASE WHEN instr(blocked_at, '.') = 0 THEN '000000000' ELSE substr(substr(blocked_at, instr(blocked_at, '.') + 1, length(blocked_at) - instr(blocked_at, '.') - CASE WHEN substr(blocked_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list admin blocklist: %w", err)
	}
	defer rows.Close()

	entries := make([]abuse.BlocklistEntry, 0)
	for rows.Next() {
		var (
			entry   abuse.BlocklistEntry
			keyType string
			atText  string
		)
		if err := rows.Scan(&keyType, &entry.Key, &entry.Reason, &atText); err != nil {
			return nil, err
		}
		entry.KeyType = abuse.KeyType(keyType)
		blockedAt, err := parseTime(atText)
		if err != nil || blockedAt.IsZero() {
			return nil, fmt.Errorf("invalid admin blocklist blocked_at for key %q", entry.Key)
		}
		entry.BlockedAt = blockedAt
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

// AdminBlocklistAdd inserts or updates a persisted blocklist entry.
func (s *Store) AdminBlocklistAdd(ctx context.Context, keyType abuse.KeyType, value, reason string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	if !abuse.ValidKeyType(keyType) {
		return errors.New("invalid blocklist key type")
	}
	canonical := abuse.CanonicalizeBlocklistValue(keyType, value)
	if canonical == "" {
		return errors.New("empty blocklist value")
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO admin_blocklist (key_type, key_value, reason, blocked_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(key_type, key_value)
		DO UPDATE SET reason = excluded.reason, blocked_at = excluded.blocked_at
	`, string(keyType), canonical, strings.TrimSpace(reason), formatTime(time.Now().UTC()))
	if err != nil {
		return fmt.Errorf("add admin blocklist entry: %w", err)
	}
	return nil
}

// AdminBlocklistRemove removes a persisted blocklist entry. Missing entries are
// ignored to preserve existing admin API semantics.
func (s *Store) AdminBlocklistRemove(ctx context.Context, keyType abuse.KeyType, value string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	if !abuse.ValidKeyType(keyType) {
		return errors.New("invalid blocklist key type")
	}
	canonical := abuse.CanonicalizeBlocklistValue(keyType, value)
	if canonical == "" {
		return errors.New("empty blocklist value")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM admin_blocklist WHERE key_type = ? AND key_value = ?`, string(keyType), canonical); err != nil {
		return fmt.Errorf("remove admin blocklist entry: %w", err)
	}
	if err := removeBlocklistLegacyIPAliases5895(ctx, tx, keyType, canonical); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// IsBlocked checks whether a persisted blocklist entry exists for keyType and value.
func (s *Store) IsBlocked(ctx context.Context, keyType abuse.KeyType, value string) (bool, string, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return false, "", err
	}
	if !abuse.ValidKeyType(keyType) {
		return false, "", errors.New("invalid blocklist key type")
	}
	canonical := abuse.CanonicalizeBlocklistValue(keyType, value)
	if canonical == "" {
		return false, "", nil
	}
	var reason string
	err := s.db.QueryRowContext(ctx, `SELECT reason FROM admin_blocklist WHERE key_type = ? AND key_value = ? LIMIT 1`, string(keyType), canonical).Scan(&reason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if keyType == abuse.KeyTypeIP {
				keys, aliasErr := blocklistLegacyIPKeys5895(ctx, s.db, canonical)
				if aliasErr != nil {
					return false, "", aliasErr
				}
				for _, key := range keys {
					err = s.db.QueryRowContext(ctx, `SELECT reason FROM admin_blocklist WHERE key_type = 'ip' AND key_value = ? LIMIT 1`, key).Scan(&reason)
					if err == nil {
						return true, reason, nil
					}
					if !errors.Is(err, sql.ErrNoRows) {
						return false, "", err
					}
				}
			}
			return false, "", nil
		}
		return false, "", fmt.Errorf("check admin blocklist: %w", err)
	}
	return true, reason, nil
}

// LastClaimByAddressAndToken returns the latest persisted claim for one address and token_id.
func (s *Store) LastClaimByAddressAndToken(ctx context.Context, address common.Address, tokenID string) (domain.Claim, error) {
	if s == nil || s.db == nil {
		return domain.Claim{}, errors.New("claim store unavailable")
	}
	if ctx == nil {
		return domain.Claim{}, errors.New("claim context unavailable")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	if tokenID == "" || tokenID != strings.TrimSpace(tokenID) {
		return domain.Claim{}, errors.New("token id must be canonical")
	}
	row := s.db.QueryRowContext(ctx, `
		SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
		FROM requests
		WHERE address = ? COLLATE NOCASE AND token_id = ?
		ORDER BY unixepoch(substr(created_at, 1, 19) || CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) DESC, CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE substr(substr(created_at, instr(created_at, '.') + 1, length(created_at) - instr(created_at, '.') - CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id DESC
		LIMIT 1
	`, address.Hex(), tokenID)

	claim, err := scanClaim(row)
	if err != nil {
		return domain.Claim{}, err
	}
	return claim, nil
}

func (s *Store) LastClaimByAddress(ctx context.Context, address common.Address) (domain.Claim, error) {
	if s == nil || s.db == nil {
		return domain.Claim{}, errors.New("claim store unavailable")
	}
	if ctx == nil {
		return domain.Claim{}, errors.New("claim context unavailable")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	row := s.db.QueryRowContext(ctx, `
		SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
		FROM requests
		WHERE address = ? COLLATE NOCASE
		ORDER BY unixepoch(substr(created_at, 1, 19) || CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) DESC, CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE substr(substr(created_at, instr(created_at, '.') + 1, length(created_at) - instr(created_at, '.') - CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id DESC
		LIMIT 1
	`, address.Hex())

	claim, err := scanClaim(row)
	if err != nil {
		return domain.Claim{}, err
	}
	return claim, nil
}

// DailyClaimAmountWei sums persisted claim amounts in [dayStart, dayEnd) for the given statuses.
func (s *Store) DailyClaimAmountWei(ctx context.Context, dayStart, dayEnd time.Time, statuses []domain.ClaimStatus) (*big.Int, error) {
	return claimAmountWei(ctx, s.db, dayStart, dayEnd, statuses)
}

type claimAmountQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func claimAmountWei(ctx context.Context, q claimAmountQuerier, dayStart, dayEnd time.Time, statuses []domain.ClaimStatus) (*big.Int, error) {
	return claimAmountWeiForToken(ctx, q, "", dayStart, dayEnd, statuses)
}

func claimAmountWeiForToken(ctx context.Context, q claimAmountQuerier, tokenID string, dayStart, dayEnd time.Time, statuses []domain.ClaimStatus) (*big.Int, error) {
	// Iter4593: the internal budget reader must not reinterpret a malformed
	// token scope as another token (or as the unscoped aggregate).
	if tokenID != strings.TrimSpace(tokenID) {
		return nil, fmt.Errorf("canonical token id required for accounting")
	}
	if ctx == nil {
		return nil, errors.New("claim accounting requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if q == nil {
		return nil, errors.New("claim accounting requires query source")
	}
	// Iter3525: the public usage API must fail closed on invalid accounting
	// intervals. Otherwise an inverted or zero window silently reports zero
	// consumption, which is unsafe for any caller using it as a budget guard.
	if dayStart.IsZero() || dayEnd.IsZero() || !dayStart.Before(dayEnd) {
		return nil, fmt.Errorf("invalid claim accounting window")
	}
	if err := validateUsageStatuses3528(statuses); err != nil {
		return nil, err
	}
	if len(statuses) == 0 {
		return big.NewInt(0), nil
	}

	placeholders := make([]string, len(statuses))
	args := make([]any, 0, len(statuses)+3)
	args = append(args, formatBudgetBound(dayStart), formatBudgetBound(dayEnd))
	whereToken := ""
	if tokenID != "" {
		whereToken = " AND r.token_id = ?"
		args = append(args, tokenID)
	}
	for i, status := range statuses {
		placeholders[i] = "?"
		args = append(args, string(status))
	}

	rows, err := q.QueryContext(ctx, `
		SELECT r.id, r.amount_wei, typeof(r.amount_wei),
               COALESCE(p.approved_at, r.accounting_at_3675, r.created_at),
               typeof(COALESCE(p.approved_at, r.accounting_at_3675, r.created_at))
        FROM requests AS r
        LEFT JOIN claim_approval_policy_snapshots_3300 AS p ON p.claim_id = r.id
        WHERE ((unixepoch(COALESCE(p.approved_at, r.accounting_at_3675, r.created_at)) >= unixepoch(?)
            AND unixepoch(COALESCE(p.approved_at, r.accounting_at_3675, r.created_at)) <= unixepoch(?))
            OR unixepoch(COALESCE(p.approved_at, r.accounting_at_3675, r.created_at)) IS NULL)`+whereToken+`
			AND r.status IN (`+strings.Join(placeholders, ", ")+`)
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	total := big.NewInt(0)
	for rows.Next() {
		var claimID, amountWei, storageClass, createdAt, timestampClass string
		if err := rows.Scan(&claimID, &amountWei, &storageClass, &createdAt, &timestampClass); err != nil {
			return nil, err
		}
		amount, ok := new(big.Int).SetString(amountWei, 10)
		if !ok || amount.Sign() < 0 || amountWei != amount.String() || storageClass != "text" {
			return nil, fmt.Errorf("invalid stored amount wei for claim %q: %s", claimID, amountWei)
		}
		// Iter3565: approved claims are accounted by their immutable approval
		// snapshot time, not caller-controlled historical CreatedAt. Legacy
		// claims without a snapshot retain CreatedAt for compatibility.
		// Iter3535: reject timestamps stored as BLOB/numeric even if their
		// bytes happen to parse as RFC3339; persisted audit evidence is TEXT.
		if timestampClass != "text" {
			return nil, fmt.Errorf("invalid stored claim timestamp storage class for claim %q: %s", claimID, timestampClass)
		}
		// Iter3519: RFC3339Nano strings are not lexicographically ordered when
		// fractional precision differs. SQLite selects a coarse second range;
		// Go enforces the exact nanosecond [start,end) boundary.
		created, err := parseTime(createdAt)
		if err != nil {
			return nil, fmt.Errorf("invalid stored claim timestamp for claim %q: %w", claimID, err)
		}
		if !created.Before(dayStart) && created.Before(dayEnd) {
			total.Add(total, amount)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return total, nil
}

func formatBudgetBound(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000000000Z07:00")
}

type claimScanner interface {
	Scan(dest ...any) error
}

func scanClaim(scanner claimScanner) (domain.Claim, error) {
	var (
		id             string
		address        string
		tokenID        string
		tokenSymbol    string
		tokenType      string
		tokenAddress   string
		tokenDecimals  int
		amountWei      string
		status         string
		reason         string
		retryCount     int
		nextAttemptAt  sql.NullString
		campaignID     string
		invitationCode string
		createdAt      string
		updatedAt      string
	)

	if err := scanner.Scan(&id, &address, &tokenID, &tokenSymbol, &tokenType, &tokenAddress, &tokenDecimals, &amountWei, &status, &reason, &retryCount, &nextAttemptAt, &campaignID, &invitationCode, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Claim{}, ErrNotFound
		}
		return domain.Claim{}, err
	}

	// Iter868: reject corrupt persisted recipients before payout selection.
	if !common.IsHexAddress(address) {
		return domain.Claim{}, fmt.Errorf("invalid stored claim recipient address for %q", id)
	}

	amount, ok := new(big.Int).SetString(amountWei, 10)
	// Iter3531: a persisted claim is itself an accounting and payout input.
	// Reject noncanonical or negative amounts even on direct/idempotent reads;
	// usage aggregators already enforce the same representation.
	if !ok || amount.Sign() < 0 || amountWei != amount.String() {
		return domain.Claim{}, fmt.Errorf("invalid stored amount wei: %s", amountWei)
	}
	if !domain.IsValidClaimStatus(domain.ClaimStatus(status)) {
		return domain.Claim{}, fmt.Errorf("invalid stored claim status: %s", status)
	}

	created, err := parseTime(createdAt)
	if err != nil {
		return domain.Claim{}, err
	}
	updated, err := parseTime(updatedAt)
	if err != nil {
		return domain.Claim{}, err
	}
	// Iter3549: a claim's persisted modification time must not precede its
	// creation time. Writers enforce this for new approvals, but historical
	// corruption must also fail closed on direct reads and worker recovery.
	if updated.Before(created) {
		return domain.Claim{}, fmt.Errorf("invalid stored claim chronology for %q: updated_at before created_at", id)
	}

	var nextAttempt *time.Time
	if nextAttemptAt.Valid {
		t, err := parseTime(nextAttemptAt.String)
		if err != nil {
			return domain.Claim{}, fmt.Errorf("invalid next_attempt_at: %w", err)
		}
		nextAttempt = &t
	}

	return domain.Claim{
		ID:             id,
		Address:        common.HexToAddress(address),
		TokenID:        tokenID,
		TokenSymbol:    tokenSymbol,
		TokenType:      domain.TokenType(tokenType),
		TokenAddress:   common.HexToAddress(tokenAddress),
		TokenDecimals:  tokenDecimals,
		AmountWei:      amount,
		Status:         domain.ClaimStatus(status),
		Reason:         reason,
		RetryCount:     retryCount,
		NextAttemptAt:  nextAttempt,
		CampaignID:     campaignID,
		InvitationCode: invitationCode,
		CreatedAt:      created,
		UpdatedAt:      updated,
	}, nil
}

func tokenAddressHex(address common.Address) string {
	if address == (common.Address{}) {
		return ""
	}
	return address.Hex()
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(s string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, s)
}

// ── QueueStore ───────────────────────────────────────────────────────────────

// Enqueue transitions only a newly received claim to queued. A repeated
// enqueue of an already queued claim is harmless, but a completed, rejected,
// or in-flight claim must never be moved back into the worker queue.
func (s *Store) Enqueue(ctx context.Context, claimID string) error {
	// Iter460: enqueue is a queue mutation and must share the same fenced
	// transaction as received recovery and dequeue. A separate pre-check
	// would permit reconciliation to acquire the fence before this UPDATE.
	if s == nil || s.db == nil {
		return errors.New("enqueue requires sqlite store")
	}
	if ctx == nil {
		return errors.New("enqueue requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if claimID == "" || claimID != strings.TrimSpace(claimID) {
		return errors.New("payout claim id must be canonical")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin enqueue tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return fmt.Errorf("enqueue blocked: %w", err)
	}
	// Iter1772: validate queued idempotent replays as well as received->queued.
	// Iter1683: direct enqueue is another received->queued authorization path.
	// Validate the target's durable evidence in the same fenced transaction;
	// otherwise malformed received rows bypass recovery's chronology checks.
	var rawID, rawCreated, rawUpdated, rawAmount string
	var amountType, decimalsType, retryType string
	var retries, decimals int
	inspectErr := tx.QueryRowContext(ctx, `SELECT id, created_at, updated_at, amount_wei, retry_count, token_decimals, typeof(amount_wei), typeof(token_decimals), typeof(retry_count)
		FROM requests WHERE id = ? AND status IN (?, ?)`, claimID, string(domain.ClaimStatusReceived), string(domain.ClaimStatusQueued)).
		Scan(&rawID, &rawCreated, &rawUpdated, &rawAmount, &retries, &decimals, &amountType, &decimalsType, &retryType)
	if inspectErr != nil && !errors.Is(inspectErr, sql.ErrNoRows) {
		return fmt.Errorf("inspect received claim before enqueue: %w", inspectErr)
	}
	nowTime := time.Now().UTC()
	if inspectErr == nil {
		amount, ok := new(big.Int).SetString(rawAmount, 10)
		if rawID == "" || rawID != strings.TrimSpace(rawID) || !ok || amount.Sign() <= 0 || rawAmount != amount.String() || amount.BitLen() > 256 || retries < 0 || decimals < 0 || decimals > 255 || amountType != "text" || decimalsType != "integer" || retryType != "integer" {
			return fmt.Errorf("invalid queueable claim evidence before enqueue for %q", claimID)
		}
		created, createdErr := parseTime(rawCreated)
		updated, updatedErr := parseTime(rawUpdated)
		if createdErr != nil || updatedErr != nil || updated.Before(created) || created.After(nowTime) || updated.After(nowTime) {
			return fmt.Errorf("invalid queueable chronology before enqueue for %q", claimID)
		}
	}
	now := formatTime(nowTime)
	result, err := tx.ExecContext(ctx, `
  UPDATE requests SET status = ?, updated_at = ?
  WHERE id = ? AND status = ?
    AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id = ?)
    AND NOT EXISTS (SELECT 1 FROM transactions WHERE request_id = ?)
 `, string(domain.ClaimStatusQueued), now, claimID, string(domain.ClaimStatusReceived), claimID, claimID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n > 0 {
		enqueuePrecommitCheckpoint2448(ctx)
		if err := ctx.Err(); err != nil {
			return err
		}
		return tx.Commit()
	}
	var status string
	err = tx.QueryRowContext(ctx, `SELECT status FROM requests WHERE id = ?`, claimID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	var signedHistory int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id = ?`, claimID).Scan(&signedHistory); err != nil {
		return fmt.Errorf("inspect signed history before enqueue: %w", err)
	}
	if signedHistory != 0 {
		return fmt.Errorf("claim %s cannot be enqueued: signed payout history requires manual review", claimID)
	}
	// Iter1768: a durable transaction is payout evidence even if its signed
	// attempt journal is missing. Check idempotent queued replay as well.
	var transactionHistory int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id = ?`, claimID).Scan(&transactionHistory); err != nil {
		return fmt.Errorf("inspect transaction history before enqueue: %w", err)
	}
	if transactionHistory != 0 {
		return fmt.Errorf("claim %s cannot be enqueued: transaction history requires manual review", claimID)
	}
	if status == string(domain.ClaimStatusQueued) {
		enqueuePrecommitCheckpoint2448(ctx)
		if err := ctx.Err(); err != nil {
			return err
		}
		return tx.Commit()
	}
	return fmt.Errorf("claim %s cannot be enqueued from status %s", claimID, status)
}

// RecoverReceivedClaims repairs the durable gap between a committed claim
// and a failed or interrupted enqueue. It never changes in-flight or terminal
// claims. The bounded selection avoids monopolizing a busy SQLite writer.
func (s *Store) RecoverReceivedClaims(ctx context.Context, limit int) (_ int, resultErr error) {
	// Iter463: reject malformed operator calls before any recovery mutation.
	if s == nil || s.db == nil {
		return 0, errors.New("received recovery requires sqlite store")
	}
	if ctx == nil {
		return 0, errors.New("received recovery requires context")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if limit <= 0 {
		return 0, nil
	}
	// Iter376: the received->queued repair is a worker mutation too. Its
	// fencing check and UPDATE must share one transaction, otherwise a
	// reconciler can acquire the lease between them.
	// Pin the connection so a failed COMMIT/rollback cannot return an
	// unknown transaction state to another HTTP or worker operation.
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return 0, queueBeginError6572_1(domain.QueueRecover6572_1, err)
	}
	defer conn.Close()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, queueBeginError6572_1(domain.QueueRecover6572_1, fmt.Errorf("begin received recovery: %w", err))
	}
	commitAttempted := false
	defer finishQueueTx6572_1(conn, tx, domain.QueueRecover6572_1, &commitAttempted, &resultErr)
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return 0, fmt.Errorf("received recovery blocked: %w", err)
	}
	// Iter458: do not silently repair a received claim that has ever had a
	// signed payout. Detect corruption before any update in the same transaction.
	var replayClaim string
	err = tx.QueryRowContext(ctx, `SELECT r.id FROM requests r
		JOIN signed_transaction_attempts a ON a.claim_id = r.id
		WHERE r.status = ? LIMIT 1`, string(domain.ClaimStatusReceived)).Scan(&replayClaim)
	if err == nil {
		return 0, fmt.Errorf("received recovery blocked by signed payout history for claim %s", replayClaim)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("inspect signed history before received recovery: %w", err)
	}
	// Iter1761: a received claim with an existing transaction journal is not
	// an unsigned startup orphan. Even if its signed-attempt journal was
	// deleted or never written, requeueing it could authorize a second payout.
	// Reject the entire inventory before any state mutation, including claims
	// that would fall outside the caller's LIMIT.
	var journalClaim string
	journalErr := tx.QueryRowContext(ctx, `SELECT r.id FROM requests r
		JOIN transactions t ON t.request_id = r.id
		WHERE r.status = ? LIMIT 1`, string(domain.ClaimStatusReceived)).Scan(&journalClaim)
	if journalErr == nil {
		return 0, fmt.Errorf("received recovery blocked by transaction history for claim %s", journalClaim)
	}
	if !errors.Is(journalErr, sql.ErrNoRows) {
		return 0, fmt.Errorf("inspect transaction history before received recovery: %w", journalErr)
	}
	// Iter1052: select candidates by exact RFC3339Nano instants, not
	// julianday (millisecond precision). Validate all received timestamps
	// before any mutation: malformed chronology must not silently reorder
	// or skip a stranded claim during startup recovery.
	rows, err := tx.QueryContext(ctx, `SELECT id, created_at, updated_at, amount_wei, retry_count, token_decimals, typeof(amount_wei), typeof(retry_count), typeof(token_decimals) FROM requests WHERE status = ?`, string(domain.ClaimStatusReceived))
	if err != nil {
		return 0, fmt.Errorf("inspect received chronology: %w", err)
	}
	type receivedCandidate struct {
		id      string
		created time.Time
	}
	// Iter1666: recovery writes updated_at using the current clock. Never
	// promote a received row whose creation lies in the future, because
	// that would manufacture an inverted lifecycle chronology.
	recoveryNow := time.Now().UTC()
	var candidates []receivedCandidate
	for rows.Next() {
		var id, raw, updatedRaw, amountRaw, amountType, retryType, decimalsType string
		var retryCount, decimals int
		if err := rows.Scan(&id, &raw, &updatedRaw, &amountRaw, &retryCount, &decimals, &amountType, &retryType, &decimalsType); err != nil {
			rows.Close()
			return 0, err
		}
		// Iter1675: a malformed durable claim identity must not be promoted
		// into the payout queue. Validate the full inventory before mutation.
		if id == "" || id != strings.TrimSpace(id) {
			rows.Close()
			return 0, fmt.Errorf("invalid received claim identity %q", id)
		}
		// Iter1754: reject corrupt storage classes before Go Scan coercion can
		// turn BLOB or other SQLite values into payout authorization.
		if amountType != "text" || retryType != "integer" || decimalsType != "integer" {
			rows.Close()
			return 0, fmt.Errorf("invalid received storage types for claim %s: amount=%s retry=%s decimals=%s", id, amountType, retryType, decimalsType)
		}
		// Iter1678: received recovery is a payout-queue authorization.
		// A corrupted or non-positive durable amount must block the entire
		// recovery transaction, not merely fail on a later dequeue attempt.
		amount, validAmount := new(big.Int).SetString(amountRaw, 10)
		if !validAmount || amount.Sign() <= 0 || amount.BitLen() > 256 || amountRaw != amount.String() {
			rows.Close()
			return 0, fmt.Errorf("invalid received amount for claim %s: %q", id, amountRaw)
		}
		// Iter1679: negative retry counts indicate corrupt durable state.
		// Fail the entire batch before any queued transition.
		// Iter1758: received claims must also carry EVM-representable token
		// decimals before recovery can authorize a new payout attempt.
		if decimals < 0 || decimals > 255 {
			rows.Close()
			return 0, fmt.Errorf("invalid received token decimals for claim %s: %d", id, decimals)
		}
		if retryCount < 0 {
			rows.Close()
			return 0, fmt.Errorf("invalid received retry count for claim %s: %d", id, retryCount)
		}
		created, err := parseTime(raw)
		if err != nil {
			rows.Close()
			return 0, fmt.Errorf("invalid received chronology for claim %s: %w", id, err)
		}
		// Iter1054: a received record whose last update precedes creation
		// cannot safely be promoted into the payout queue. Validate the
		// entire inventory before performing any recovery transition.
		updated, err := parseTime(updatedRaw)
		if err != nil || updated.Before(created) || created.After(recoveryNow) || updated.After(recoveryNow) {
			rows.Close()
			return 0, fmt.Errorf("invalid received update chronology for claim %s: created=%q updated=%q", id, raw, updatedRaw)
		}
		candidates = append(candidates, receivedCandidate{id: id, created: created})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].created.Equal(candidates[j].created) {
			return candidates[i].id < candidates[j].id
		}
		return candidates[i].created.Before(candidates[j].created)
	})
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}
	var n int64
	for _, candidate := range candidates {
		result, err := tx.ExecContext(ctx, `UPDATE requests SET status = ?, updated_at = ?
			WHERE id = ? AND status = ? AND NOT EXISTS
			(SELECT 1 FROM signed_transaction_attempts WHERE claim_id = requests.id)`,
			string(domain.ClaimStatusQueued), formatTime(recoveryNow), candidate.id, string(domain.ClaimStatusReceived))
		if err != nil {
			return 0, err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return 0, err
		}
		if affected != 1 {
			return 0, fmt.Errorf("received recovery lost claim %s", candidate.id)
		}
		n += affected
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	commitAttempted = true
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(n), nil
}

// DequeueBatch picks up to n queued claims (skipping those whose next_attempt_at
// is still in the future), transitions them to 'sending', and returns them.
func (s *Store) DequeueBatch(ctx context.Context, n int) ([]domain.Claim, error) {
	// Iter464: invalid callers must not bypass reservation safety checks.
	if s == nil || s.db == nil {
		return nil, errors.New("dequeue requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("dequeue requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if n <= 0 {
		return nil, nil
	}
	// The SQLite payout lane is intentionally serialized. A single call
	// must never reserve multiple claims before any of them has a signed
	// journal entry; otherwise the sending-state gate below is bypassed.
	if n > 1 {
		n = 1
	}
	now := time.Now().UTC()
	nowStr := formatTime(now)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin dequeue tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	// Iter357: legacy queue callers must respect the same reconciliation fence.
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return nil, err
	}
	// A signed payout may have reached the network even when its broadcast
	// result was lost. Do not reserve any further claim while that evidence
	// remains unresolved. Perform this check in the reservation transaction,
	// so independent workers observe the database-level safety gate.
	var pendingClaim string
	err = tx.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts WHERE resolved_at IS NULL LIMIT 1`).Scan(&pendingClaim)
	if err == nil {
		return nil, fmt.Errorf("dequeue blocked by %w: claim %s", ErrUnresolvedSignedTransaction, pendingClaim)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("check unresolved signed attempts before dequeue: %w", err)
	}

	// Iter459: resolved signed history in a queueable state is not a new
	// payout authorization. Guard the legacy dequeue path transactionally,
	// including callers that did not opt into the worker preflight.
	var replayClaim string
	err = tx.QueryRowContext(ctx, `SELECT r.id FROM requests r
		JOIN signed_transaction_attempts a ON a.claim_id = r.id
		WHERE r.status IN ('received', 'validated', 'queued', 'paused') LIMIT 1`).Scan(&replayClaim)
	if err == nil {
		return nil, fmt.Errorf("dequeue blocked by signed payout history in queueable claim %s", replayClaim)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("inspect signed history before dequeue: %w", err)
	}
	// Iter1762: a durable transaction row is payout history even when its
	// signed-attempt record is missing. A queueable claim with such history
	// must never receive another reservation; inspect globally before LIMIT.
	var transactionReplayClaim string
	transactionReplayErr := tx.QueryRowContext(ctx, `SELECT r.id FROM requests r
		JOIN transactions t ON t.request_id = r.id
		WHERE r.status IN ('received', 'validated', 'queued', 'paused') LIMIT 1`).Scan(&transactionReplayClaim)
	if transactionReplayErr == nil {
		return nil, fmt.Errorf("dequeue blocked by transaction history in queueable claim %s", transactionReplayClaim)
	}
	if !errors.Is(transactionReplayErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("inspect transaction history before dequeue: %w", transactionReplayErr)
	}
	// Legacy batch callers must not bypass the exclusive worker's safety
	// barrier. A pre-existing sending reservation may represent an unknown
	// broadcast even if its journal is absent or already marked resolved.
	var sendingClaim string
	err = tx.QueryRowContext(ctx, `SELECT id FROM requests WHERE status = ? LIMIT 1`, string(domain.ClaimStatusSending)).Scan(&sendingClaim)
	if err == nil {
		return nil, fmt.Errorf("dequeue blocked by existing sending reservation %s", sendingClaim)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("inspect sending reservations before dequeue: %w", err)
	}

	// Iter1681: scanClaim intentionally preserves historical zero/nil read
	// semantics for idempotent replay and unsigned-reservation diagnostics.
	// Payout reservation is stricter: inspect the entire queued inventory
	// using its original TEXT representation before selecting any claim.
	amountRows, err := tx.QueryContext(ctx, `SELECT id, amount_wei, token_decimals, retry_count, typeof(amount_wei), typeof(token_decimals), typeof(retry_count) FROM requests WHERE status = ?`, string(domain.ClaimStatusQueued))
	if err != nil {
		return nil, fmt.Errorf("inspect queued amounts: %w", err)
	}
	for amountRows.Next() {
		var id, raw, amountType, decimalsType, retryType string
		var decimals, retries int
		if err := amountRows.Scan(&id, &raw, &decimals, &retries, &amountType, &decimalsType, &retryType); err != nil {
			amountRows.Close()
			return nil, err
		}
		amount, ok := new(big.Int).SetString(raw, 10)
		if !ok || amount.Sign() <= 0 || amount.BitLen() > 256 || raw != amount.String() ||
			decimals < 0 || decimals > 255 || retries < 0 ||
			amountType != "text" || decimalsType != "integer" || retryType != "integer" {
			amountRows.Close()
			return nil, fmt.Errorf("invalid queued amount for claim %q: %q", id, raw)
		}
	}
	if err := amountRows.Err(); err != nil {
		amountRows.Close()
		return nil, err
	}
	if err := amountRows.Close(); err != nil {
		return nil, err
	}

	// Iter2857: scanClaim can coerce SQLite BLOB values into Go strings.
	// Legacy dequeue is an economic reservation boundary: validate durable
	// timestamp storage classes and canonical spellings for the ENTIRE queue,
	// including deferred claims, before selecting or mutating any request.
	// This also rejects NULL lifecycle evidence and malformed retry deadlines.
	chronologyRows, err := tx.QueryContext(ctx, `SELECT id, address, created_at, updated_at, next_attempt_at,
		typeof(id), typeof(address), typeof(created_at), typeof(updated_at), typeof(next_attempt_at),
		token_type, token_address, typeof(token_type), typeof(token_address),
		typeof(reason), typeof(token_id), typeof(token_symbol), typeof(campaign_id), typeof(invitation_code), typeof(status),
		reason, token_id, token_symbol, campaign_id, invitation_code
		FROM requests WHERE status = ?`, string(domain.ClaimStatusQueued))
	if err != nil {
		return nil, fmt.Errorf("inspect queued chronology: %w", err)
	}
	for chronologyRows.Next() {
		var id, address string
		var createdRaw, updatedRaw, nextRaw sql.NullString
		var idType, addressType, createdType, updatedType, nextType string
		var tokenType, tokenAddress, tokenTypeStorage, tokenAddressStorage string
		var reasonStorage, tokenIDStorage, symbolStorage, campaignStorage, invitationStorage, statusStorage string
		var reasonValue, tokenIDValue, symbolValue, campaignValue, invitationValue string
		if err := chronologyRows.Scan(&id, &address, &createdRaw, &updatedRaw, &nextRaw, &idType, &addressType, &createdType, &updatedType, &nextType, &tokenType, &tokenAddress, &tokenTypeStorage, &tokenAddressStorage, &reasonStorage, &tokenIDStorage, &symbolStorage, &campaignStorage, &invitationStorage, &statusStorage, &reasonValue, &tokenIDValue, &symbolValue, &campaignValue, &invitationValue); err != nil {
			chronologyRows.Close()
			return nil, fmt.Errorf("scan queued chronology: %w", err)
		}
		created, createdErr := parseTime(createdRaw.String)
		updated, updatedErr := parseTime(updatedRaw.String)
		// Iter2859: the claim ID is the payout's durable identity. SQLite
		// permits a BLOB in a TEXT primary key, and Scan can coerce it to a
		// string. Reject that ambiguity across the whole inventory.
		// Iter2860: a valid-looking recipient coerced from a BLOB is not
		// valid durable EVM evidence. Fail closed before any payout reservation.
		// Iter2863: internal ASCII control bytes make claim identifiers ambiguous
		// in logs, RPC correlation and recovery even without edge whitespace.
		invalid := idType != "text" || !utf8.ValidString(id) || id == "" || strings.TrimSpace(id) != id || strings.IndexFunc(id, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 ||
			addressType != "text" || !common.IsHexAddress(address) || common.HexToAddress(address) == (common.Address{}) ||
			// Iter2861: reject coerced BLOB token identities for deferred claims too.
			tokenTypeStorage != "text" || tokenAddressStorage != "text" ||
			(tokenType != "" && tokenType != string(domain.TokenTypeNative) && tokenType != string(domain.TokenTypeERC20)) ||
			(tokenType == string(domain.TokenTypeERC20) && (!common.IsHexAddress(tokenAddress) || common.HexToAddress(tokenAddress) == (common.Address{}))) ||
			// Iter2862: metadata and state must not be silently coerced from BLOB.
			reasonStorage != "text" || tokenIDStorage != "text" || symbolStorage != "text" ||
			campaignStorage != "text" || invitationStorage != "text" || statusStorage != "text" ||
			// Iter2865: TEXT affinity does not guarantee valid UTF-8. Corrupt
			// metadata must not pass the global queue preflight, even when
			// attached to a deferred claim that is not being reserved now.
			!utf8.ValidString(reasonValue) || !utf8.ValidString(tokenIDValue) ||
			!utf8.ValidString(symbolValue) || !utf8.ValidString(campaignValue) ||
			!utf8.ValidString(invitationValue) || !utf8.ValidString(tokenType) ||
			!utf8.ValidString(tokenAddress) || !utf8.ValidString(address) ||
			createdType != "text" || updatedType != "text" || !createdRaw.Valid || !updatedRaw.Valid ||
			createdErr != nil || updatedErr != nil || createdRaw.String != formatTime(created) || updatedRaw.String != formatTime(updated) ||
			updated.Before(created) || created.After(now) || updated.After(now)
		if nextRaw.Valid {
			next, nextErr := parseTime(nextRaw.String)
			invalid = invalid || nextType != "text" || nextErr != nil || nextRaw.String != formatTime(next)
		} else {
			invalid = invalid || nextType != "null"
		}
		if invalid {
			chronologyRows.Close()
			// Iter3560: distinguish recipient corruption from chronology corruption.
			// Both fail closed before any reservation, but retaining the precise
			// recipient error preserves operational diagnostics and regression intent.
			if addressType != "text" || !common.IsHexAddress(address) || common.HexToAddress(address) == (common.Address{}) {
				return nil, fmt.Errorf("invalid stored claim recipient address for %q", id)
			}
			return nil, fmt.Errorf("invalid queued chronology storage for claim %q", id)
		}
	}
	if err := chronologyRows.Err(); err != nil {
		chronologyRows.Close()
		return nil, err
	}
	if err := chronologyRows.Close(); err != nil {
		return nil, err
	}

	// Iter866: SQLite julianday has millisecond precision. Do not LIMIT 1
	// before checking exact timestamps: a rounded-up future retry could
	// otherwise starve an eligible request later in the queue. Iterate in
	// deterministic order and stop after finding the single eligible claim.
	rows, err := tx.QueryContext(ctx, `
		SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
		FROM requests
		WHERE status = ?
		-- Iter1831: every queued row is validated and the oldest eligible
		-- instant is chosen in Go below. SQLite julianday() has millisecond
		-- rounding and its ordering is neither needed nor authoritative.
		-- A stable primary-key scan avoids misleading chronological SQL.
		ORDER BY id ASC
	`, string(domain.ClaimStatusQueued))
	if err != nil {
		return nil, fmt.Errorf("query queued claims: %w", err)
	}
	var claims []domain.Claim
	for rows.Next() {
		claim, err := scanClaim(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		// Iter869: legacy reservations must not authorize malformed queued
		// evidence merely because scanClaim can decode its scalar fields.
		// Validate every row, including deferred ones, before any mutation.
		if err := validateLegacyQueuedClaim869(claim, now); err != nil {
			rows.Close()
			return nil, err
		}
		if validateLegacyDequeueSchedule865(claim, now) != nil {
			continue // Not yet eligible at nanosecond precision.
		}
		// Iter1053: SQLite julianday rounds submillisecond chronology.
		// Select the actual oldest eligible instant across the entire inventory,
		// while still validating every queued row before reserving anything.
		if len(claims) == 0 {
			claims = append(claims, claim)
		} else if claim.CreatedAt.Before(claims[0].CreatedAt) ||
			(claim.CreatedAt.Equal(claims[0].CreatedAt) && claim.ID < claims[0].ID) {
			claims[0] = claim
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for _, claim := range claims {
		result, err := tx.ExecContext(ctx, `
			UPDATE requests
			SET status = ?, updated_at = ?
			WHERE id = ? AND status = ?
		`, string(domain.ClaimStatusSending), nowStr, claim.ID, string(domain.ClaimStatusQueued))
		if err != nil {
			return nil, fmt.Errorf("transition to sending %s: %w", claim.ID, err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return nil, fmt.Errorf("check transition to sending %s: %w", claim.ID, err)
		}
		if affected != 1 {
			return nil, fmt.Errorf("claim %s was no longer queued during dequeue", claim.ID)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit dequeue tx: %w", err)
	}
	return claims, nil
}

// validateLegacyQueuedClaim869 fails closed on corrupt queued evidence even
// when the record is not the selected payout candidate.
func validateLegacyQueuedClaim869(claim domain.Claim, now time.Time) error {
	if claim.ID == "" || claim.ID != strings.TrimSpace(claim.ID) {
		return fmt.Errorf("invalid queued claim id %q", claim.ID)
	}
	if claim.AmountWei == nil || claim.AmountWei.Sign() <= 0 {
		return fmt.Errorf("invalid queued claim amount for %q", claim.ID)
	}
	if claim.RetryCount < 0 {
		return fmt.Errorf("invalid queued claim retry count for %q", claim.ID)
	}
	if claim.UpdatedAt.Before(claim.CreatedAt) {
		return fmt.Errorf("invalid queued claim chronology for %q", claim.ID)
	}
	// Iter1674: use the same fixed reservation instant for chronology and
	// retry eligibility. Reading the clock again per row can admit a future
	// lifecycle observation that became current during a slow inventory scan.
	// Iter1671: queued lifecycle timestamps are durable observations, not
	// scheduling hints. Future retry eligibility belongs to next_attempt_at.
	// Reject future lifecycle evidence even when another row is eligible:
	// otherwise the legacy dequeue silently ignores corrupted inventory.
	if claim.CreatedAt.After(now) || claim.UpdatedAt.After(now) {
		return fmt.Errorf("invalid queued claim chronology in future for %q", claim.ID)
	}
	return nil
}

// validateLegacyDequeueSchedule865 uses full Go timestamp precision instead of
// trusting SQLite julianday eligibility, which rounds sub-millisecond retries.
func validateLegacyDequeueSchedule865(claim domain.Claim, now time.Time) error {
	if claim.NextAttemptAt != nil && claim.NextAttemptAt.After(now) {
		return fmt.Errorf("legacy dequeue blocked by premature SQLite schedule selection for claim %q", claim.ID)
	}
	return nil
}

// ReleaseUnsentClaim reverses a reservation only when no signed attempt has
// EVER been recorded for this claim. A resolved journal entry is evidence of
// a previous broadcast and must not be treated as permission to resend.
// Callers must never invoke this after calling Sender.Send: the network may
// have accepted a transaction even when the sender returned an error.
// validateSendingEvidence1685 is shared by both unsigned sending exits.
// Fail closed before any sending->queued/failed mutation, under the same fence.
func validateSendingEvidence1685(ctx context.Context, tx *sql.Tx, claimID string, nowTime time.Time) error {
	var rawID, rawCreated, rawUpdated, rawAmount, rawAddress, addressType, amountType, retryType, decimalsType, createdType, updatedType string
	var retries, decimals int
	var rawNext sql.NullString
	var nextType string
	inspectErr := tx.QueryRowContext(ctx, `SELECT id, created_at, updated_at, amount_wei, retry_count, token_decimals, address, typeof(address),
		       typeof(amount_wei), typeof(retry_count), typeof(token_decimals), typeof(created_at), typeof(updated_at),
               next_attempt_at, typeof(next_attempt_at)
		FROM requests WHERE id = ? AND status = ?`, claimID, string(domain.ClaimStatusSending)).
		Scan(&rawID, &rawCreated, &rawUpdated, &rawAmount, &retries, &decimals, &rawAddress, &addressType, &amountType, &retryType, &decimalsType, &createdType, &updatedType, &rawNext, &nextType)
	if inspectErr != nil && !errors.Is(inspectErr, sql.ErrNoRows) {
		return fmt.Errorf("inspect sending claim before release: %w", inspectErr)
	}
	// Iter1986: direct unsigned exits must not bypass the recovery inventory
	// recipient validation. A BLOB coerced to a valid address or the zero
	// address cannot authorize a sending->queued/failed transition.
	// Iter1757: every sending-state mutation must enforce the same EVM
	// numeric bounds and durable SQLite storage classes as the recovery
	// inventory; Scan coercion must not authorize a corrupted payout.
	if inspectErr == nil {
		amount, ok := new(big.Int).SetString(rawAmount, 10)
		if rawID == "" || !utf8.ValidString(rawID) || rawID != strings.TrimSpace(rawID) || strings.IndexFunc(rawID, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 || addressType != "text" || !common.IsHexAddress(rawAddress) || common.HexToAddress(rawAddress) == (common.Address{}) || !ok || amount.Sign() <= 0 || amount.BitLen() > 256 || rawAmount != amount.String() || retries < 0 ||
			decimals < 0 || decimals > 255 || amountType != "text" || retryType != "integer" || decimalsType != "integer" || createdType != "text" || updatedType != "text" {
			return fmt.Errorf("invalid sending claim evidence before release for %q", claimID)
		}
		// Iter1985: optional retry scheduling evidence is also inspected on
		// direct sending exits, not solely through ListStuckSending. NULL is
		// legitimate; a non-NULL deadline must be canonical UTC TEXT.
		if rawNext.Valid {
			next, nextErr := parseTime(rawNext.String)
			if nextType != "text" || nextErr != nil || rawNext.String != formatTime(next) {
				return fmt.Errorf("invalid sending retry deadline before release for %q", claimID)
			}
		}
		created, createdErr := parseTime(rawCreated)
		updated, updatedErr := parseTime(rawUpdated)
		// Iter1983: direct release is a security boundary independently of the
		// recovery inventory. Reject noncanonical timestamp spellings and BLOB
		// storage before mutating the unsigned reservation. Otherwise a caller
		// could bypass ListStuckSending's strict snapshot validation.
		if createdErr != nil || updatedErr != nil || rawCreated != formatTime(created) || rawUpdated != formatTime(updated) || updated.Before(created) || created.After(nowTime) || updated.After(nowTime) {
			return fmt.Errorf("invalid sending chronology before release for %q", claimID)
		}
	}
	// Iter1988: direct unsigned exits must validate the token identity even
	// when the caller never enumerated ListStuckSending. A malformed ERC20
	// contract or unknown token type cannot be requeued for another payout.
	// SQLite Scan may coerce BLOB into text; check storage classes explicitly.
	if inspectErr == nil {
		var tokenType, tokenAddress, typeStorage, addressStorage string
		if err := tx.QueryRowContext(ctx, `SELECT token_type, token_address, typeof(token_type), typeof(token_address)
			FROM requests WHERE id = ? AND status = ?`, claimID, string(domain.ClaimStatusSending)).
			Scan(&tokenType, &tokenAddress, &typeStorage, &addressStorage); err != nil {
			return fmt.Errorf("inspect sending token identity for %q: %w", claimID, err)
		}
		if typeStorage != "text" || addressStorage != "text" || !utf8.ValidString(tokenType) || !utf8.ValidString(tokenAddress) ||
			(tokenType != "" && tokenType != string(domain.TokenTypeNative) && tokenType != string(domain.TokenTypeERC20)) ||
			(tokenType == string(domain.TokenTypeERC20) && (!common.IsHexAddress(tokenAddress) || common.HexToAddress(tokenAddress) == (common.Address{}))) {
			return fmt.Errorf("invalid sending token identity before release for %q", claimID)
		}
	}
	// Iter2869: direct unsigned exits must reject invalid UTF-8 in TEXT
	// metadata, matching the queue-wide reservation preflight.
	// Iter1994: unsigned direct exits must not bypass the metadata storage
	// integrity enforced by the recovery inventory. SQLite can coerce BLOB
	// values into strings when Scan targets a Go string, so inspect typeof
	// inside the same transaction before authorizing another payout attempt.
	if inspectErr == nil {
		var reasonType, tokenIDType, tokenSymbolType, campaignType, invitationType, idType, statusType string
		var reason, tokenID, tokenSymbol, campaignID, invitationCode, persistedID, persistedStatus string
		if err := tx.QueryRowContext(ctx, `SELECT reason, token_id, token_symbol, campaign_id, invitation_code, id, status,
			typeof(reason), typeof(token_id), typeof(token_symbol),
			typeof(campaign_id), typeof(invitation_code), typeof(id), typeof(status)
			FROM requests WHERE id = ? AND status = ?`, claimID, string(domain.ClaimStatusSending)).
			Scan(&reason, &tokenID, &tokenSymbol, &campaignID, &invitationCode, &persistedID, &persistedStatus,
				&reasonType, &tokenIDType, &tokenSymbolType, &campaignType, &invitationType, &idType, &statusType); err != nil {
			return fmt.Errorf("inspect sending metadata storage for %q: %w", claimID, err)
		}
		// Iter2875: Fail rejects control characters in new reasons, but an
		// existing sending row can carry legacy/corrupt reason evidence.
		// Do not authorize either unsigned exit using that row: the next
		// queue inventory would otherwise be inconsistent with the retry
		// boundary and control bytes could forge operator log records.
		if strings.IndexFunc(reason, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
			return fmt.Errorf("invalid sending reason control characters before release for %q", claimID)
		}
		if reasonType != "text" || tokenIDType != "text" || tokenSymbolType != "text" ||
			campaignType != "text" || invitationType != "text" || idType != "text" || statusType != "text" ||
			!utf8.ValidString(reason) || !utf8.ValidString(tokenID) || !utf8.ValidString(tokenSymbol) ||
			!utf8.ValidString(campaignID) || !utf8.ValidString(invitationCode) ||
			!utf8.ValidString(persistedID) || !utf8.ValidString(persistedStatus) {
			return fmt.Errorf("invalid sending metadata storage evidence before release for %q", claimID)
		}
	}
	return nil
}

func (s *Store) ReleaseUnsentClaim(ctx context.Context, claimID string) error {
	// Iter467: never release a payout reservation on malformed input.
	if s == nil || s.db == nil {
		return errors.New("release unsent claim requires sqlite store")
	}
	if ctx == nil {
		return errors.New("release unsent claim requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if claimID == "" || claimID != strings.TrimSpace(claimID) {
		return errors.New("release claim id must be canonical")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return err
	}
	nowTime := time.Now().UTC()
	if err := validateSendingEvidence1685(ctx, tx, claimID, nowTime); err != nil {
		return err
	}
	// Iter2879: unsigned release changes only status and updated_at. Keep a
	// snapshot of retry and metadata fields so an AFTER trigger cannot silently
	// reset the retry budget or replace the reason while reporting success.
	var originalReason string
	var originalRetries int64
	var originalNext sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT reason, retry_count, next_attempt_at FROM requests WHERE id=? AND status=?`, claimID, string(domain.ClaimStatusSending)).
		Scan(&originalReason, &originalRetries, &originalNext); err != nil {
		return fmt.Errorf("snapshot unsigned release %q: %w", claimID, err)
	}
	// Iter2880: an unsigned release must not rewrite immutable payout identity.
	// SQLite AFTER triggers can mutate these columns while RowsAffected still
	// reports success. Compare SQLite-quoted values to preserve NULL/type/bytes.
	identityBefore, err := unsignedReleaseIdentity2880(ctx, tx, claimID)
	if err != nil {
		return fmt.Errorf("snapshot unsigned release identity %q: %w", claimID, err)
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE requests SET status = ?, updated_at = ?
		WHERE id = ? AND status = ?
          AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id = ?)
          AND NOT EXISTS (SELECT 1 FROM transactions WHERE request_id = ?)
	`, string(domain.ClaimStatusQueued), formatTime(nowTime),
		claimID, string(domain.ClaimStatusSending), claimID, claimID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("claim %s cannot release unsent reservation", claimID)
	}
	// Iter2877: RowsAffected counts the outer UPDATE even when an AFTER
	// trigger restores sending, changes the chronology, or inserts payout
	// evidence. Validate the durable release before committing: a false
	// success would permit a second reservation despite unresolved evidence.
	var persistedStatus, persistedUpdated string
	if err := tx.QueryRowContext(ctx, `SELECT status, updated_at FROM requests WHERE id = ?`, claimID).
		Scan(&persistedStatus, &persistedUpdated); err != nil {
		return fmt.Errorf("verify unsigned release %q: %w", claimID, err)
	}
	if persistedStatus != string(domain.ClaimStatusQueued) || persistedUpdated != formatTime(nowTime) {
		return fmt.Errorf("unsigned release %q did not persist atomically", claimID)
	}
	var persistedReason string
	var persistedRetries int64
	var persistedNext sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT reason, retry_count, next_attempt_at FROM requests WHERE id=?`, claimID).
		Scan(&persistedReason, &persistedRetries, &persistedNext); err != nil {
		return fmt.Errorf("verify unsigned release metadata %q: %w", claimID, err)
	}
	if persistedReason != originalReason || persistedRetries != originalRetries || persistedNext != originalNext {
		return fmt.Errorf("unsigned release %q mutated retry metadata", claimID)
	}
	identityAfter, err := unsignedReleaseIdentity2880(ctx, tx, claimID)
	if err != nil {
		return fmt.Errorf("verify unsigned release identity %q: %w", claimID, err)
	}
	if identityAfter != identityBefore {
		return fmt.Errorf("unsigned release %q mutated payout identity", claimID)
	}
	var payoutEvidence int
	if err := tx.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?) + (SELECT COUNT(*) FROM transactions WHERE request_id=?)`, claimID, claimID).Scan(&payoutEvidence); err != nil {
		return err
	}
	if payoutEvidence != 0 {
		return fmt.Errorf("unsigned release %q introduced payout evidence", claimID)
	}
	// Iter2447: the reservation must not be released if the caller lost
	// authority after its final SQL mutation. Roll back and let recovery
	// reassess the still-sending claim under the reconciliation fence.
	releasePrecommitCheckpoint2447(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// Iter2884: include the historical reservation contract version in the
// immutable snapshot. A trigger must not silently upgrade a v0 reservation
// to v1 (or downgrade v1) when an unsigned exit is committed.
// unsignedReleaseIdentity2880 snapshots fields that ReleaseUnsentClaim is never
// authorized to modify. quote() retains the SQLite storage representation;
// comparing a fixed array avoids ambiguous concatenation of arbitrary strings.
func unsignedReleaseIdentity2880(ctx context.Context, tx terminalSQL6488_20, claimID string) ([12]string, error) {
	var values [12]string
	err := tx.QueryRowContext(ctx, `SELECT quote(address), quote(amount_wei), quote(idempotency_key),
		quote(created_at), quote(token_id), quote(token_symbol), quote(token_type),
		quote(token_address), quote(campaign_id), quote(invitation_code), quote(token_decimals),
        quote(signed_payout_reservation_version)
		FROM requests WHERE id=?`, claimID).Scan(&values[0], &values[1], &values[2],
		&values[3], &values[4], &values[5], &values[6], &values[7], &values[8], &values[9], &values[10], &values[11])
	return values, err
}

// Ack transitions a claim from 'sending' to 'sent' and persists the transaction
// record when tx contains a non-zero hash.  Both writes happen in a single
// database transaction.
// Private checkpoint used only by integration tests to pause a real Ack
// between its SQL writes and commit. It is not exposed to external callers.
type ackWriteCheckpointKey2304 struct{}

func ackWriteCheckpoint2304(ctx context.Context, step string) {
	if hook, ok := ctx.Value(ackWriteCheckpointKey2304{}).(func(string)); ok {
		hook(step)
	}
}

func (s *Store) Ack(ctx context.Context, claimID string, tx domain.Transaction) error {
	// Iter481: acknowledgement is a payout mutation. Never race an operator's
	// canonical reconciliation lease or dereference an invalid store/context.
	if s == nil || s.db == nil {
		return errors.New("ack claim requires sqlite store")
	}
	if ctx == nil {
		return errors.New("ack claim requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if claimID == "" || claimID != strings.TrimSpace(claimID) {
		return errors.New("payout claim id must be canonical")
	}
	now := formatTime(time.Now().UTC())

	dbTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin ack tx: %w", err)
	}
	defer dbTx.Rollback() //nolint:errcheck
	if err := rejectLiveReconciliationFence356(ctx, dbTx); err != nil {
		return err
	}

	// Iter2732: Ack is a terminal payout transition. It must never commit
	// while any SendTransaction RPC window is active (including another
	// process or a crashed sender whose marker awaits chain verification).
	// A success returned by an adapter is not permission to bypass this
	// durable boundary. The check shares the Ack writer transaction.
	var rpcWindows int
	if err := dbTx.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&rpcWindows); err != nil {
		return fmt.Errorf("inspect RPC window before ack: %w", err)
	}
	if rpcWindows != 0 {
		return errors.New("ack blocked by unresolved durable RPC broadcast window")
	}

	// Iter2281: Ack must preserve every sibling signed journal entry, not only
	// its own resolved_at. An AFTER INSERT/UPDATE trigger can corrupt a prior
	// payout without affecting the exact local witnesses below.
	journalSnapshotBefore2281, err := snapshotObservationJournal2255(ctx, dbTx)
	if err != nil {
		return fmt.Errorf("snapshot signed journal before ack: %w", err)
	}

	// Iter2283: freeze all requests, including siblings without signed journal.
	// Ack may only change its own status and updated_at; triggers must not
	// silently modify other payout reservations or accounting evidence.
	claimsBefore2283, err := snapshotAllObservationClaims2256(ctx, dbTx)
	if err != nil {
		return fmt.Errorf("snapshot requests before ack: %w", err)
	}

	// Iter2286: a trigger may forge reconciliation authority while Ack
	// writes a transaction. Preserve the exact lease row and SQLite types.
	fenceBefore2286, err := snapshotObservationFence2264(ctx, dbTx)
	if err != nil {
		return fmt.Errorf("snapshot reconciliation fence before ack: %w", err)
	}

	// Iter2285: Ack must not silently rewrite, remove or inject RPC
	// reconciliation observations through a transaction trigger.
	observationsBefore2285, err := snapshotObservationHistory2252(ctx, dbTx, int64(^uint64(0)>>1))
	if err != nil {
		return fmt.Errorf("snapshot observations before ack: %w", err)
	}

	transactionsBefore2284, err := snapshotAckTransactions2284(ctx, dbTx)
	if err != nil {
		return fmt.Errorf("snapshot transactions before ack: %w", err)
	}

	// Iter482: any signed history (including resolved rows) binds the claim
	// to exactly one transaction hash. A stale Ack must never attribute a
	// different transaction to a previously signed payout.
	var preparedHash, preparedHashStorage string
	var preparedAt, preparedAtStorage, resolvedAtStorage string
	var resolvedAt sql.NullString
	// Iter2000-2001: a signed journal is durable payout evidence, not merely
	// a matching hash. Fail closed when SQLite stores a noncanonical preparation
	// or resolution timestamp (including BLOB coerced by database/sql). Never
	// resolve a corrupt journal or mark its claim sent.
	// Iter1997: a BLOB hash can be coerced into Go string by database/sql.
	// Acknowledging such a journal would resolve untrusted signed evidence.
	// Enforce TEXT storage and a complete 32-byte hash before any mutation.
	journalErr := dbTx.QueryRowContext(ctx, `SELECT tx_hash, typeof(tx_hash), prepared_at, typeof(prepared_at), resolved_at, typeof(resolved_at)
		FROM signed_transaction_attempts WHERE claim_id = ?`, claimID).
		Scan(&preparedHash, &preparedHashStorage, &preparedAt, &preparedAtStorage, &resolvedAt, &resolvedAtStorage)
	if journalErr == nil {
		// Iter2190: a resolved signed journal cannot authorize another Ack
		// while its claim is still sending. This inconsistent crash/replay
		// state requires explicit reconciliation, not silent resolution replay.
		if resolvedAt.Valid {
			return fmt.Errorf("%w: sending claim has previously resolved signed attempt", ErrUnresolvedSignedTransaction)
		}
		// Iter2006: Ack must not resolve a prepared payout whose signed payload
		// metadata has been corrupted after PrepareSignedTransaction. The
		// terminal watcher validates these fields later, but that is too late
		// to authorize the irreversible sending -> sent transition.
		var invalidSignedMetadata int
		if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
			WHERE claim_id=? AND (
				typeof(signed_tx) <> 'blob' OR length(signed_tx)=0 OR
				typeof(nonce) <> 'integer' OR nonce < 0 OR
				typeof(chain_id) <> 'integer' OR chain_id <= 0 OR
				typeof(sender_address) <> 'text' OR length(sender_address) <> 42 OR
				substr(sender_address,1,2) <> '0x' OR
				substr(sender_address,3) GLOB '*[^0-9a-fA-F]*' OR
				substr(sender_address,3) = '0000000000000000000000000000000000000000'
			)`, claimID).Scan(&invalidSignedMetadata); err != nil {
			return fmt.Errorf("inspect signed journal metadata before ack: %w", err)
		}
		if invalidSignedMetadata != 0 {
			return fmt.Errorf("%w: malformed signed journal metadata", ErrUnresolvedSignedTransaction)
		}
		// Iter2009: metadata types alone cannot prove the signed bytes still match
		// the durable hash, nonce, chain and signer. Verify the RLP payload again
		// before the irreversible acknowledgement transition.
		if err := validateAckSignedPayload2009(ctx, dbTx, claimID, preparedHash, tx); err != nil {
			return err
		}
		preparedInstant, preparedErr := parseTime(preparedAt)
		// Iter2004: a journal prepared in the future cannot authorize a payout.
		// Capture the bound once so all journal timestamps share one UTC fence.
		journalNow := time.Now().UTC()
		if preparedAtStorage != "text" || preparedErr != nil || preparedAt != formatTime(preparedInstant) || preparedInstant.After(journalNow) {
			return fmt.Errorf("%w: malformed signed preparation timestamp", ErrUnresolvedSignedTransaction)
		}
		if resolvedAt.Valid {
			resolvedInstant, resolvedErr := parseTime(resolvedAt.String)
			if resolvedAtStorage != "text" || resolvedErr != nil || resolvedAt.String != formatTime(resolvedInstant) || resolvedInstant.Before(preparedInstant) || resolvedInstant.After(journalNow) {
				return fmt.Errorf("%w: malformed signed resolution timestamp", ErrUnresolvedSignedTransaction)
			}
		} else if resolvedAtStorage != "null" {
			return fmt.Errorf("%w: invalid signed resolution storage", ErrUnresolvedSignedTransaction)
		}
		if preparedHashStorage != "text" || len(preparedHash) != 66 || !strings.HasPrefix(preparedHash, "0x") || (!strings.EqualFold(common.HexToHash(preparedHash).Hex(), preparedHash)) || tx.Hash == (common.Hash{}) || !strings.EqualFold(preparedHash, tx.Hash.Hex()) {
			return fmt.Errorf("%w: acknowledgement hash differs from prepared transaction", ErrUnresolvedSignedTransaction)
		}
	} else if !errors.Is(journalErr, sql.ErrNoRows) {
		return journalErr
	}

	// Iter1729: an acknowledgement is irreversible payout evidence. The
	// sending reservation must be as trustworthy as one being released or
	// failed; never turn malformed persisted evidence into a sent claim.
	if err := validateSendingEvidence1685(ctx, dbTx, claimID, time.Now().UTC()); err != nil {
		return err
	}
	result, err := dbTx.ExecContext(ctx, `
		UPDATE requests
		SET status = ?, updated_at = ?
		WHERE id = ? AND status = ?
	`, string(domain.ClaimStatusSent), now, claimID, string(domain.ClaimStatusSending))
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	ackWriteCheckpoint2304(ctx, "request")

	// Iter1731: validate the supplied chain evidence before persisting a sent
	// transaction. A negative amount cannot represent an EVM transfer, and
	// contradictory timestamps must not be written into the watcher journal.
	// Preserve legacy signed-attempt acknowledgements with omitted metadata.
	if tx.Hash != (common.Hash{}) {
		if tx.ValueWei != nil && tx.ValueWei.Sign() < 0 {
			return fmt.Errorf("ack transaction value must not be negative")
		}
		// Iter1734: Ethereum transfers encode amounts as uint256. A value
		// larger than 256 bits is not chain-representable, even if positive.
		// Keep nil and zero for historical signed-attempt acknowledgements.
		if tx.ValueWei != nil && tx.ValueWei.BitLen() > 256 {
			return fmt.Errorf("ack transaction value exceeds uint256")
		}
		// Token decimals are encoded as uint8 on ERC-20 contracts. Prevent
		// malformed metadata from entering the durable watcher journal.
		// Iter1747: SQLite INTEGER is signed int64 even though the domain
		// exposes unsigned EVM counters. Reject values that cannot survive
		// persistence without conversion, before changing the reservation.
		if tx.BlockNumber > math.MaxInt64 || tx.GasUsed > math.MaxInt64 {
			return fmt.Errorf("ack transaction block or gas counter exceeds SQLite int64")
		}
		if tx.TokenDecimals < 0 || tx.TokenDecimals > 255 {
			return fmt.Errorf("ack transaction token decimals outside uint8")
		}
		// Iter1735: the watcher only processes sent transactions. A failed or
		// confirmed transaction at initial acknowledgement is contradictory
		// evidence; the empty status remains supported for legacy replay.
		if tx.Status != "" && tx.Status != domain.ClaimStatusSent {
			return fmt.Errorf("ack transaction status must be sent")
		}
		// Iter2565: ACK records the submission boundary, not receipt finality.
		// Even a valid uint64 block/gas value cannot be trusted as mining
		// evidence at this boundary. Keep it for the receipt watcher instead.
		if tx.BlockNumber != 0 || tx.GasUsed != 0 {
			return fmt.Errorf("ack transaction must not contain mined block or gas evidence")
		}
		// Iter2566: a one-sided timestamp pair is ambiguous evidence from an
		// adapter. Both absent remains valid for historical hash-only senders.
		if tx.CreatedAt.IsZero() != tx.UpdatedAt.IsZero() {
			return fmt.Errorf("ack transaction timestamps must be both present or both absent")
		}
		if !tx.CreatedAt.IsZero() && !tx.UpdatedAt.IsZero() && tx.UpdatedAt.Before(tx.CreatedAt) {
			return fmt.Errorf("ack transaction updated_at precedes created_at")
		}
		// Iter2567: a direct Ack caller must not bypass the worker's
		// reservation-to-submission binding. Compare every populated field
		// against the original durable request in this write transaction.
		// Historical hash-only adapters omit these fields, so zero/empty
		// values remain unspecified rather than being treated as mismatches.
		var expectedTo, expectedToken, expectedAmount, expectedSymbol, expectedType, expectedTokenAddress string
		var expectedDecimals int
		if err := dbTx.QueryRowContext(ctx, `SELECT address,token_id,amount_wei,token_decimals,token_symbol,token_type,token_address FROM requests WHERE id=?`, claimID).
			Scan(&expectedTo, &expectedToken, &expectedAmount, &expectedDecimals, &expectedSymbol, &expectedType, &expectedTokenAddress); err != nil {
			return fmt.Errorf("inspect ack reservation binding: %w", err)
		}
		if tx.To != (common.Address{}) && !strings.EqualFold(tx.To.Hex(), expectedTo) {
			return fmt.Errorf("ack recipient contradicts reserved claim")
		}
		if tx.TokenID != "" && tx.TokenID != expectedToken {
			return fmt.Errorf("ack token contradicts reserved claim")
		}
		// Iter2568: a token identifier alone does not bind the asset being
		// transferred. Direct Ack callers must also respect the reserved asset
		// symbol, transfer mechanism and ERC20 contract when supplied. The
		// zero values remain unspecified for historical hash-only adapters.
		if tx.TokenSymbol != "" && tx.TokenSymbol != expectedSymbol {
			return fmt.Errorf("ack token symbol contradicts reserved claim")
		}
		if tx.TokenType != "" && string(tx.TokenType) != expectedType {
			return fmt.Errorf("ack token type contradicts reserved claim")
		}
		if tx.TokenAddress != (common.Address{}) && !strings.EqualFold(tx.TokenAddress.Hex(), expectedTokenAddress) {
			return fmt.Errorf("ack token address contradicts reserved claim")
		}
		if tx.ValueWei != nil && tx.ValueWei.String() != expectedAmount {
			return fmt.Errorf("ack amount contradicts reserved claim")
		}
		if tx.TokenDecimals != 0 && tx.TokenDecimals != expectedDecimals {
			return fmt.Errorf("ack decimals contradict reserved claim")
		}
		// Iter1732: reject future-dated chain evidence; a later watcher must
		// never inherit a timestamp that was impossible at acknowledgement.
		ackNow := time.Now().UTC()
		if (!tx.CreatedAt.IsZero() && tx.CreatedAt.After(ackNow)) ||
			(!tx.UpdatedAt.IsZero() && tx.UpdatedAt.After(ackNow)) {
			return fmt.Errorf("ack transaction timestamps must not be in the future")
		}
	}

	// Iter2157: the receipt-bound terminal fence prevents cross-claim hash
	// reuse, but Ack is the earlier irreversible sending -> sent boundary.
	// SQLite's ordinary UNIQUE(tx_hash) is case-sensitive; a legacy/corrupt
	// sibling can hold the same EVM hash with different hex letter casing.
	// Reject before recording the acknowledgement, in the same write tx,
	// across every sibling status. Never let the watcher inherit ambiguous
	// payout ownership or require an RPC to discover the collision.
	if tx.Hash != (common.Hash{}) {
		var otherOwners int
		if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions
			WHERE lower(tx_hash)=lower(?) AND request_id<>?`, tx.Hash.Hex(), claimID).Scan(&otherOwners); err != nil {
			return fmt.Errorf("check ack cross-claim transaction ownership: %w", err)
		}
		if otherOwners != 0 {
			return fmt.Errorf("ack transaction hash already belongs to another claim")
		}
		// Iter2158: a signed journal owns its hash BEFORE the transaction row
		// exists. A legacy unsigned Ack could otherwise claim that hash while
		// another reservation is prepared, even if the signed journal is
		// resolved. Check the durable journal in this same SQLite write
		// transaction, not only the transactions table checked in iter2157.
		// CAST prevents SQLite's permissive BLOB-to-string coercion from
		// hiding a conflicting historical hash spelling.
		var signedOwners int
		if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
			WHERE lower(CAST(tx_hash AS TEXT))=lower(?) AND claim_id<>?`, tx.Hash.Hex(), claimID).Scan(&signedOwners); err != nil {
			return fmt.Errorf("check ack cross-claim signed ownership: %w", err)
		}
		if signedOwners != 0 {
			return fmt.Errorf("ack transaction hash already belongs to another signed claim")
		}
	}
	// Only record a transaction row when a real hash is present (skip dry-run).
	if tx.Hash != (common.Hash{}) {
		valueWei := "0"
		if tx.ValueWei != nil {
			valueWei = tx.ValueWei.String()
		}
		insertResult, err := dbTx.ExecContext(ctx, `
			INSERT INTO transactions
				(request_id, tx_hash, from_address, to_address, token_id, token_symbol, token_type,
				 token_address, token_decimals, value_wei, status, block_number, gas_used, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, claimID, tx.Hash.Hex(), tx.From.Hex(), tx.To.Hex(), tx.TokenID, tx.TokenSymbol,
			string(tx.TokenType), tokenAddressHex(tx.TokenAddress), tx.TokenDecimals, valueWei,
			string(tx.Status), tx.BlockNumber, tx.GasUsed,
			formatTime(tx.CreatedAt), formatTime(tx.UpdatedAt),
		)
		if err != nil {
			return fmt.Errorf("insert transaction record: %w", err)
		}
		// Iter2200: SQLite BEFORE INSERT RAISE(IGNORE) can silently skip the
		// durable transaction row without returning an error. Never commit
		// a sent claim (or resolve its signed journal) in that state.
		insertedRows, err := insertResult.RowsAffected()
		if err != nil {
			return fmt.Errorf("count inserted transaction rows: %w", err)
		}
		if insertedRows != 1 {
			return fmt.Errorf("ack transaction insert did not persist exactly one row")
		}
		ackWriteCheckpoint2304(ctx, "transaction")
	}

	// Only a successful claim acknowledgement resolves a prepared attempt.
	// A missing journal row is allowed for dry-run and legacy senders.
	// Iter2199: SQLite can report nil error for a statement suppressed by a
	// BEFORE UPDATE trigger using RAISE(IGNORE). A signed payout must never
	// commit its sent status and transaction while leaving the signed journal
	// unresolved. The earlier journal lookup establishes whether exactly one
	// durable resolution is required; check the affected-row count before commit.
	resolvedResult, err := dbTx.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at = ? WHERE claim_id = ? AND resolved_at IS NULL`, now, claimID)
	if err != nil {
		return fmt.Errorf("resolve signed attempt: %w", err)
	}
	resolvedRows, err := resolvedResult.RowsAffected()
	if err != nil {
		return fmt.Errorf("count signed attempt resolutions: %w", err)
	}
	if journalErr == nil && resolvedRows != 1 {
		return fmt.Errorf("%w: signed journal resolution was not persisted", ErrUnresolvedSignedTransaction)
	}
	if errors.Is(journalErr, sql.ErrNoRows) && resolvedRows != 0 {
		return fmt.Errorf("%w: unexpected signed journal resolution", ErrUnresolvedSignedTransaction)
	}
	ackWriteCheckpoint2304(ctx, "journal")
	// Iter2201-2202: RowsAffected reports statements executed, not the
	// durable postcondition. An AFTER trigger can delete the inserted payment
	// row or restore resolved_at after a successful UPDATE. Verify both
	// witnesses in this write transaction before making Ack irreversible.
	if tx.Hash != (common.Hash{}) {
		// Iter2275: a case-insensitive count is not an exact durable witness.
		// AFTER INSERT triggers may change the hash spelling or its SQLite
		// physical type while lower(tx_hash) still matches. Require the exact
		// canonical bytes and TEXT storage before committing the payout.
		var persisted int
		if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=? AND tx_hash=? AND typeof(tx_hash)='text'`, claimID, tx.Hash.Hex()).Scan(&persisted); err != nil {
			return fmt.Errorf("verify exact ack transaction persistence: %w", err)
		}
		if persisted != 1 {
			return fmt.Errorf("ack transaction postcondition not persisted exactly for claim %q", claimID)
		}
		// Iter2277: the hash witness alone is insufficient: an AFTER INSERT
		// trigger may rewrite the destination while preserving that hash.
		// Compare canonical recipient bytes and physical storage in the same
		// transaction before committing sent status and journal resolution.
		var recipient, recipientType string
		if err := dbTx.QueryRowContext(ctx, `SELECT to_address,typeof(to_address) FROM transactions WHERE request_id=?`, claimID).Scan(&recipient, &recipientType); err != nil {
			return fmt.Errorf("verify ack transaction recipient: %w", err)
		}
		if recipientType != "text" || recipient != tx.To.Hex() {
			return fmt.Errorf("ack transaction recipient changed during persistence for claim %q", claimID)
		}
	}
	// Iter2278: hash and recipient are not the complete durable transaction.
	// An AFTER INSERT trigger can alter sender, token, amount, status, chain
	// counters or timestamps without changing either earlier witness. Compare
	// all persisted fields against the exact INSERT arguments and SQLite types
	// inside this same write transaction. hex(CAST(... AS BLOB)) preserves
	// embedded NUL bytes that SQLite quote() would silently truncate.
	if tx.Hash != (common.Hash{}) {
		valueWei := "0"
		if tx.ValueWei != nil {
			valueWei = tx.ValueWei.String()
		}
		var exactRows int
		err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?
			AND typeof(request_id)='text' AND tx_hash=? AND typeof(tx_hash)='text'
			AND typeof(from_address)='text' AND from_address=?
			AND typeof(to_address)='text' AND to_address=?
			AND typeof(token_id)='text' AND hex(CAST(token_id AS BLOB))=hex(CAST(? AS BLOB))
			AND typeof(token_symbol)='text' AND hex(CAST(token_symbol AS BLOB))=hex(CAST(? AS BLOB))
			AND typeof(token_type)='text' AND token_type=?
			AND typeof(token_address)='text' AND token_address=?
			AND typeof(token_decimals)='integer' AND token_decimals=?
			AND typeof(value_wei)='text' AND value_wei=?
			AND typeof(status)='text' AND status=?
			AND typeof(block_number)='integer' AND block_number=?
			AND typeof(gas_used)='integer' AND gas_used=?
			AND typeof(created_at)='text' AND created_at=?
			AND typeof(updated_at)='text' AND updated_at=?`,
			claimID, tx.Hash.Hex(), tx.From.Hex(), tx.To.Hex(), tx.TokenID,
			tx.TokenSymbol, string(tx.TokenType), tokenAddressHex(tx.TokenAddress),
			tx.TokenDecimals, valueWei, string(tx.Status), tx.BlockNumber,
			tx.GasUsed, formatTime(tx.CreatedAt), formatTime(tx.UpdatedAt)).Scan(&exactRows)
		if err != nil {
			return fmt.Errorf("verify complete ack transaction witness: %w", err)
		}
		if exactRows != 1 {
			return fmt.Errorf("ack transaction witness changed during persistence for claim %q", claimID)
		}
	}
	// Iter2203: a trigger can also revert the request status after the
	// UPDATE reports one affected row. Never resolve a signed payment while
	// its claim remains sending or changes to an unrelated status.
	var finalStatus, finalStatusType string
	if err := dbTx.QueryRowContext(ctx, `SELECT status,typeof(status) FROM requests WHERE id=?`, claimID).Scan(&finalStatus, &finalStatusType); err != nil {
		return fmt.Errorf("verify ack request status: %w", err)
	}
	// Iter2276: database/sql may coerce a BLOB status into Go string.
	// Its bytes alone cannot authorize a committed payout transition.
	if finalStatusType != "text" || finalStatus != string(domain.ClaimStatusSent) {
		return fmt.Errorf("ack request status postcondition not persisted exactly for claim %q", claimID)
	}
	if journalErr == nil {
		// Iter2272: a non-NULL resolved_at is not sufficient proof that the
		// acknowledgement's exact UTC instant survived an AFTER UPDATE trigger.
		// Compare both persisted bytes and SQLite physical storage type before
		// committing the irreversible sending -> sent transition.
		var durableResolution, durableResolutionType string
		if err := dbTx.QueryRowContext(ctx, `SELECT resolved_at, typeof(resolved_at) FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&durableResolution, &durableResolutionType); err != nil {
			return fmt.Errorf("verify exact ack journal resolution: %w", err)
		}
		if durableResolutionType != "text" || durableResolution != now {
			return fmt.Errorf("%w: signed journal resolution changed during ack", ErrUnresolvedSignedTransaction)
		}
		var pending int
		if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claimID).Scan(&pending); err != nil {
			return fmt.Errorf("verify ack journal resolution: %w", err)
		}
		if pending != 0 {
			return fmt.Errorf("%w: signed journal remains unresolved after ack", ErrUnresolvedSignedTransaction)
		}
	}
	// Iter2281: only the current claim's resolution timestamp may change.
	// Compare all other typed journal fields and all sibling rows exactly.
	journalSnapshotAfter2281, err := snapshotObservationJournal2255(ctx, dbTx)
	if err != nil {
		return fmt.Errorf("snapshot signed journal after ack: %w", err)
	}
	if journalErr == nil {
		key := fmt.Sprintf("%X:text", []byte(claimID))
		before, ok := journalSnapshotBefore2281[key]
		if !ok {
			return fmt.Errorf("ack signed journal identity missing before update")
		}
		before[7] = fmt.Sprintf("%X:text", []byte(now))
		journalSnapshotBefore2281[key] = before
	}
	if !equalObservationJournal2255(journalSnapshotBefore2281, journalSnapshotAfter2281) {
		return fmt.Errorf("%w: unrelated signed journal evidence changed during ack", ErrUnresolvedSignedTransaction)
	}
	// Iter2284: existing transaction evidence must survive Ack byte-for-byte.
	// Only the new row for the current request may appear in this transaction.
	transactionsAfter2284, err := snapshotAckTransactions2284(ctx, dbTx)
	if err != nil {
		return fmt.Errorf("snapshot transactions after ack: %w", err)
	}
	if tx.Hash != (common.Hash{}) {
		newID2284 := ""
		for id, row := range transactionsAfter2284 {
			if _, existed := transactionsBefore2284[id]; !existed {
				if newID2284 != "" || row[1] != fmt.Sprintf("%X:text", []byte(claimID)) {
					return fmt.Errorf("ack inserted unexpected transaction evidence")
				}
				newID2284 = id
			}
		}
		if newID2284 == "" {
			return fmt.Errorf("ack new transaction evidence missing")
		}
		delete(transactionsAfter2284, newID2284)
	}
	if !equalAckTransactions2284(transactionsBefore2284, transactionsAfter2284) {
		return fmt.Errorf("ack altered historical transaction evidence")
	}
	claimsAfter2283, err := snapshotAllObservationClaims2256(ctx, dbTx)
	if err != nil {
		return fmt.Errorf("snapshot requests after ack: %w", err)
	}
	claimKey2283 := fmt.Sprintf("%X:text", []byte(claimID))
	currentBefore2283, ok := claimsBefore2283[claimKey2283]
	if !ok {
		return fmt.Errorf("ack request identity missing before update")
	}
	currentBefore2283[3] = fmt.Sprintf("%X:text", []byte(string(domain.ClaimStatusSent)))
	currentBefore2283[7] = fmt.Sprintf("%X:text", []byte(now))
	claimsBefore2283[claimKey2283] = currentBefore2283
	if !equalObservationClaims2256(claimsBefore2283, claimsAfter2283) {
		return fmt.Errorf("ack changed unrelated request evidence")
	}
	fenceAfter2286, err := snapshotObservationFence2264(ctx, dbTx)
	if err != nil {
		return fmt.Errorf("snapshot reconciliation fence after ack: %w", err)
	}
	if fenceBefore2286 != fenceAfter2286 {
		return fmt.Errorf("ack altered reconciliation lease authority")
	}
	observationsAfter2285, err := snapshotObservationHistory2252(ctx, dbTx, int64(^uint64(0)>>1))
	if err != nil {
		return fmt.Errorf("snapshot observations after ack: %w", err)
	}
	if !equalObservationHistory2252(observationsBefore2285, observationsAfter2285) {
		return fmt.Errorf("ack altered reconciliation observation evidence")
	}
	// Iter2744: the initial RPC-window check is not sufficient when an
	// AFTER UPDATE/INSERT trigger creates a broadcast_inflight marker during
	// Ack.  Such a marker could otherwise coexist with a committed sent
	// request and a resolved signed journal. Recheck within this same write
	// transaction, after all ACK writes and their triggers, before commit.
	// A rollback also undoes any trigger-inserted marker.
	var rpcWindowsAfter2744 int
	if err := dbTx.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&rpcWindowsAfter2744); err != nil {
		return fmt.Errorf("inspect RPC window after ack writes: %w", err)
	}
	if rpcWindowsAfter2744 != 0 {
		return errors.New("ack blocked by durable RPC broadcast window created during acknowledgement")
	}
	// Iter2307: test-only checkpoint after all postconditions but before commit.
	// A SIGKILL here must roll back the entire Ack transaction.
	ackWriteCheckpoint2304(ctx, "precommit")
	// Iter2437: the caller may lose authority while a precommit checkpoint or
	// a blocking operation completes. Do not attempt to commit after an
	// observable cancellation; the deferred rollback preserves the signed
	// journal and sending reservation for a fenced successor.
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := dbTx.Commit(); err != nil {
		return err
	}
	// Iter2434: test-only checkpoint after the durable commit, before the
	// caller receives success. A killed process at this boundary must not
	// permit a second ACK or duplicate the already committed payout.
	ackWriteCheckpoint2304(ctx, "postcommit")
	return nil
}

// Fail increments retry_count.  When retry_count reaches maxRetries the claim is
// dead-lettered (status = 'failed').  Otherwise it is re-queued with a linear
// backoff: next_attempt_at = now + retry_count*30s.
func (s *Store) Fail(ctx context.Context, claimID string, reason string, maxRetries int) error {
	// Iter468: failed-send cleanup is safety critical. Invalid callers
	// must not panic or mutate an uncertain reservation.
	if s == nil || s.db == nil {
		return errors.New("fail claim requires sqlite store")
	}
	if ctx == nil {
		return errors.New("fail claim requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if claimID == "" || claimID != strings.TrimSpace(claimID) {
		return errors.New("payout claim id must be canonical")
	}
	if maxRetries <= 0 {
		return fmt.Errorf("max retries must be positive")
	}
	// Iter2871: Fail persists reason as queue metadata. Invalid UTF-8 would
	// make a successful retry impossible under the strict dequeue preflight.
	// Reject it before any retry counter, status or deadline mutation.
	if !utf8.ValidString(reason) || strings.IndexFunc(reason, func(r rune) bool {
		return r < 0x20 || r == 0x7f
	}) >= 0 {
		// Iter2873: reject embedded control characters as well as NUL. They
		// can forge multiline operational logs or create non-canonical queue
		// metadata that a subsequent inventory preflight cannot trust.
		return fmt.Errorf("fail reason must be valid UTF-8 without control characters")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return err
	}
	now := time.Now().UTC()
	// Iter1775: even without a signed-attempt journal, an existing transaction
	// is durable payout evidence and forbids an unsigned release or retry.
	// The conditional UPDATE checks this inside the same SQLite transaction.
	// Iter1687: failed-send cleanup must enforce the same durable evidence
	// gate as unsigned release before retry/dead-letter transitions.
	if err := validateSendingEvidence1685(ctx, tx, claimID, now); err != nil {
		return err
	}
	// Iter1991: SQLite strftime('%f') stores millisecond precision even when
	// formatTime uses canonical RFC3339Nano. That made a legitimate Fail retry
	// fail the strict recovery inventory on its next pass. Compute the retry
	// deadline in Go and store its canonical representation instead.
	// Read and update within one transaction, and fence the observed retry
	// count in the UPDATE. A competing writer must fail, never overwrite.
	var observedRetries int64
	if err := tx.QueryRowContext(ctx, `SELECT retry_count FROM requests WHERE id = ? AND status = ?`, claimID, string(domain.ClaimStatusSending)).Scan(&observedRetries); err != nil {
		// Iter1996: preserve the historical missing-claim ErrNotFound
		// contract after the canonical retry-deadline change in 1991.
		// Existing but non-sending claims remain guarded by the normal
		// status precondition; never manufacture a retry on either case.
		if errors.Is(err, sql.ErrNoRows) {
			var exists int
			if checkErr := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id = ?`, claimID).Scan(&exists); checkErr != nil {
				return checkErr
			}
			if exists == 0 {
				return ErrNotFound
			}
		}
		return fmt.Errorf("read sending retry count for %q: %w", claimID, err)
	}
	if observedRetries < 0 || observedRetries >= int64(^uint64(0)>>1)/int64(30*time.Second) {
		return fmt.Errorf("invalid sending retry count for %q", claimID)
	}
	nextRetries := observedRetries + 1
	var deadline any
	if nextRetries < int64(maxRetries) {
		deadline = formatTime(now.Add(time.Duration(nextRetries) * 30 * time.Second))
	}
	// Iter2882: retry/dead-letter updates may change only retry metadata.
	// Verify immutable payout identity even if an AFTER trigger fires.
	identityBefore, err := unsignedReleaseIdentity2880(ctx, tx, claimID)
	if err != nil {
		return fmt.Errorf("snapshot failed-send identity %q: %w", claimID, err)
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE requests SET
			status = CASE WHEN retry_count + 1 >= ? THEN ? ELSE ? END,
			reason = ?, retry_count = retry_count + 1,
			next_attempt_at = ?, updated_at = ?
		WHERE id = ? AND status = ? AND retry_count = ?
          AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id = ?)
          AND NOT EXISTS (SELECT 1 FROM transactions WHERE request_id = ?)
	`, maxRetries, string(domain.ClaimStatusFailed), string(domain.ClaimStatusQueued),
		reason, deadline, formatTime(now), claimID, string(domain.ClaimStatusSending), observedRetries, claimID, claimID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 1 {
		// Iter2208: an AFTER trigger can silently undo the retry transition
		// while SQLite still reports one affected row. Fail is a safety-critical
		// release of a sending reservation; verify the entire durable outcome
		// before commit, not merely RowsAffected. This check also prevents a
		// trigger from fabricating a retry deadline or leaving payout evidence.
		var persistedStatus, persistedReason, persistedUpdated string
		var persistedRetries int64
		var persistedDeadline sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT status, reason, retry_count, next_attempt_at, updated_at FROM requests WHERE id = ?`, claimID).
			Scan(&persistedStatus, &persistedReason, &persistedRetries, &persistedDeadline, &persistedUpdated); err != nil {
			return fmt.Errorf("verify failed-send transition %q: %w", claimID, err)
		}
		expectedStatus := string(domain.ClaimStatusQueued)
		if nextRetries >= int64(maxRetries) {
			expectedStatus = string(domain.ClaimStatusFailed)
		}
		deadlineMatches := !persistedDeadline.Valid
		if expectedStatus == string(domain.ClaimStatusQueued) {
			deadlineMatches = persistedDeadline.Valid && persistedDeadline.String == deadline
		}
		if persistedStatus != expectedStatus || persistedReason != reason || persistedRetries != nextRetries ||
			persistedUpdated != formatTime(now) || !deadlineMatches {
			return fmt.Errorf("failed-send transition %q did not persist atomically", claimID)
		}
		identityAfter, err := unsignedReleaseIdentity2880(ctx, tx, claimID)
		if err != nil {
			return fmt.Errorf("verify failed-send identity %q: %w", claimID, err)
		}
		if identityAfter != identityBefore {
			return fmt.Errorf("failed-send %q mutated payout identity", claimID)
		}
		var payoutEvidence int
		if err := tx.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?) + (SELECT COUNT(*) FROM transactions WHERE request_id=?)`, claimID, claimID).Scan(&payoutEvidence); err != nil {
			return err
		}
		if payoutEvidence != 0 {
			return fmt.Errorf("failed-send transition %q introduced payout evidence", claimID)
		}
		// Iter2442: a failed-send release must not commit after its caller
		// loses authority during the postcondition reads. This mirrors the
		// ACK precommit cancellation fence without authorizing any retry.
		failPrecommitCheckpoint2443(ctx)
		if err := ctx.Err(); err != nil {
			return err
		}
		return tx.Commit()
	}
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM requests WHERE id = ?`, claimID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	return fmt.Errorf("claim %s cannot fail from status %s", claimID, status)
}

// ── RateLimiter ──────────────────────────────────────────────────────────────

// Allow implements domain.RateLimiter using the rate_limits table.
// It counts requests for a given key within a fixed time window.
// Window boundaries are aligned to the epoch (e.g. for 1h windows: 00:00, 01:00, ...).
func (s *Store) Allow(ctx context.Context, key string, limit int, window time.Duration) (domain.RateLimitDecision, error) {
	// Iter1778: invalid caller input must never panic or create an unbounded
	// counter bucket. Truncating subsecond windows to zero previously caused
	// division by zero, while nonintegral windows silently changed semantics.
	if s == nil || s.db == nil || ctx == nil {
		return domain.RateLimitDecision{}, errors.New("rate limiter requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.RateLimitDecision{}, err
	}
	if strings.TrimSpace(key) == "" || key != strings.TrimSpace(key) || limit <= 0 || window < time.Second || window%time.Second != 0 {
		return domain.RateLimitDecision{}, errors.New("invalid rate limit key, limit or window")
	}
	// Sample the writer clock only after owning SQLite's write reservation.
	// An earlier request can wait behind a later request; sampling before the
	// lock would falsely classify that later committed timestamp as future.
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return domain.RateLimitDecision{}, err
	}
	defer conn.Close() //nolint:errcheck
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return domain.RateLimitDecision{}, fmt.Errorf("begin rate limit tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			rollbackImmediateConnection4951(conn)
		}
	}()
	now := time.Now().UTC()
	// Iter1782: integer duration arithmetic preserves exact epoch bucket sizes.
	windowSecs := int64(window / time.Second)

	// Align window start to epoch boundary.
	windowStartUnix := (now.Unix() / windowSecs) * windowSecs
	windowStart := time.Unix(windowStartUnix, 0).UTC()
	windowStartStr := formatTime(windowStart)
	nowStr := formatTime(now)

	// Ensure the row exists with count=0.
	_, err = conn.ExecContext(ctx, `
		INSERT OR IGNORE INTO rate_limits
			(limit_key, window_start, window_seconds, count, created_at, updated_at)
		VALUES (?, ?, ?, 0, ?, ?)
	`, key, windowStartStr, windowSecs, nowStr, nowStr)
	if err != nil {
		return domain.RateLimitDecision{}, fmt.Errorf("insert rate limit row: %w", err)
	}

	// Iter1783: an externally corrupted bucket timestamp must not be
	// accepted merely because the counter is numeric. Validate the bucket
	// identity and chronology before committing the increment.
	var persistedStart, createdRaw, updatedRaw string
	if err := conn.QueryRowContext(ctx, `SELECT window_start, created_at, updated_at
		FROM rate_limits WHERE limit_key=? AND window_start=? AND window_seconds=?`,
		key, windowStartStr, windowSecs).Scan(&persistedStart, &createdRaw, &updatedRaw); err != nil {
		return domain.RateLimitDecision{}, fmt.Errorf("read rate limit chronology: %w", err)
	}
	created, createdErr := parseTime(createdRaw)
	updated, updatedErr := parseTime(updatedRaw)
	if createdErr != nil || updatedErr != nil || persistedStart != windowStartStr ||
		created.Before(windowStart) || !created.Before(windowStart.Add(window)) ||
		updated.Before(windowStart) || !updated.Before(windowStart.Add(window)) ||
		created.After(now) || updated.Before(created) || updated.After(now) {
		return domain.RateLimitDecision{}, errors.New("invalid rate limit bucket chronology")
	}
	// Iter1779: do not increment malformed SQLite counters. SQLite can
	// coerce a BLOB/REAL/TEXT value during arithmetic, and an int64 at its
	// maximum would overflow into a REAL, allowing an unsafe decision.
	result, err := conn.ExecContext(ctx, `
		UPDATE rate_limits
		SET count = count + 1, updated_at = ?
		WHERE limit_key = ? AND window_start = ? AND window_seconds = ?
		  AND typeof(count) = 'integer' AND count >= 0 AND count < ?
		  AND typeof(limit_key) = 'text' AND typeof(window_start) = 'text'
		  AND typeof(window_seconds) = 'integer'
		  AND typeof(created_at) = 'text' AND typeof(updated_at) = 'text'
	`, nowStr, key, windowStartStr, windowSecs, int64(math.MaxInt64))
	if err != nil {
		return domain.RateLimitDecision{}, fmt.Errorf("increment rate limit: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return domain.RateLimitDecision{}, err
	}
	if rows != 1 {
		return domain.RateLimitDecision{}, errors.New("invalid rate limit counter evidence")
	}

	// Read current count.
	var count int
	err = conn.QueryRowContext(ctx, `
		SELECT count FROM rate_limits
		WHERE limit_key = ? AND window_start = ? AND window_seconds = ?
	`, key, windowStartStr, windowSecs).Scan(&count)
	if err != nil {
		return domain.RateLimitDecision{}, fmt.Errorf("read rate limit count: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return domain.RateLimitDecision{}, err
	}
	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return domain.RateLimitDecision{}, fmt.Errorf("commit rate limit tx: %w", err)
	}

	committed = true

	remaining := limit - count
	if remaining < 0 {
		remaining = 0
	}

	windowEnd := windowStart.Add(window)
	retryAfter := windowEnd.Sub(now)
	if retryAfter < 0 {
		retryAfter = 0
	}

	allowed := count <= limit
	decision := domain.RateLimitDecision{
		Allowed:   allowed,
		Remaining: remaining,
	}
	if !allowed {
		decision.RetryAfter = retryAfter
		decision.Reason = fmt.Sprintf("rate limit exceeded for key %q: %d/%d in window", key, count, limit)
	}
	return decision, nil
}

// ── WatcherStore ─────────────────────────────────────────────────────────────

var _ domain.WatcherStore = (*Store)(nil)

// ListPendingTransactions returns up to limit claims in 'sent' state that have
// an associated transaction row.
func (s *Store) ListPendingTransactions(ctx context.Context, limit int) ([]domain.PendingTx, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("pending inventory requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("pending inventory requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if limit <= 0 {
		return nil, nil
	}
	// Iteration 631: all inventory validations and the selected page share
	// one SQLite read snapshot, so concurrent writers cannot change evidence
	// between checks and the result returned to the watcher.
	readTx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("begin pending inventory snapshot: %w", err)
	}
	defer readTx.Rollback() //nolint:errcheck
	// Iteration 625: a LIMIT query can otherwise silently hide a sent claim
	// with no transaction, or a second transaction for the same claim.
	// Such an inconsistent inventory must stop receipt reconciliation rather
	// than leave an ambiguous payout behind the selected page.
	var inconsistentID string
	inventoryErr := readTx.QueryRowContext(ctx, `
		SELECT r.id FROM requests r
		LEFT JOIN transactions t ON t.request_id = r.id
		WHERE r.status = ?
		GROUP BY r.id
		HAVING COUNT(t.id) <> 1 OR SUM(CASE WHEN t.status = ? THEN 1 ELSE 0 END) <> 1
		LIMIT 1
	`, string(domain.ClaimStatusSent), string(domain.ClaimStatusSent)).Scan(&inconsistentID)
	if inventoryErr == nil {
		return nil, fmt.Errorf("sent claim %q has missing, duplicated, or non-sent transaction evidence", inconsistentID)
	}
	if !errors.Is(inventoryErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate sent transaction inventory: %w", inventoryErr)
	}
	// Iteration 634: a sent transaction attached to a request that is not
	// sent is orphaned payout evidence. The request-side inventory check
	// cannot see it, and pagination would silently ignore it. Fail closed.
	var orphanedClaim string
	orphanErr := readTx.QueryRowContext(ctx, `
		SELECT t.request_id FROM transactions t
		LEFT JOIN requests r ON r.id = t.request_id
		WHERE t.status = ? AND (r.id IS NULL OR r.status IS NULL OR r.status <> ?)
		LIMIT 1
	`, string(domain.ClaimStatusSent), string(domain.ClaimStatusSent)).Scan(&orphanedClaim)
	if orphanErr == nil {
		return nil, fmt.Errorf("sent transaction for claim %q has no matching sent request", orphanedClaim)
	}
	if !errors.Is(orphanErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate orphaned sent transactions: %w", orphanErr)
	}

	// Iter1717: the watcher must validate immutable payout amounts across the
	// entire sent inventory, including rows hidden by LIMIT. Terminal checks
	// cannot protect an RPC query that happens before the terminal transition.
	amountRows1717, err := readTx.QueryContext(ctx, `SELECT id, amount_wei, retry_count FROM requests WHERE status='sent'`)
	if err != nil {
		return nil, fmt.Errorf("inspect global sent amounts: %w", err)
	}
	for amountRows1717.Next() {
		var id, rawAmount string
		var retries int
		if err := amountRows1717.Scan(&id, &rawAmount, &retries); err != nil {
			amountRows1717.Close()
			return nil, fmt.Errorf("scan global sent amount: %w", err)
		}
		amount, ok := new(big.Int).SetString(rawAmount, 10)
		if id == "" || id != strings.TrimSpace(id) || retries < 0 || !ok || amount.Sign() <= 0 || amount.BitLen() > 256 || rawAmount != amount.String() {
			amountRows1717.Close()
			return nil, fmt.Errorf("sent claim %q has invalid persisted identity, retries, or amount", id)
		}
	}
	if err := amountRows1717.Err(); err != nil {
		amountRows1717.Close()
		return nil, fmt.Errorf("iterate global sent amounts: %w", err)
	}
	if err := amountRows1717.Close(); err != nil {
		return nil, fmt.Errorf("close global sent amounts: %w", err)
	}

	// Iter1739: SQLite can coerce a BLOB/INTEGER value into a Go string
	// during Scan, concealing a corrupted storage class. A signed payout
	// watcher must inspect the original SQLite types across *all* sent rows,
	// not only the page about to be returned. Reject before any RPC.
	var malformedTypeClaim string
	typeErr := readTx.QueryRowContext(ctx, `
		SELECT r.id FROM requests r
		JOIN transactions t ON t.request_id = r.id
		WHERE r.status='sent' AND t.status='sent' AND (
			typeof(r.amount_wei) <> 'text' OR
			typeof(r.retry_count) <> 'integer' OR
            typeof(r.token_decimals) <> 'integer' OR
            r.token_decimals < 0 OR r.token_decimals > 255 OR
			typeof(t.value_wei) <> 'text' OR
			typeof(t.token_decimals) <> 'integer'
		) LIMIT 1
	`).Scan(&malformedTypeClaim)
	if typeErr == nil {
		return nil, fmt.Errorf("sent claim %q has invalid SQLite payout storage types", malformedTypeClaim)
	}
	if !errors.Is(typeErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate global sent payout storage types: %w", typeErr)
	}

	// Iter1737: Ack validates transaction metadata at insertion, but an older
	// database or external writer can corrupt a sent row afterwards. The
	// watcher must reject such evidence globally, before issuing any RPC,
	// including transactions beyond the requested LIMIT page.
	metadataRows1737, err := readTx.QueryContext(ctx, `SELECT t.request_id, t.value_wei, t.token_decimals
		FROM transactions t JOIN requests r ON r.id=t.request_id
		WHERE r.status='sent' AND t.status='sent'`)
	if err != nil {
		return nil, fmt.Errorf("inspect global sent transaction metadata: %w", err)
	}
	for metadataRows1737.Next() {
		var id, rawValue string
		var decimals int
		if err := metadataRows1737.Scan(&id, &rawValue, &decimals); err != nil {
			metadataRows1737.Close()
			return nil, fmt.Errorf("scan global sent transaction metadata: %w", err)
		}
		value, ok := new(big.Int).SetString(rawValue, 10)
		if !ok || value.Sign() < 0 || value.BitLen() > 256 || rawValue != value.String() || decimals < 0 || decimals > 255 {
			metadataRows1737.Close()
			return nil, fmt.Errorf("sent claim %q has invalid transaction amount or decimals", id)
		}
	}
	if err := metadataRows1737.Err(); err != nil {
		metadataRows1737.Close()
		return nil, fmt.Errorf("iterate global sent transaction metadata: %w", err)
	}
	if err := metadataRows1737.Close(); err != nil {
		return nil, fmt.Errorf("close global sent transaction metadata: %w", err)
	}

	// Iter1740: block and gas counters are unsigned chain observations.
	// Corrupt values outside the selected page must not reach RPC or be
	// silently normalized by scanning into Go integer fields.
	var invalidChainCountersClaim string
	counterErr := readTx.QueryRowContext(ctx, `
		SELECT r.id FROM requests r JOIN transactions t ON t.request_id=r.id
		WHERE r.status='sent' AND t.status='sent' AND (
			typeof(t.block_number) <> 'integer' OR t.block_number < 0 OR
			typeof(t.gas_used) <> 'integer' OR t.gas_used < 0
		) LIMIT 1
	`).Scan(&invalidChainCountersClaim)
	if counterErr == nil {
		return nil, fmt.Errorf("sent claim %q has invalid persisted block or gas counters", invalidChainCountersClaim)
	}
	if !errors.Is(counterErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate global sent chain counters: %w", counterErr)
	}

	// Iter1798: chronology parsing through database/sql can coerce SQLite BLOB
	// values into Go strings. Inspect the original storage classes for every
	// sent pair, including rows beyond LIMIT, before any receipt RPC.
	var malformedChronologyClaim1798 string
	chronologyTypeErr1798 := readTx.QueryRowContext(ctx, `
        SELECT r.id FROM requests r JOIN transactions t ON t.request_id=r.id
        WHERE r.status='sent' AND t.status='sent' AND (
            typeof(r.created_at) <> 'text' OR typeof(r.updated_at) <> 'text' OR
            typeof(t.created_at) <> 'text' OR typeof(t.updated_at) <> 'text'
        ) LIMIT 1
    `).Scan(&malformedChronologyClaim1798)
	if chronologyTypeErr1798 == nil {
		return nil, fmt.Errorf("sent claim %q has invalid SQLite chronology storage types", malformedChronologyClaim1798)
	}
	if !errors.Is(chronologyTypeErr1798, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate global sent chronology storage types: %w", chronologyTypeErr1798)
	}

	// Iter1705: inspect every sent pair inside the same read snapshot, not
	// only the LIMIT page. Terminal writes already enforce these chronology
	// invariants; the watcher must not hand corrupt evidence to RPC first.
	chronologyRows, chronologyErr := readTx.QueryContext(ctx, `
		SELECT r.id, r.created_at, r.updated_at, t.created_at, t.updated_at
		FROM requests r JOIN transactions t ON t.request_id=r.id
		WHERE r.status='sent' AND t.status='sent'`)
	if chronologyErr != nil {
		return nil, fmt.Errorf("inspect global sent chronology: %w", chronologyErr)
	}
	inventoryNow := time.Now().UTC()
	for chronologyRows.Next() {
		var id, rc, ru, tc, tu string
		if err := chronologyRows.Scan(&id, &rc, &ru, &tc, &tu); err != nil {
			chronologyRows.Close()
			return nil, fmt.Errorf("scan sent chronology: %w", err)
		}
		requestCreated, e1 := parseTime(rc)
		requestUpdated, e2 := parseTime(ru)
		txCreated, e3 := parseTime(tc)
		txUpdated, e4 := parseTime(tu)
		// Iter2151: parseTime accepts offset-bearing and otherwise noncanonical
		// representations. Terminal persistence rejects those exact bytes;
		// pending inventory must enforce the same rule *before* querying RPC,
		// including sent claims outside the selected LIMIT page. Only compare
		// canonical formatting after all four parses have succeeded.
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
			chronologyRows.Close()
			return nil, fmt.Errorf("sent claim %q has unparseable persisted chronology", id)
		}
		if rc != formatTime(requestCreated) || ru != formatTime(requestUpdated) ||
			tc != formatTime(txCreated) || tu != formatTime(txUpdated) ||
			requestCreated.After(inventoryNow) || requestUpdated.After(inventoryNow) ||
			txCreated.After(inventoryNow) || txUpdated.After(inventoryNow) ||
			requestUpdated.Before(requestCreated) || txUpdated.Before(txCreated) ||
			txCreated.Before(requestCreated) {
			chronologyRows.Close()
			return nil, fmt.Errorf("sent claim %q has invalid persisted chronology", id)
		}
	}
	if err := chronologyRows.Err(); err != nil {
		chronologyRows.Close()
		return nil, fmt.Errorf("iterate sent chronology: %w", err)
	}
	if err := chronologyRows.Close(); err != nil {
		return nil, fmt.Errorf("close sent chronology rows: %w", err)
	}

	// Iteration 632: reject malformed hashes anywhere in the sent inventory,
	// including records beyond LIMIT. A malformed value must never be
	// interpreted as a different hash or hidden by pagination.
	var malformedClaim string
	malformedErr := readTx.QueryRowContext(ctx, `
		SELECT r.id FROM requests r
		JOIN transactions t ON t.request_id = r.id
		WHERE r.status = ? AND (
			t.tx_hash IS NULL OR typeof(t.tx_hash) <> 'text' OR length(t.tx_hash) <> 66 OR substr(t.tx_hash,1,2) <> '0x'
			OR substr(t.tx_hash,3) GLOB '*[^0-9a-fA-F]*'
			OR substr(t.tx_hash,3) = '0000000000000000000000000000000000000000000000000000000000000000'
		)
		LIMIT 1
	`, string(domain.ClaimStatusSent)).Scan(&malformedClaim)
	if malformedErr == nil {
		return nil, fmt.Errorf("sent claim %q has invalid persisted transaction hash", malformedClaim)
	}
	if !errors.Is(malformedErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate global sent transaction hashes: %w", malformedErr)
	}

	// Iteration 628: a duplicate transaction hash across different sent
	// claims must not be hidden by LIMIT pagination. One chain transaction
	// cannot safely settle two independent payout requests.
	var duplicateHash string
	var duplicateCount int
	duplicateErr := readTx.QueryRowContext(ctx, `
		SELECT lower(t.tx_hash), COUNT(DISTINCT r.id)
		FROM transactions t
		JOIN requests r ON r.id = t.request_id
		WHERE r.status = ?
		GROUP BY lower(t.tx_hash)
		HAVING COUNT(DISTINCT r.id) > 1
		LIMIT 1
	`, string(domain.ClaimStatusSent)).Scan(&duplicateHash, &duplicateCount)
	if duplicateErr == nil {
		return nil, fmt.Errorf("sent transaction hash %q is shared by %d claims", duplicateHash, duplicateCount)
	}
	if !errors.Is(duplicateErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate unique sent transaction hashes: %w", duplicateErr)
	}

	// Iteration 649: an acknowledged sent request must have its durable
	// signed attempt resolved by the same atomic Ack. An unresolved attempt
	// means the broadcast/acknowledgement boundary is ambiguous; never
	// process its receipt or allow another page to conceal the anomaly.
	var unresolvedSentClaim string
	unresolvedSentErr := readTx.QueryRowContext(ctx, `
		SELECT r.id FROM requests r
		JOIN signed_transaction_attempts a ON a.claim_id = r.id
		WHERE r.status = ? AND a.resolved_at IS NULL
		LIMIT 1
	`, string(domain.ClaimStatusSent)).Scan(&unresolvedSentClaim)
	if unresolvedSentErr == nil {
		return nil, fmt.Errorf("%w: sent claim %q retains unresolved signed journal", ErrUnresolvedSignedTransaction, unresolvedSentClaim)
	}
	if !errors.Is(unresolvedSentErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate unresolved sent journal inventory: %w", unresolvedSentErr)
	}

	// Iteration 646: a matching but malformed journal hash must not bypass
	// the comparison below. Inspect the entire sent inventory, not one page.
	var invalidJournalClaim string
	invalidJournalErr := readTx.QueryRowContext(ctx, `
		SELECT r.id FROM requests r
		JOIN signed_transaction_attempts a ON a.claim_id = r.id
		WHERE r.status = ? AND (
			a.tx_hash IS NULL OR typeof(a.tx_hash) <> 'text' OR length(a.tx_hash) <> 66 OR substr(a.tx_hash,1,2) <> '0x'
			OR substr(a.tx_hash,3) GLOB '*[^0-9a-fA-F]*'
			OR substr(a.tx_hash,3) = '0000000000000000000000000000000000000000000000000000000000000000'
		)
		LIMIT 1
	`, string(domain.ClaimStatusSent)).Scan(&invalidJournalClaim)
	if invalidJournalErr == nil {
		return nil, fmt.Errorf("sent claim %q has invalid signed journal hash", invalidJournalClaim)
	}
	if !errors.Is(invalidJournalErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate global signed journal hashes: %w", invalidJournalErr)
	}

	// Iteration 656: SQLite affinity alone does not guarantee durable journal
	// storage classes. Reject malformed evidence outside the selected page;
	// an operator must inspect and reconcile it, never auto-retry the payout.
	var invalidMetadataClaim string
	metadataErr := readTx.QueryRowContext(ctx, `
		SELECT r.id FROM requests r
		JOIN signed_transaction_attempts a ON a.claim_id = r.id
		WHERE r.status = ? AND (
			typeof(a.signed_tx) <> 'blob' OR length(a.signed_tx) = 0 OR
			typeof(a.nonce) <> 'integer' OR a.nonce < 0 OR
			typeof(a.chain_id) <> 'integer' OR a.chain_id <= 0 OR
			typeof(a.sender_address) <> 'text' OR
			length(a.sender_address) <> 42 OR
			substr(a.sender_address,1,2) <> '0x' OR
			substr(a.sender_address,3) GLOB '*[^0-9a-fA-F]*' OR
			substr(a.sender_address,3) = '0000000000000000000000000000000000000000' OR
			(typeof(a.prepared_at) <> 'text' OR trim(a.prepared_at) = '' OR strftime('%s', a.prepared_at) IS NULL) OR
			(a.resolved_at IS NOT NULL AND (typeof(a.resolved_at) <> 'text' OR trim(a.resolved_at) = '' OR strftime('%s', a.resolved_at) IS NULL))
		) LIMIT 1
	`, string(domain.ClaimStatusSent)).Scan(&invalidMetadataClaim)
	if metadataErr == nil {
		return nil, fmt.Errorf("sent claim %q has invalid signed journal metadata", invalidMetadataClaim)
	}
	if !errors.Is(metadataErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate signed journal metadata: %w", metadataErr)
	}

	// Iteration 661: validate the actual signed transaction, not just its
	// SQLite representation. Scan all sent journals within this same read
	// snapshot before LIMIT, so a corrupt signed payload on a later page
	// cannot be concealed by pagination.
	if err := validateSentSignedPayloads661(ctx, readTx, ""); err != nil {
		return nil, fmt.Errorf("validate global sent signed payloads: %w", err)
	}

	// Iteration 629: a durable signed attempt is authoritative evidence of
	// the exact transaction broadcast. Reject a mismatched transaction row
	// even if the inconsistent claim falls outside the selected page.
	var mismatchedClaim string
	journalErr := readTx.QueryRowContext(ctx, `
		SELECT r.id
		FROM requests r
		JOIN transactions t ON t.request_id = r.id
		JOIN signed_transaction_attempts a ON a.claim_id = r.id
		WHERE r.status = ? AND (t.tx_hash IS NULL OR a.tx_hash IS NULL OR lower(t.tx_hash) <> lower(a.tx_hash))
		LIMIT 1
	`, string(domain.ClaimStatusSent)).Scan(&mismatchedClaim)
	if journalErr == nil {
		return nil, fmt.Errorf("sent claim %q has transaction hash inconsistent with signed journal", mismatchedClaim)
	}
	if !errors.Is(journalErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate signed transaction journal consistency: %w", journalErr)
	}

	rows, err := readTx.QueryContext(ctx, `
		SELECT t.request_id, t.tx_hash, t.status
		FROM transactions t
		JOIN requests r ON r.id = t.request_id
		WHERE r.status = ?
		ORDER BY t.id ASC
		LIMIT ?
	`, string(domain.ClaimStatusSent), limit)
	if err != nil {
		return nil, fmt.Errorf("list pending transactions: %w", err)
	}
	defer rows.Close()

	var out []domain.PendingTx
	for rows.Next() {
		var claimID, txHash, txStatus string
		if err := rows.Scan(&claimID, &txHash, &txStatus); err != nil {
			return nil, err
		}
		if txStatus != string(domain.ClaimStatusSent) {
			return nil, fmt.Errorf("pending claim %q has transaction status %q instead of sent", claimID, txStatus)
		}
		// HexToHash silently pads/truncates malformed persisted values. A
		// receipt watcher must not query or finalize a different transaction.
		if len(txHash) != 66 || !strings.HasPrefix(txHash, "0x") {
			return nil, fmt.Errorf("invalid persisted transaction hash for claim %q", claimID)
		}
		decoded, decodeErr := hex.DecodeString(txHash[2:])
		if decodeErr != nil || len(decoded) != common.HashLength {
			return nil, fmt.Errorf("invalid persisted transaction hash for claim %q", claimID)
		}
		out = append(out, domain.PendingTx{
			ClaimID: claimID,
			TxHash:  common.BytesToHash(decoded),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read pending inventory snapshot: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close pending inventory rows: %w", err)
	}
	if err := readTx.Commit(); err != nil {
		return nil, fmt.Errorf("commit pending inventory snapshot: %w", err)
	}
	return out, nil
}

// terminalSQL6488_20 admits both database/sql transactions and a pinned
// connection holding BEGIN IMMEDIATE. This keeps all historical terminal
// evidence, chronology and trigger-postcondition validators unchanged while
// making the receipt-bound path immune to deferred read->write upgrades.
// The two implementations expose the same SQLite connection-scoped queries.
type terminalSQL6488_20 interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// validateTerminalChronology1698 must run before the terminal UPDATE: that
// UPDATE replaces updated_at and would otherwise erase evidence of a corrupt
// sent record. The reference instant is shared with the terminal write.
func validateTerminalChronology1698(ctx context.Context, tx terminalSQL6488_20, claimID string, terminalNow time.Time) error {
	var rawCreated, rawUpdated, createdType, updatedType string
	if err := tx.QueryRowContext(ctx, `SELECT created_at, updated_at, typeof(created_at), typeof(updated_at) FROM requests WHERE id=? AND status='sent'`, claimID).Scan(&rawCreated, &rawUpdated, &createdType, &updatedType); err != nil {
		return fmt.Errorf("inspect sent terminal chronology %q: %w", claimID, err)
	}
	created, createdErr := parseTime(rawCreated)
	updated, updatedErr := parseTime(rawUpdated)
	if createdType != "text" || updatedType != "text" || createdErr != nil || updatedErr != nil || rawCreated != formatTime(created) || rawUpdated != formatTime(updated) || created.After(terminalNow) || updated.After(terminalNow) || updated.Before(created) {
		return fmt.Errorf("invalid sent terminal chronology for %q", claimID)
	}
	// Iter1699: the matching sent transaction has its own chronology. A
	// terminal UPDATE also replaces its updated_at; reject bad persisted
	// timestamps before that evidence can be erased.
	var txCreatedRaw, txUpdatedRaw, txCreatedType, txUpdatedType string
	if err := tx.QueryRowContext(ctx, `SELECT created_at, updated_at, typeof(created_at), typeof(updated_at) FROM transactions WHERE request_id=? AND status='sent'`, claimID).Scan(&txCreatedRaw, &txUpdatedRaw, &txCreatedType, &txUpdatedType); err != nil {
		return fmt.Errorf("inspect sent transaction chronology %q: %w", claimID, err)
	}
	txCreated, txCreatedErr := parseTime(txCreatedRaw)
	txUpdated, txUpdatedErr := parseTime(txUpdatedRaw)
	// Iter1702: a transaction cannot predate the claim it settles. Checking
	// each row in isolation misses a cross-record chronology inversion.
	if txCreatedType != "text" || txUpdatedType != "text" || txCreatedErr != nil || txUpdatedErr != nil || txCreatedRaw != formatTime(txCreated) || txUpdatedRaw != formatTime(txUpdated) || txCreated.After(terminalNow) || txUpdated.After(terminalNow) || txUpdated.Before(txCreated) || txCreated.Before(created) {
		return fmt.Errorf("invalid sent transaction chronology for %q", claimID)
	}
	// Iter2153: pending inventory rejects negative or non-INTEGER chain
	// counters before receipt RPC, but direct terminal callers (including
	// legacy paths and crash-recovery adapters) can bypass that inventory.
	// A confirmation UPDATE would overwrite corrupt counters and thereby
	// launder the persisted evidence; a failure UPDATE would preserve it.
	// Inspect the original SQLite storage classes inside this write transaction
	// before either transition can commit. Do not rely on database/sql coercion.
	var badCounters int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions
		WHERE request_id=? AND (typeof(block_number) <> 'integer' OR
		block_number < 0 OR typeof(gas_used) <> 'integer' OR gas_used < 0)`,
		claimID).Scan(&badCounters); err != nil {
		return fmt.Errorf("validate terminal persisted chain counters for %q: %w", claimID, err)
	}
	if badCounters != 0 {
		return fmt.Errorf("invalid terminal persisted chain counters for %q", claimID)
	}
	return nil
}

// validateTerminalEvidence637 runs inside the same write transaction that
// finalizes a claim. A watcher read snapshot may be stale by the time an RPC
// receipt is accepted; recheck the authoritative signed journal at commit.
// Legacy sent records without a journal remain supported.
func validateTerminalEvidence637(ctx context.Context, tx terminalSQL6488_20, claimID string, terminalNow time.Time) error {
	// Iter1701: terminal chronology and immutable claim validation must use the
	// same captured instant. Re-reading the clock after the UPDATE can admit
	// evidence that was still future at the start of this terminal operation.
	// Iter1695: a terminal receipt must not legitimize a corrupt persisted
	// request. Validate the sent claim in the same transaction as the terminal
	// status change; the caller has already changed status to confirmed/failed.
	// Do not inspect the newly-written updated_at: use created_at and immutable
	// payout fields here, and enforce updated_at chronology before the write.
	var rawID, rawAmount, rawCreated string
	var idType, amountType, createdType, retriesType string
	var retries int
	// Iter2037: Go's database/sql converts SQLite BLOB values into strings
	// and numeric TEXT into integers. Terminal receipts must not normalize
	// corrupt persisted claim evidence while closing a payment.
	if err := tx.QueryRowContext(ctx, `SELECT id, amount_wei, created_at, retry_count,
		typeof(id), typeof(amount_wei), typeof(created_at), typeof(retry_count)
		FROM requests WHERE id=?`, claimID).Scan(&rawID, &rawAmount, &rawCreated, &retries,
		&idType, &amountType, &createdType, &retriesType); err != nil {
		return fmt.Errorf("inspect terminal claim evidence %q: %w", claimID, err)
	}
	amount, amountOK := new(big.Int).SetString(rawAmount, 10)
	created, createdErr := parseTime(rawCreated)
	if idType != "text" || amountType != "text" || createdType != "text" || retriesType != "integer" || rawID == "" || rawID != strings.TrimSpace(rawID) || !amountOK || amount.Sign() <= 0 || rawAmount != amount.String() || amount.BitLen() > 256 || retries < 0 || createdErr != nil || created.After(terminalNow) {
		return fmt.Errorf("invalid terminal claim evidence for %q", claimID)
	}
	// Iter1692: direct terminal callers must enforce the same canonical,
	// nonzero persisted hash rules as the pending receipt inventory. The
	// transaction may have been corrupted after a watcher snapshot, and
	// legacy terminal entrypoints do not necessarily use that inventory.
	var invalidHash int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM transactions WHERE request_id=? AND (
			tx_hash IS NULL OR typeof(tx_hash) <> 'text' OR
			length(tx_hash) <> 66 OR substr(tx_hash,1,2) <> '0x' OR
			substr(tx_hash,3) GLOB '*[^0-9a-fA-F]*' OR
			substr(tx_hash,3) = '0000000000000000000000000000000000000000000000000000000000000000'
		)`, claimID).Scan(&invalidHash); err != nil {
		return fmt.Errorf("validate terminal transaction hash for %q: %w", claimID, err)
	}
	if invalidHash != 0 {
		return fmt.Errorf("terminal transaction hash invalid for claim %q", claimID)
	}
	// Iter2155: inventory rejects a transaction hash shared by different sent
	// claims, but a direct terminal caller can bypass inventory entirely. Recheck
	// the cross-claim uniqueness fence in this very write transaction. Otherwise
	// a receipt for one chain payment could settle two separate payout requests.
	// Include all transaction statuses: a completed or failed sibling must not
	// allow a second claim to reuse the same on-chain payment as evidence.
	var duplicatePayment int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions t
		JOIN transactions other ON lower(other.tx_hash)=lower(t.tx_hash)
		WHERE t.request_id=? AND other.request_id<>t.request_id`, claimID).Scan(&duplicatePayment); err != nil {
		return fmt.Errorf("validate terminal cross-claim transaction uniqueness for %q: %w", claimID, err)
	}
	if duplicatePayment != 0 {
		return fmt.Errorf("terminal transaction hash shared with another claim for %q", claimID)
	}
	// Iter2160: Ack rejects a hash owned by another signed journal, but a
	// direct terminal entrypoint may run on a legacy sent row created before
	// that fence. A prepared or resolved signed attempt owns its hash even
	// when no sibling transaction row exists. Reject such cross-claim reuse
	// inside this same terminal write transaction, before committing either
	// the request or transaction state. CAST covers historical BLOB hashes.
	var foreignSignedOwner int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions t
		JOIN signed_transaction_attempts a
		ON lower(CAST(a.tx_hash AS TEXT))=lower(t.tx_hash)
		WHERE t.request_id=? AND a.claim_id<>t.request_id`, claimID).Scan(&foreignSignedOwner); err != nil {
		return fmt.Errorf("validate terminal signed cross-claim ownership for %q: %w", claimID, err)
	}
	if foreignSignedOwner != 0 {
		return fmt.Errorf("terminal transaction hash belongs to another signed claim for %q", claimID)
	}
	// Iteration 650: even a byte-for-byte matching journal is not
	// terminal evidence until Ack has durably marked the signed attempt
	// resolved. Check in the terminal write transaction, for both legacy
	// and receipt-bound terminal methods.
	var unresolved int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claimID).Scan(&unresolved); err != nil {
		return fmt.Errorf("validate terminal signed resolution for %q: %w", claimID, err)
	}
	if unresolved != 0 {
		return fmt.Errorf("%w: sent claim %q retains unresolved signed journal", ErrUnresolvedSignedTransaction, claimID)
	}
	// Iteration 656: terminal writes must reject corrupted metadata too,
	// even when the journal hash matches the transaction hash.
	var badMetadata int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM signed_transaction_attempts a WHERE a.claim_id=? AND (
			typeof(a.tx_hash) <> 'text' OR typeof(a.signed_tx) <> 'blob' OR
			length(a.signed_tx)=0 OR typeof(a.nonce) <> 'integer' OR a.nonce < 0 OR
			typeof(a.chain_id) <> 'integer' OR a.chain_id <= 0 OR
			typeof(a.sender_address) <> 'text' OR length(a.sender_address) <> 42 OR
			substr(a.sender_address,1,2) <> '0x' OR
			substr(a.sender_address,3) GLOB '*[^0-9a-fA-F]*' OR
			substr(a.sender_address,3) = '0000000000000000000000000000000000000000' OR
			(typeof(a.prepared_at) <> 'text' OR trim(a.prepared_at) = '' OR strftime('%s', a.prepared_at) IS NULL) OR
			(a.resolved_at IS NOT NULL AND (typeof(a.resolved_at) <> 'text' OR trim(a.resolved_at) = '' OR strftime('%s', a.resolved_at) IS NULL))
		)`, claimID).Scan(&badMetadata); err != nil {
		return fmt.Errorf("validate terminal signed journal metadata for %q: %w", claimID, err)
	}
	if badMetadata != 0 {
		return fmt.Errorf("terminal signed journal metadata invalid for claim %q", claimID)
	}
	// Iter2042: SQLite strftime accepts noncanonical offsets and cannot prove
	// preparation/resolution ordering. Terminal receipts must not launder an
	// already resolved signed journal with corrupt persisted chronology.
	journalRows, err := tx.QueryContext(ctx, `SELECT prepared_at, resolved_at,
		typeof(prepared_at), typeof(resolved_at)
		FROM signed_transaction_attempts WHERE claim_id=?`, claimID)
	if err != nil {
		return fmt.Errorf("inspect terminal signed chronology for %q: %w", claimID, err)
	}
	for journalRows.Next() {
		var preparedRaw, preparedType, resolvedType string
		var resolvedRaw sql.NullString
		if err := journalRows.Scan(&preparedRaw, &resolvedRaw, &preparedType, &resolvedType); err != nil {
			journalRows.Close()
			return fmt.Errorf("scan terminal signed chronology for %q: %w", claimID, err)
		}
		prepared, pErr := parseTime(preparedRaw)
		if preparedType != "text" || pErr != nil || preparedRaw != formatTime(prepared) || prepared.After(terminalNow) || !resolvedRaw.Valid || resolvedType != "text" {
			journalRows.Close()
			return fmt.Errorf("invalid terminal signed chronology for %q", claimID)
		}
		resolved, rErr := parseTime(resolvedRaw.String)
		if rErr != nil || resolvedRaw.String != formatTime(resolved) || resolved.Before(prepared) || resolved.After(terminalNow) {
			journalRows.Close()
			return fmt.Errorf("invalid terminal signed chronology for %q", claimID)
		}
	}
	if err := journalRows.Err(); err != nil {
		journalRows.Close()
		return fmt.Errorf("iterate terminal signed chronology for %q: %w", claimID, err)
	}
	journalRows.Close()
	// Iteration 662: terminal writes must independently validate the signed
	// bytes under their write transaction; an earlier watcher snapshot is
	// insufficient evidence after a concurrent or corrupted DB change.
	if err := validateSentSignedPayloads661(ctx, tx, claimID); err != nil {
		return fmt.Errorf("validate terminal signed payload for %q: %w", claimID, err)
	}
	var mismatches int
	err = tx.QueryRowContext(ctx, `
        SELECT COUNT(*) FROM signed_transaction_attempts a
        JOIN transactions t ON t.request_id = a.claim_id
        WHERE a.claim_id = ? AND (
            a.tx_hash IS NULL OR t.tx_hash IS NULL OR
            typeof(a.tx_hash) <> 'text' OR typeof(t.tx_hash) <> 'text' OR
            length(a.tx_hash) <> 66 OR length(t.tx_hash) <> 66 OR
            substr(a.tx_hash,1,2) <> '0x' OR substr(t.tx_hash,1,2) <> '0x' OR
            substr(a.tx_hash,3) GLOB '*[^0-9a-fA-F]*' OR
            substr(t.tx_hash,3) GLOB '*[^0-9a-fA-F]*' OR
            substr(a.tx_hash,3) = '0000000000000000000000000000000000000000000000000000000000000000' OR
            substr(t.tx_hash,3) = '0000000000000000000000000000000000000000000000000000000000000000' OR
            lower(a.tx_hash) <> lower(t.tx_hash)
        )`, claimID).Scan(&mismatches)
	if err != nil {
		return fmt.Errorf("validate terminal signed journal for %q: %w", claimID, err)
	}
	if mismatches != 0 {
		return fmt.Errorf("terminal signed journal mismatch for claim %q", claimID)
	}
	return nil
}

// verifyTerminalPostcondition2204 prevents a successful SQLite UPDATE from
// being mistaken for a durable terminal transition. AFTER triggers may undo
// either row while RowsAffected still reports one. Run in the same write tx
// so a mismatch rolls back both sides and preserves the original sent claim.
func verifyTerminalPostcondition2204(ctx context.Context, tx terminalSQL6488_20, claimID string, confirmed bool) error {
	expected := string(domain.ClaimStatusFailed)
	if confirmed {
		expected = string(domain.ClaimStatusConfirmed)
	}
	var requestStatus, paymentStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claimID).Scan(&requestStatus); err != nil {
		return fmt.Errorf("inspect terminal request postcondition: %w", err)
	}
	if err := tx.QueryRowContext(ctx, `SELECT status FROM transactions WHERE request_id=?`, claimID).Scan(&paymentStatus); err != nil {
		return fmt.Errorf("inspect terminal transaction postcondition: %w", err)
	}
	if requestStatus != expected || paymentStatus != expected {
		return fmt.Errorf("terminal postcondition mismatch for claim %q: request=%q transaction=%q expected=%q", claimID, requestStatus, paymentStatus, expected)
	}
	return nil
}

// terminalSnapshot2894 preserves the immutable payout identity and the exact
// sent transaction hash across terminal receipt writes. A trigger may modify
// unrelated fields while leaving status and receipt counters apparently valid.
type terminalSnapshot2894 struct {
	identity [12]string
	hash     string
}

func captureTerminalSnapshot2894(ctx context.Context, tx terminalSQL6488_20, claimID string) (terminalSnapshot2894, error) {
	var snapshot terminalSnapshot2894
	var err error
	snapshot.identity, err = unsignedReleaseIdentity2880(ctx, tx, claimID)
	if err != nil {
		return snapshot, fmt.Errorf("snapshot terminal payout identity: %w", err)
	}
	err = tx.QueryRowContext(ctx, `SELECT quote(tx_hash) FROM transactions WHERE request_id=? AND status='sent'`, claimID).Scan(&snapshot.hash)
	if err != nil {
		return snapshot, fmt.Errorf("snapshot terminal transaction hash: %w", err)
	}
	return snapshot, nil
}

func verifyTerminalSnapshot2894(ctx context.Context, tx terminalSQL6488_20, claimID string, before terminalSnapshot2894, now string, confirmed bool, reason string) error {
	after, err := unsignedReleaseIdentity2880(ctx, tx, claimID)
	if err != nil {
		return fmt.Errorf("inspect terminal payout identity: %w", err)
	}
	if after != before.identity {
		return fmt.Errorf("terminal payout identity changed for claim %q", claimID)
	}
	var hash, requestUpdated, transactionUpdated, persistedReason string
	err = tx.QueryRowContext(ctx, `SELECT quote(tx_hash), updated_at FROM transactions WHERE request_id=?`, claimID).Scan(&hash, &transactionUpdated)
	if err != nil {
		return fmt.Errorf("inspect terminal transaction snapshot: %w", err)
	}
	err = tx.QueryRowContext(ctx, `SELECT updated_at, reason FROM requests WHERE id=?`, claimID).Scan(&requestUpdated, &persistedReason)
	if err != nil {
		return fmt.Errorf("inspect terminal request snapshot: %w", err)
	}
	if hash != before.hash || requestUpdated != now || transactionUpdated != now || (!confirmed && persistedReason != reason) {
		return fmt.Errorf("terminal evidence changed after write for claim %q", claimID)
	}
	return nil
}

// ConfirmObservedTransaction642 atomically binds the terminal write to the
// exact canonical receipt hash. A stale watcher snapshot cannot close a
// different sent transaction, even for legacy rows without signed journals.
func (s *Store) ConfirmObservedTransaction642(ctx context.Context, claimID string, observedHash common.Hash, blockNumber, gasUsed uint64) error {
	// Iter2029: SQLite INTEGER is signed; never bind overflowing receipt counters.
	// The legacy ConfirmTransaction path already enforces the same boundary.
	if blockNumber > math.MaxInt64 || gasUsed > math.MaxInt64 {
		return fmt.Errorf("observed confirmation block or gas counter exceeds SQLite int64")
	}
	if observedHash == (common.Hash{}) {
		return fmt.Errorf("empty observed receipt hash")
	}
	return s.terminalObserved642(ctx, claimID, observedHash, true, blockNumber, gasUsed, "")
}

// FailObservedTransaction642 applies the same hash fence to reverted receipts.
func (s *Store) FailObservedTransaction642(ctx context.Context, claimID string, observedHash common.Hash, reason string) error {
	if observedHash == (common.Hash{}) {
		return fmt.Errorf("empty observed receipt hash")
	}
	return s.terminalObserved642(ctx, claimID, observedHash, false, 0, 0, reason)
}

func (s *Store) terminalObserved642(ctx context.Context, claimID string, observedHash common.Hash, confirmed bool, blockNumber, gasUsed uint64, reason string) error {
	// Iter1689: terminal payout mutations must reject invalid callers before
	// dereferencing the store or opening a database transaction.
	if s == nil || s.db == nil {
		return errors.New("terminal payout transition requires sqlite store")
	}
	if ctx == nil {
		return errors.New("terminal payout transition requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if claimID == "" || claimID != strings.TrimSpace(claimID) {
		return errors.New("terminal payout transition requires canonical claim ID")
	}

	// Iter6488.20: the watcher and reconciliation heartbeat can write between
	// the first SELECT and the terminal UPDATE. A deferred BeginTx first opens
	// a WAL read snapshot, so promoting it later to a writer can return
	// SQLITE_BUSY(_SNAPSHOT) forever under ordinary concurrent writers. Pin one
	// connection and reserve the single-writer slot BEFORE reading evidence.
	// No snapshots, immutable identities, row-count gates or signed-journal
	// checks may be moved outside this BEGIN IMMEDIATE transaction.
	tx, err := s.db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("obtain observed terminal sqlite connection: %w", err)
	}
	defer tx.Close() //nolint:errcheck
	if _, err = tx.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return fmt.Errorf("begin immediate observed terminal transition: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			rollbackImmediateConnection4951(tx)
		}
	}()
	var persistedHash, persistedHashType string
	err = tx.QueryRowContext(ctx, `SELECT tx_hash, typeof(tx_hash) FROM transactions WHERE request_id=? AND status='sent'`, claimID).Scan(&persistedHash, &persistedHashType)
	if errors.Is(err, sql.ErrNoRows) {
		// Iter2032: preserve the terminal transition's public missing/stale
		// claim contract. A receipt cannot authorize a row that is not sent.
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("read observed terminal transaction: %w", err)
	}
	// Exercise the read/write upgrade race under a second SQLite connection.
	terminalReadCheckpoint6488_20(ctx)
	// Iter2030: scanning a SQLite BLOB into Go string silently converts it.
	// The receipt fence must require the canonical TEXT storage class.
	if persistedHashType != "text" || !strings.EqualFold(persistedHash, observedHash.Hex()) || len(persistedHash) != 66 {
		return fmt.Errorf("observed receipt hash differs from persisted sent transaction for claim %q", claimID)
	}
	// The receipt is evidence for one payment, not permission to close a
	// request that also has a second (possibly non-sent) transaction row.
	// Check the complete claim history inside the same write transaction.
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claimID).Scan(&count); err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("observed terminal transition requires exactly one transaction for %q: %d", claimID, count)
	}
	if !confirmed {
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claimID).Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			return fmt.Errorf("%w: claim %s", ErrUnresolvedSignedTransaction, claimID)
		}
	}
	terminalNow := time.Now().UTC()
	if err := validateTerminalChronology1698(ctx, tx, claimID, terminalNow); err != nil {
		return err
	}
	terminalBefore2894, err := captureTerminalSnapshot2894(ctx, tx, claimID)
	if err != nil {
		return err
	}
	now := formatTime(terminalNow)
	var result sql.Result
	if confirmed {
		result, err = tx.ExecContext(ctx, `UPDATE requests SET status='confirmed', updated_at=? WHERE id=? AND status='sent'`, now, claimID)
	} else {
		result, err = tx.ExecContext(ctx, `UPDATE requests SET status='failed', reason=?, updated_at=? WHERE id=? AND status='sent'`, reason, now, claimID)
	}
	if err != nil {
		return fmt.Errorf("update observed terminal request: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	if confirmed {
		result, err = tx.ExecContext(ctx, `UPDATE transactions SET status='confirmed', block_number=?, gas_used=?, updated_at=? WHERE request_id=? AND status='sent' AND lower(tx_hash)=lower(?)`, blockNumber, gasUsed, now, claimID, observedHash.Hex())
	} else {
		result, err = tx.ExecContext(ctx, `UPDATE transactions SET status='failed', updated_at=? WHERE request_id=? AND status='sent' AND lower(tx_hash)=lower(?)`, now, claimID, observedHash.Hex())
	}
	if err != nil {
		return fmt.Errorf("update observed terminal transaction: %w", err)
	}
	n, err = result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("observed terminal transaction update affected %d rows", n)
	}
	// Settle actual receipt gas atomically with the terminal transition.
	if err := s.settleOwnerGas6562(ctx, tx, claimID); err != nil {
		return fmt.Errorf("settle owner campaign gas: %w", err)
	}
	if err := validateTerminalEvidence637(ctx, tx, claimID, terminalNow); err != nil {
		return err
	}
	if err := verifyTerminalPostcondition2204(ctx, tx, claimID, confirmed); err != nil {
		return err
	}
	// Iter2890: status-only postconditions cannot establish that an AFTER
	// trigger preserved the receipt we just confirmed. Fence the canonical
	// hash and the receipt counters inside the same write transaction.
	if err := verifyObservedReceiptPostcondition2890(ctx, tx, claimID, observedHash, confirmed, blockNumber, gasUsed); err != nil {
		return err
	}
	if err := verifyTerminalSnapshot2894(ctx, tx, claimID, terminalBefore2894, now, confirmed, reason); err != nil {
		return err
	}
	// Iter2444: terminal receipt transitions must not commit after cancellation
	// becomes observable during the final durable-evidence checks. The
	// transaction rollback preserves both sent rows for a later watcher pass.
	terminalPrecommitCheckpoint2444(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `COMMIT`); err != nil {
		return fmt.Errorf("commit observed terminal transition: %w", err)
	}
	committed = true
	return nil
}

// verifyObservedReceiptPostcondition2890 ensures a terminal receipt-bound
// transition did not commit a different canonical hash or altered gas/block
// metadata via an AFTER trigger. RowsAffected alone is insufficient in SQLite.
func verifyObservedReceiptPostcondition2890(ctx context.Context, tx terminalSQL6488_20, claimID string, observedHash common.Hash, confirmed bool, blockNumber, gasUsed uint64) error {
	var hash, hashType string
	var block, gas sql.NullInt64
	var blockType, gasType string
	err := tx.QueryRowContext(ctx, `SELECT tx_hash, typeof(tx_hash), block_number, gas_used, typeof(block_number), typeof(gas_used) FROM transactions WHERE request_id=?`, claimID).
		Scan(&hash, &hashType, &block, &gas, &blockType, &gasType)
	if err != nil {
		return fmt.Errorf("inspect observed receipt postcondition: %w", err)
	}
	if hashType != "text" || len(hash) != 66 || !strings.EqualFold(hash, observedHash.Hex()) {
		return fmt.Errorf("observed receipt hash changed during terminal transition for claim %q", claimID)
	}
	if confirmed && (blockType != "integer" || gasType != "integer" || !block.Valid || !gas.Valid || block.Int64 != int64(blockNumber) || gas.Int64 != int64(gasUsed)) {
		return fmt.Errorf("observed receipt counters changed during terminal transition for claim %q", claimID)
	}
	return nil
}

func verifyConfirmedCounters2893(ctx context.Context, tx *sql.Tx, claimID string, blockNumber, gasUsed uint64) error {
	var block, gas sql.NullInt64
	var blockType, gasType string
	if err := tx.QueryRowContext(ctx, `SELECT block_number, gas_used, typeof(block_number), typeof(gas_used) FROM transactions WHERE request_id=?`, claimID).Scan(&block, &gas, &blockType, &gasType); err != nil {
		return fmt.Errorf("inspect confirmed receipt counters: %w", err)
	}
	if blockType != "integer" || gasType != "integer" || !block.Valid || !gas.Valid || block.Int64 != int64(blockNumber) || gas.Int64 != int64(gasUsed) {
		return fmt.Errorf("confirmed receipt counters changed during terminal transition for claim %q", claimID)
	}
	return nil
}

// ConfirmTransaction marks the claim as 'confirmed' and updates the transaction
// record with blockNumber and gasUsed.  Both writes are atomic.
func (s *Store) ConfirmTransaction(ctx context.Context, claimID string, blockNumber, gasUsed uint64) error {
	// Iter1689: terminal payout mutations must reject invalid callers before
	// dereferencing the store or opening a database transaction.
	if s == nil || s.db == nil {
		return errors.New("terminal payout transition requires sqlite store")
	}
	if ctx == nil {
		return errors.New("terminal payout transition requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if claimID == "" || claimID != strings.TrimSpace(claimID) {
		return errors.New("terminal payout transition requires canonical claim ID")
	}

	// Iter1748: a receipt's unsigned counters must be representable by
	// SQLite's signed INTEGER. Reject before any terminal state transition.
	if blockNumber > math.MaxInt64 || gasUsed > math.MaxInt64 {
		return fmt.Errorf("confirm transaction block or gas counter exceeds SQLite int64")
	}
	terminalNow := time.Now().UTC()
	now := formatTime(terminalNow)

	dbTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin confirm tx: %w", err)
	}
	defer dbTx.Rollback() //nolint:errcheck
	if err := validateTerminalChronology1698(ctx, dbTx, claimID, terminalNow); err != nil {
		return err
	}
	terminalBefore2894, err := captureTerminalSnapshot2894(ctx, dbTx, claimID)
	if err != nil {
		return err
	}

	result, err := dbTx.ExecContext(ctx, `
		UPDATE requests SET status = ?, updated_at = ? WHERE id = ? AND status = ?
	`, string(domain.ClaimStatusConfirmed), now, claimID, string(domain.ClaimStatusSent))
	if err != nil {
		return fmt.Errorf("confirm claim: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}

	transactionResult, err := dbTx.ExecContext(ctx, `
		UPDATE transactions
		SET status = ?, block_number = ?, gas_used = ?, updated_at = ?
		WHERE request_id = ? AND status = ?
	`, string(domain.ClaimStatusConfirmed), blockNumber, gasUsed, now, claimID, string(domain.ClaimStatusSent))
	if err != nil {
		return fmt.Errorf("confirm transaction record: %w", err)
	}
	transactionRows, err := transactionResult.RowsAffected()
	if err != nil {
		return err
	}
	if transactionRows != 1 {
		return fmt.Errorf("confirm transaction record: expected one sent transaction for claim %q, got %d", claimID, transactionRows)
	}
	var totalTransactions int
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claimID).Scan(&totalTransactions); err != nil {
		return err
	}
	if totalTransactions != 1 {
		return fmt.Errorf("terminal transition requires exactly one total transaction for claim %q: %d", claimID, totalTransactions)
	}

	if err := settleOwnerGas6568(ctx, dbTx, claimID); err != nil {
		return fmt.Errorf("settle owner campaign gas: %w", err)
	}
	if err := validateTerminalEvidence637(ctx, dbTx, claimID, terminalNow); err != nil {
		return err
	}
	if err := verifyTerminalPostcondition2204(ctx, dbTx, claimID, true); err != nil {
		return err
	}
	// Iter2893: legacy confirmation also needs to preserve the exact receipt
	// counters; a status-only postcondition is not enough after AFTER triggers.
	if err := verifyConfirmedCounters2893(ctx, dbTx, claimID, blockNumber, gasUsed); err != nil {
		return err
	}
	if err := verifyTerminalSnapshot2894(ctx, dbTx, claimID, terminalBefore2894, now, true, ""); err != nil {
		return err
	}
	// Iter2444: terminal receipt transitions must not commit after cancellation
	// becomes observable during the final durable-evidence checks. The
	// transaction rollback preserves both sent rows for a later watcher pass.
	terminalPrecommitCheckpoint2444(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}
	return dbTx.Commit()
}

// FailTransaction marks the claim and its transaction record as 'failed'.
func (s *Store) FailTransaction(ctx context.Context, claimID string, reason string) error {
	// Iter1689: terminal payout mutations must reject invalid callers before
	// dereferencing the store or opening a database transaction.
	if s == nil || s.db == nil {
		return errors.New("terminal payout transition requires sqlite store")
	}
	if ctx == nil {
		return errors.New("terminal payout transition requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if claimID == "" || claimID != strings.TrimSpace(claimID) {
		return errors.New("terminal payout transition requires canonical claim ID")
	}

	terminalNow := time.Now().UTC()
	now := formatTime(terminalNow)
	dbTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin fail tx: %w", err)
	}
	defer dbTx.Rollback() //nolint:errcheck

	// Never mark a claim failed while a signed transaction might already have
	// been accepted by the network. A receipt is required to resolve it.
	var pending int
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id = ? AND resolved_at IS NULL`, claimID).Scan(&pending); err != nil {
		return err
	}
	if pending != 0 {
		return fmt.Errorf("%w: claim %s", ErrUnresolvedSignedTransaction, claimID)
	}
	// Iter1714: after the unresolved-signature fence, preserve the historical
	// sent-only ErrNotFound contract before reading terminal chronology.
	var currentStatus string
	if err := dbTx.QueryRowContext(ctx, `SELECT status FROM requests WHERE id = ?`, claimID).Scan(&currentStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("inspect terminal claim status: %w", err)
	}
	if currentStatus != string(domain.ClaimStatusSent) {
		return ErrNotFound
	}
	// Iter1707: preserve the unresolved-signed fence even for a sending
	// reservation; only then validate chronology of a sent record.
	if err := validateTerminalChronology1698(ctx, dbTx, claimID, terminalNow); err != nil {
		return err
	}
	terminalBefore2894, err := captureTerminalSnapshot2894(ctx, dbTx, claimID)
	if err != nil {
		return err
	}
	// A reverted on-chain transaction must already have a persisted sent
	// record. Never let the watcher convert an unsigned sending reservation
	// into failed: that reservation needs explicit operator investigation.
	result, err := dbTx.ExecContext(ctx, `UPDATE requests SET status = ?, reason = ?, updated_at = ? WHERE id = ? AND status = 'sent'`, string(domain.ClaimStatusFailed), reason, now, claimID)
	if err != nil {
		return fmt.Errorf("fail claim: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return ErrNotFound
	}
	transactionResult, err := dbTx.ExecContext(ctx, `UPDATE transactions SET status = ?, updated_at = ? WHERE request_id = ? AND status = ?`, string(domain.ClaimStatusFailed), now, claimID, string(domain.ClaimStatusSent))
	if err != nil {
		return fmt.Errorf("fail transaction record: %w", err)
	}
	transactionRows, err := transactionResult.RowsAffected()
	if err != nil {
		return err
	}
	if transactionRows != 1 {
		return fmt.Errorf("fail transaction record: expected one sent transaction for claim %q, got %d", claimID, transactionRows)
	}
	var totalTransactions int
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claimID).Scan(&totalTransactions); err != nil {
		return err
	}
	if totalTransactions != 1 {
		return fmt.Errorf("terminal transition requires exactly one total transaction for claim %q: %d", claimID, totalTransactions)
	}
	if err := settleOwnerGas6568(ctx, dbTx, claimID); err != nil {
		return fmt.Errorf("settle owner campaign gas: %w", err)
	}
	if err := validateTerminalEvidence637(ctx, dbTx, claimID, terminalNow); err != nil {
		return err
	}
	if err := verifyTerminalPostcondition2204(ctx, dbTx, claimID, false); err != nil {
		return err
	}
	if err := verifyTerminalSnapshot2894(ctx, dbTx, claimID, terminalBefore2894, now, false, reason); err != nil {
		return err
	}
	// Iter2444: terminal receipt transitions must not commit after cancellation
	// becomes observable during the final durable-evidence checks. The
	// transaction rollback preserves both sent rows for a later watcher pass.
	terminalPrecommitCheckpoint2444(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}
	return dbTx.Commit()
}

// ListStuckSending returns claims that have been in 'sending' state for longer
// than stuckAfter, excluding every claim with signed history (even resolved).
// Signed claims require on-chain investigation, not an unsent retry path.
func (s *Store) ListStuckSending(ctx context.Context, stuckAfter time.Duration, limit int) ([]domain.Claim, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("stuck sending listing requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("stuck sending listing requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if stuckAfter < 0 {
		return nil, errors.New("stuck sending requires nonnegative age")
	}
	if limit <= 0 {
		return nil, nil
	}
	inventoryNow := time.Now().UTC()
	cutoff := inventoryNow.Add(-stuckAfter)
	// Iter1711: validate the persisted decimal text, not only scanClaim's
	// parsed big.Int. A noncanonical amount must never be offered for release.
	// Use one read transaction so validation and returned rows share a snapshot.
	readTx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("begin stuck sending snapshot: %w", err)
	}
	defer readTx.Rollback() //nolint:errcheck
	amountRows, err := readTx.QueryContext(ctx, `
		SELECT id, amount_wei, created_at, updated_at, next_attempt_at, token_type, token_address FROM requests
		WHERE status = ? AND NOT EXISTS
		(SELECT 1 FROM signed_transaction_attempts a WHERE a.claim_id = requests.id)
	`, string(domain.ClaimStatusSending))
	if err != nil {
		return nil, fmt.Errorf("inspect stuck sending amounts: %w", err)
	}
	for amountRows.Next() {
		var id, rawAmount, rawCreated, rawUpdated, rawTokenType, rawTokenAddress string
		var rawNext sql.NullString
		if err := amountRows.Scan(&id, &rawAmount, &rawCreated, &rawUpdated, &rawNext, &rawTokenType, &rawTokenAddress); err != nil {
			amountRows.Close()
			return nil, fmt.Errorf("scan stuck sending amount: %w", err)
		}
		// Iter1974: scanClaim normalizes token_address with HexToAddress,
		// which silently maps malformed contract strings to the zero address.
		// Reject corrupt ERC20 contract identities before returning ANY payout.
		// Iter1975: an all-zero ERC20 contract is syntactically hexadecimal,
		// but the sender rejects it before signing. Fail closed across the
		// entire unsigned inventory rather than returning a partial page.
		if rawTokenType == string(domain.TokenTypeERC20) &&
			(!common.IsHexAddress(rawTokenAddress) || common.HexToAddress(rawTokenAddress) == (common.Address{})) {
			amountRows.Close()
			return nil, fmt.Errorf("invalid unsigned sending ERC20 contract address for claim %q", id)
		}
		amount, ok := new(big.Int).SetString(rawAmount, 10)
		// Iter1750: a reservation outside the recovery page is still payout
		// evidence. It must fit EVM uint256 before an operator can retry it.
		if !ok || amount.Sign() <= 0 || amount.BitLen() > 256 || rawAmount != amount.String() {
			amountRows.Close()
			return nil, fmt.Errorf("invalid unsigned sending reservation amount for claim %q", id)
		}
		// Iter1961: the durable recovery boundary uses canonical UTC timestamps.
		// Parsing a valid offset or noncanonical fraction into the same instant
		// is insufficient: other persisted queries still inspect timestamp text.
		// Reject such reservations globally, including outside LIMIT/cutoff,
		// rather than allowing conflicting inventory interpretations.
		created, createdErr := parseTime(rawCreated)
		updated, updatedErr := parseTime(rawUpdated)
		if createdErr != nil || updatedErr != nil ||
			rawCreated != formatTime(created) || rawUpdated != formatTime(updated) {
			amountRows.Close()
			return nil, fmt.Errorf("noncanonical unsigned sending reservation timestamps for claim %q", id)
		}
		// Iter1965: a nullable retry deadline is also persisted temporal evidence.
		// scanClaim accepts alternate RFC3339 spellings, which can disagree with
		// SQLite text ordering. Validate the entire unsigned inventory, not
		// only the recovery page, before releasing any payout reservation.
		if rawNext.Valid {
			next, nextErr := parseTime(rawNext.String)
			if nextErr != nil || rawNext.String != formatTime(next) {
				amountRows.Close()
				return nil, fmt.Errorf("noncanonical unsigned sending retry deadline for claim %q", id)
			}
		}
	}
	if err := amountRows.Err(); err != nil {
		amountRows.Close()
		return nil, fmt.Errorf("iterate stuck sending amounts: %w", err)
	}
	if err := amountRows.Close(); err != nil {
		return nil, fmt.Errorf("close stuck sending amounts: %w", err)
	}
	// Iter1981: SQLite's type-sensitive equality hides a BLOB status containing
	// the bytes 'sending'. Such a durable reservation must not silently vanish
	// from the unsigned recovery inventory. Inspect its text-equivalent value
	// before the ordinary TEXT-only inventory, within the same read snapshot.
	var corruptStatusID string
	statusErr := readTx.QueryRowContext(ctx, `
		SELECT id FROM requests WHERE typeof(status) <> 'text'
		AND CAST(status AS TEXT) = ?
		AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts a WHERE a.claim_id = requests.id)
		LIMIT 1
	`, string(domain.ClaimStatusSending)).Scan(&corruptStatusID)
	if statusErr == nil {
		return nil, fmt.Errorf("unsigned sending reservation %q has invalid SQLite status storage", corruptStatusID)
	}
	if !errors.Is(statusErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate unsigned sending status storage: %w", statusErr)
	}
	// Iter1963: timestamp BLOB storage must also fail closed, even when Scan
	// coerces its bytes to an otherwise canonical timestamp string.
	// Iter1751: Go's SQLite driver can coerce BLOB storage into a string
	// or integer on Scan. Verify the original storage classes globally,
	// including candidates outside the recovery cutoff or LIMIT.
	var invalidTypeID string
	typeErr := readTx.QueryRowContext(ctx, `
		SELECT id FROM requests WHERE status = ?
		AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts a WHERE a.claim_id = requests.id)
		AND (typeof(amount_wei) <> 'text' OR typeof(retry_count) <> 'integer'
		OR typeof(token_decimals) <> 'integer'
		OR typeof(token_type) <> 'text'
		OR typeof(address) <> 'text'
		OR typeof(token_address) <> 'text'
		-- Iter1977: metadata is part of the persisted reservation identity.
		-- SQLite Scan can coerce BLOB bytes into strings, masking corruption.
		-- Check every unsigned row, not only the requested recovery page.
		OR typeof(token_id) <> 'text'
		OR typeof(token_symbol) <> 'text'
		OR typeof(campaign_id) <> 'text'
		OR typeof(invitation_code) <> 'text'
		-- Iter1980: reservation identity and failure reason must retain TEXT storage.
		OR typeof(id) <> 'text' OR typeof(reason) <> 'text'
		OR typeof(created_at) <> 'text' OR typeof(updated_at) <> 'text'
		OR (next_attempt_at IS NOT NULL AND typeof(next_attempt_at) <> 'text')) LIMIT 1
	`, string(domain.ClaimStatusSending)).Scan(&invalidTypeID)
	if typeErr == nil {
		return nil, fmt.Errorf("unsigned sending reservation %q has invalid SQLite storage types", invalidTypeID)
	}
	if !errors.Is(typeErr, sql.ErrNoRows) {
		return nil, fmt.Errorf("validate unsigned sending storage types: %w", typeErr)
	}
	rows, err := readTx.QueryContext(ctx, `
		SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at
		FROM requests
		WHERE status = ?
          AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts a WHERE a.claim_id = requests.id)
		ORDER BY id ASC
	`, string(domain.ClaimStatusSending))
	if err != nil {
		return nil, fmt.Errorf("list stuck sending: %w", err)
	}
	defer rows.Close()

	var claims []domain.Claim
	for rows.Next() {
		claim, err := scanClaim(rows)
		if err != nil {
			return nil, err
		}
		// Iter1056: recovery candidates are payout reservations, not merely
		// timestamps. Never expose a malformed unsigned reservation to an
		// operator's release/retry workflow, even when it is outside the
		// requested limit or newer than the cutoff.
		// Iter1969: token transfer identity is part of the durable payout
		// reservation. Legacy rows may have an empty token type, but a
		// nonempty unsupported type must never enter unsent recovery. Check
		// every unsigned reservation before pagination, not just candidates.
		if claim.TokenType != "" && !domain.IsValidTokenType(claim.TokenType) {
			return nil, fmt.Errorf("invalid unsigned sending token type for claim %q", claim.ID)
		}
		// Iter1976: a zero recipient is valid hexadecimal text, but neither
		// the worker nor sender may transfer to it. Reject it before returning
		// any recovery candidates, including records outside the page.
		if claim.Address == (common.Address{}) {
			return nil, fmt.Errorf("invalid unsigned sending zero recipient for claim %q", claim.ID)
		}
		if claim.ID == "" || claim.ID != strings.TrimSpace(claim.ID) ||
			claim.AmountWei == nil || claim.AmountWei.Sign() <= 0 || claim.RetryCount < 0 ||
			claim.TokenDecimals < 0 || claim.TokenDecimals > 255 ||
			claim.UpdatedAt.Before(claim.CreatedAt) ||
			claim.CreatedAt.IsZero() || claim.UpdatedAt.IsZero() ||
			claim.CreatedAt.After(inventoryNow) || claim.UpdatedAt.After(inventoryNow) {
			return nil, fmt.Errorf("invalid unsigned sending reservation for claim %q", claim.ID)
		}
		// Iter1055: inspect every unsigned sending reservation, including
		// malformed timestamps that SQLite julianday previously hid. A
		// corrupted reservation must fail closed rather than disappear from
		// recovery inventory. Filter using the
		// persisted full-precision time before exposing a recovery candidate.
		if claim.UpdatedAt.After(cutoff) {
			continue
		}
		claims = append(claims, claim)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Iter1050: SQLite's rounded julianday ordering is not authoritative
	// for submillisecond timestamps. Sort by exact parsed instants before
	// applying the caller's limit so the oldest stranded payout wins.
	sort.Slice(claims, func(i, j int) bool {
		if claims[i].UpdatedAt.Equal(claims[j].UpdatedAt) {
			return claims[i].ID < claims[j].ID
		}
		return claims[i].UpdatedAt.Before(claims[j].UpdatedAt)
	})
	if len(claims) > limit {
		claims = claims[:limit]
	}
	return claims, nil
}

const (
	runtimePolicyCooldownSeconds     = "cooldown_seconds"
	runtimePolicyRateLimitIPPerHour  = "rate_limit_ip_per_hour"
	runtimePolicyRateLimitAddrPerDay = "rate_limit_addr_per_day"
	runtimePolicyDailyBudgetWei      = "daily_budget_wei"
	runtimePolicyTokenBudgetPrefix   = "token_daily_budget_wei:"
)

// GetRuntimePolicy returns persisted runtime policy overrides. Unknown or
// malformed values are ignored so env/default configuration remains the fallback.
func (s *Store) GetRuntimePolicy(ctx context.Context) (domain.RuntimePolicy, error) {
	if s == nil || s.db == nil {
		return domain.RuntimePolicy{}, errors.New("runtime policy requires sqlite store")
	}
	if ctx == nil {
		return domain.RuntimePolicy{}, errors.New("runtime policy requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.RuntimePolicy{}, err
	}

	return readRuntimePolicy(ctx, s.db)
}

// readRuntimePolicy also accepts a transaction, so the audited before-state
// can be read from the same snapshot as the write that replaces it.
func readRuntimePolicy(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}) (domain.RuntimePolicy, error) {
	rows, err := q.QueryContext(ctx, `SELECT key, value FROM runtime_policy`)
	if err != nil {
		return domain.RuntimePolicy{}, fmt.Errorf("get runtime policy: %w", err)
	}
	defer rows.Close()
	policy := domain.RuntimePolicy{TokenDailyBudgetWei: make(map[string]*big.Int)}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return domain.RuntimePolicy{}, err
		}
		value = strings.TrimSpace(value)
		switch key {
		case runtimePolicyCooldownSeconds:
			policy.CooldownSeconds = parseRuntimePolicyInt(value)
		case runtimePolicyRateLimitIPPerHour:
			policy.RateLimitIPPerHour = parseRuntimePolicyInt(value)
		case runtimePolicyRateLimitAddrPerDay:
			policy.RateLimitAddrPerDay = parseRuntimePolicyInt(value)
		case runtimePolicyDailyBudgetWei:
			policy.DailyBudgetWei = parseRuntimePolicyBig(value)
		default:
			if strings.HasPrefix(key, runtimePolicyTokenBudgetPrefix) {
				tokenID := strings.TrimPrefix(key, runtimePolicyTokenBudgetPrefix)
				if tokenID != "" && tokenID == strings.TrimSpace(tokenID) {
					if parsed := parseRuntimePolicyBig(value); parsed != nil {
						policy.TokenDailyBudgetWei[tokenID] = parsed
					}
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return domain.RuntimePolicy{}, err
	}
	if len(policy.TokenDailyBudgetWei) == 0 {
		policy.TokenDailyBudgetWei = nil
	}
	return policy, nil
}

// SetRuntimePolicy atomically replaces persisted runtime policy overrides.
// Invalid negative values are rejected at the persistence boundary as a final
// defense even when callers normally validate through the admin/domain layer.
func (s *Store) SetRuntimePolicy(ctx context.Context, policy domain.RuntimePolicy) error {
	if s == nil || s.db == nil {
		return errors.New("runtime policy requires sqlite store")
	}
	if ctx == nil {
		return errors.New("runtime policy requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateRuntimePolicyForPersistence(policy); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin runtime policy update: %w", err)
	}
	defer tx.Rollback()
	if err := replaceRuntimePolicyTx(ctx, tx, policy); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit runtime policy update: %w", err)
	}
	return nil
}

func replaceRuntimePolicyTx(ctx context.Context, tx *sql.Tx, policy domain.RuntimePolicy) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM runtime_policy`); err != nil {
		return fmt.Errorf("clear runtime policy: %w", err)
	}
	now := formatTime(time.Now().UTC())
	insert := func(key, value string) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO runtime_policy (key, value, updated_at) VALUES (?, ?, ?)`, key, value, now)
		return err
	}
	if policy.CooldownSeconds > 0 {
		if err := insert(runtimePolicyCooldownSeconds, fmt.Sprintf("%d", policy.CooldownSeconds)); err != nil {
			return fmt.Errorf("set runtime cooldown: %w", err)
		}
	}
	if policy.RateLimitIPPerHour > 0 {
		if err := insert(runtimePolicyRateLimitIPPerHour, fmt.Sprintf("%d", policy.RateLimitIPPerHour)); err != nil {
			return fmt.Errorf("set runtime ip limit: %w", err)
		}
	}
	if policy.RateLimitAddrPerDay > 0 {
		if err := insert(runtimePolicyRateLimitAddrPerDay, fmt.Sprintf("%d", policy.RateLimitAddrPerDay)); err != nil {
			return fmt.Errorf("set runtime addr limit: %w", err)
		}
	}
	if policy.DailyBudgetWei != nil {
		if err := insert(runtimePolicyDailyBudgetWei, policy.DailyBudgetWei.String()); err != nil {
			return fmt.Errorf("set runtime daily budget: %w", err)
		}
	}
	for tokenID, budget := range policy.TokenDailyBudgetWei {
		if budget == nil {
			continue
		}
		if err := insert(runtimePolicyTokenBudgetPrefix+tokenID, budget.String()); err != nil {
			return fmt.Errorf("set runtime token budget: %w", err)
		}
	}
	return nil
}

// ClearRuntimePolicy removes all runtime overrides so env/default config takes effect.
func (s *Store) ClearRuntimePolicy(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("runtime policy requires sqlite store")
	}
	if ctx == nil {
		return errors.New("runtime policy requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM runtime_policy`)
	if err != nil {
		return fmt.Errorf("clear runtime policy: %w", err)
	}
	return nil
}

func validateRuntimePolicyForPersistence(policy domain.RuntimePolicy) error {
	if policy.CooldownSeconds > domain.MaxCooldownSeconds {
		return fmt.Errorf("invalid runtime policy: cooldown exceeds duration range")
	}
	if policy.CooldownSeconds < 0 || policy.RateLimitIPPerHour < 0 || policy.RateLimitAddrPerDay < 0 {
		return fmt.Errorf("invalid runtime policy: integer overrides must be non-negative")
	}
	if policy.DailyBudgetWei != nil && policy.DailyBudgetWei.Sign() < 0 {
		return fmt.Errorf("invalid runtime policy: daily budget must be non-negative")
	}
	for tokenID, budget := range policy.TokenDailyBudgetWei {
		if tokenID == "" || tokenID != strings.TrimSpace(tokenID) {
			return fmt.Errorf("invalid runtime policy: canonical token budget id is required")
		}
		if budget != nil && budget.Sign() < 0 {
			return fmt.Errorf("invalid runtime policy: token budget must be non-negative")
		}
	}
	return nil
}

func parseRuntimePolicyInt(raw string) int {
	v, ok := new(big.Int).SetString(strings.TrimSpace(raw), 10)
	if !ok || !v.IsInt64() || v.Sign() <= 0 {
		return 0
	}
	maxInt := int64(^uint(0) >> 1)
	if v.Int64() > maxInt {
		return 0
	}
	return int(v.Int64())
}

func parseRuntimePolicyBig(raw string) *big.Int {
	v, ok := new(big.Int).SetString(strings.TrimSpace(raw), 10)
	if !ok || v.Sign() < 0 {
		return nil
	}
	return v
}

// validateCampaignWriteSchedule1034 prevents creating or editing an enabled
// campaign whose activation window is already invalid. Disabled campaigns may
// retain historical expiration dates, but never an inverted schedule.
func validateCampaignWriteSchedule1034(c domain.Campaign) error {
	if c.StartsAt != nil && c.EndsAt != nil && !c.StartsAt.Before(*c.EndsAt) {
		return errors.New("invalid campaign schedule")
	}
	if c.Enabled && c.EndsAt != nil && !time.Now().Before(*c.EndsAt) {
		return errors.New("cannot enable expired campaign")
	}
	return nil
}

// CreateCampaign inserts or replaces no existing campaign; ids are stable and unique.
func (s *Store) CreateCampaign(ctx context.Context, campaign domain.Campaign) (domain.Campaign, error) {
	if s == nil || s.db == nil {
		return domain.Campaign{}, errors.New("campaign creation requires sqlite store")
	}
	if ctx == nil {
		return domain.Campaign{}, errors.New("campaign creation requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}

	if campaign.ID == "" || campaign.ID != strings.TrimSpace(campaign.ID) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign identifier")
	}
	if campaign.TokenID != strings.TrimSpace(campaign.TokenID) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign token identifier")
	}
	campaign.Name = strings.TrimSpace(campaign.Name)
	if campaign.ID == "" || campaign.Name == "" || !domain.IsValidCampaignScope(campaign.Scope) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign")
	}
	now := time.Now().UTC()
	if campaign.CreatedAt.IsZero() {
		campaign.CreatedAt = now
	}
	if err := validateCampaignWriteSchedule1034(campaign); err != nil {
		return domain.Campaign{}, err
	}
	if campaign.UpdatedAt.IsZero() {
		campaign.UpdatedAt = campaign.CreatedAt
	}
	budget := ""
	if campaign.BudgetWei != nil {
		if campaign.BudgetWei.Sign() < 0 {
			return domain.Campaign{}, fmt.Errorf("invalid campaign budget")
		}
		budget = campaign.BudgetWei.String()
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Campaign{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `
		INSERT INTO campaigns (id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
		WHERE (? = 0 OR NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain'))) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 0)) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND token_type = 'erc20')) AND (? = 0 OR ? IN ('', 'native') OR EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 1 AND token_type = 'native'))
	`, campaign.ID, campaign.Name, campaign.TokenID, string(campaign.Scope), budget, boolInt(campaign.Enabled), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), tokenAddressHex(campaign.OwnerAddress), formatTime(campaign.CreatedAt), formatTime(campaign.UpdatedAt), boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, campaign.TokenID)
	if err != nil {
		return domain.Campaign{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.Campaign{}, err
	}
	if n != 1 {
		return domain.Campaign{}, ErrAuthorityRevalidationRequired
	}
	// Iter1827: close the gap between pre-write schedule validation and
	// commit. The check must run while the transaction is still active.
	if err := validateCampaignWriteSchedule1034(campaign); err != nil {
		return domain.Campaign{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Campaign{}, err
	}
	return campaign, nil
}

// CreateCampaignWithAudit atomically creates an admin campaign and its audit record.
func (s *Store) CreateCampaignWithAudit(ctx context.Context, campaign domain.Campaign, actor string) (domain.Campaign, error) {
	// An audited mutation without an operator identity cannot be attributed.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, errors.New("campaign audit actor required")
	}
	if ctx == nil {
		return domain.Campaign{}, errors.New("campaign audit context required")
	}
	if s == nil || s.db == nil {
		return domain.Campaign{}, errors.New("campaign audit store unavailable")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}

	if campaign.ID == "" || campaign.ID != strings.TrimSpace(campaign.ID) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign identifier")
	}
	if campaign.TokenID != strings.TrimSpace(campaign.TokenID) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign token identifier")
	}
	campaign.Name = strings.TrimSpace(campaign.Name)
	if campaign.ID == "" || campaign.Name == "" || !domain.IsValidCampaignScope(campaign.Scope) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign")
	}
	if campaign.BudgetWei != nil && campaign.BudgetWei.Sign() < 0 {
		return domain.Campaign{}, fmt.Errorf("invalid campaign budget")
	}
	// Iter1402: operator-audited campaign creation uses server chronology.
	// Schedule fields remain caller-controlled and independently validated;
	// audit creation/update timestamps are never taken from a request body.
	now := time.Now().UTC()
	campaign.CreatedAt = now
	campaign.UpdatedAt = now
	if err := validateCampaignWriteSchedule1034(campaign); err != nil {
		return domain.Campaign{}, err
	}
	budget := ""
	if campaign.BudgetWei != nil {
		budget = campaign.BudgetWei.String()
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Campaign{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,budget_wei,enabled,starts_at,ends_at,owner_address,created_at,updated_at)
 SELECT ?,?,?,?,?,?,?,?,?,?,? WHERE (? = 0 OR NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain','verified_role_onchain'))) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 0)) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND token_type = 'erc20')) AND (? = 0 OR ? IN ('', 'native') OR EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 1 AND token_type = 'native'))`, campaign.ID, campaign.Name, campaign.TokenID, string(campaign.Scope), budget, boolInt(campaign.Enabled), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), tokenAddressHex(campaign.OwnerAddress), formatTime(campaign.CreatedAt), formatTime(campaign.UpdatedAt), boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, campaign.TokenID)
	if err != nil {
		return domain.Campaign{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.Campaign{}, err
	}
	if n != 1 {
		return domain.Campaign{}, ErrAuthorityRevalidationRequired
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action,actor,target,detail,created_at) VALUES (?,?,?,?,?)`, "campaign_create", actor, campaign.ID, "", formatTime(now))
	if err != nil {
		return domain.Campaign{}, err
	}
	if err = ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	// Iter1826: do not use julianday() for enabled-campaign expiry. Recheck
	// the nanosecond-precise deadline while the write transaction is held.
	if err := validateCampaignWriteSchedule1034(campaign); err != nil {
		return domain.Campaign{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.Campaign{}, err
	}
	return campaign, nil
}

// UpdateCampaignWithAudit atomically updates an admin campaign and its audit record.
// validateCampaignBudgetReduction3654 prevents an administrative edit from
// setting a finite campaign budget below already committed accounting usage.
// This check runs inside the same SQLite write transaction as the update.
func validateCampaignAdminAccounting3655(ctx context.Context, tx *sql.Tx, campaignID, tokenID string, proposed *big.Int) error {
	var storedToken string
	if err := tx.QueryRowContext(ctx, `SELECT token_id FROM campaigns WHERE id = ?`, campaignID).Scan(&storedToken); err != nil {
		return err
	}
	if storedToken != tokenID {
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM requests WHERE campaign_id = ?)`, campaignID).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("campaign token cannot change after claim activity")
		}
	}
	if proposed == nil || proposed.Sign() == 0 {
		return nil
	} // unlimited budget
	statuses := []domain.ClaimStatus{
		domain.ClaimStatusReceived, domain.ClaimStatusValidated,
		domain.ClaimStatusQueued, domain.ClaimStatusSending,
		domain.ClaimStatusSent, domain.ClaimStatusConfirmed,
		domain.ClaimStatusPaused,
	}
	used, err := claimAmountWeiForCampaign(ctx, tx, campaignID, statuses)
	if err != nil {
		return fmt.Errorf("campaign budget accounting: %w", err)
	}
	if used.Cmp(proposed) > 0 {
		return fmt.Errorf("campaign budget below existing usage")
	}
	return nil
}

func (s *Store) UpdateCampaignWithAudit(ctx context.Context, campaign domain.Campaign, actor string) (domain.Campaign, error) {
	return s.updateCampaignAuditKey4402(ctx, campaign, actor, "")
}

// UpdateCampaignKey4402 binds a request key to the exact persisted campaign policy.
func (s *Store) UpdateCampaignKey4402(ctx context.Context, campaign domain.Campaign, actor, key string) (domain.Campaign, error) {
	if !validAdminTokenKey4463(key) {
		return domain.Campaign{}, errors.New("invalid campaign update key")
	}
	return s.updateCampaignAuditKey4402(ctx, campaign, actor, key)
}

func (s *Store) updateCampaignAuditKey4402(ctx context.Context, campaign domain.Campaign, actor, key string) (domain.Campaign, error) {
	// An audited mutation without an operator identity cannot be attributed.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, errors.New("campaign audit actor required")
	}
	if ctx == nil {
		return domain.Campaign{}, errors.New("campaign audit context required")
	}
	if s == nil || s.db == nil {
		return domain.Campaign{}, errors.New("campaign audit store unavailable")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}

	if campaign.ID == "" || campaign.ID != strings.TrimSpace(campaign.ID) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign identifier")
	}
	if campaign.TokenID != strings.TrimSpace(campaign.TokenID) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign token identifier")
	}
	campaign.Name = strings.TrimSpace(campaign.Name)
	if campaign.ID == "" || campaign.Name == "" || !domain.IsValidCampaignScope(campaign.Scope) || campaign.CreatedAt.IsZero() {
		return domain.Campaign{}, fmt.Errorf("invalid campaign")
	}
	if campaign.BudgetWei != nil && campaign.BudgetWei.Sign() < 0 {
		return domain.Campaign{}, fmt.Errorf("invalid campaign budget")
	}
	if err := validateCampaignWriteSchedule1034(campaign); err != nil {
		return domain.Campaign{}, err
	}
	// Iter1405: audit chronology is server-owned, even if an admin supplies
	// a nonzero UpdatedAt. Creation metadata remains immutable in SQL.
	campaign.UpdatedAt = time.Now().UTC()
	budget := ""
	if campaign.BudgetWei != nil {
		budget = campaign.BudgetWei.String()
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Campaign{}, err
	}
	defer tx.Rollback()
	if key != "" {
		var oldID, oldActor, oldHash, oldTimestamp, oldSnapshot string
		e := tx.QueryRowContext(ctx, `SELECT campaign_id,actor,request_hash,created_at,campaign_snapshot_sha256 FROM admin_campaign_mutation_results WHERE operation='update' AND request_key=?`, key).Scan(&oldID, &oldActor, &oldHash, &oldTimestamp, &oldSnapshot)
		if e == nil {
			if oldID != campaign.ID || oldActor != actor || oldHash != campaignUpdateFingerprint4402(campaign) {
				return domain.Campaign{}, ErrCampaignMutationKeyConflict4399
			}
			persisted, e := scanCampaign(tx.QueryRowContext(ctx, `SELECT id,name,token_id,scope,budget_wei,enabled,starts_at,ends_at,owner_address,created_at,updated_at FROM campaigns WHERE id=?`, campaign.ID))
			if e != nil {
				return domain.Campaign{}, e
			}
			if campaignUpdateFingerprint4402(persisted) != oldHash || formatTime(persisted.UpdatedAt) != oldTimestamp {
				return domain.Campaign{}, ErrCampaignUpdateReplayStale4427
			}
			// Check that the originally committed update was actually audited.
			auditOK, auditErr := adminReceiptAuditAt5922(ctx, tx, "campaign_update", actor, campaign.ID, "", oldTimestamp)
			if auditErr != nil {
				return domain.Campaign{}, auditErr
			}
			if !auditOK {
				return domain.Campaign{}, ErrCampaignUpdateReplayStale4427
			}
			// Legacy receipts lack the full post-update digest. Never backfill
			// historical evidence from the current row on a replay.
			if oldSnapshot != "" {
				snapshot, err := campaignRowSnapshot5972(ctx, tx, campaign.ID)
				if err != nil {
					return domain.Campaign{}, err
				}
				if snapshot != oldSnapshot {
					return domain.Campaign{}, ErrCampaignUpdateReplayStale4427
				}
			}
			return persisted, nil
		}
		if !errors.Is(e, sql.ErrNoRows) {
			return domain.Campaign{}, e
		}
	}
	// Iter4511: an administrative edit must not reuse or regress the persisted version.
	var previousVersion string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, campaign.ID).Scan(&previousVersion); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Campaign{}, ErrNotFound
		}
		return domain.Campaign{}, err
	}
	previous, err := parseTime(previousVersion)
	if err != nil {
		return domain.Campaign{}, err
	}
	if !campaign.UpdatedAt.After(previous) {
		campaign.UpdatedAt = previous.Add(time.Nanosecond)
	}
	if err := validateCampaignAdminAccounting3655(ctx, tx, campaign.ID, campaign.TokenID, campaign.BudgetWei); err != nil {
		return domain.Campaign{}, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET name=?,token_id=?,scope=?,budget_wei=?,enabled=?,starts_at=?,ends_at=?,owner_address=?,updated_at=?
 WHERE id=? AND (? = 0 OR (NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain','verified_role_onchain')) AND NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = campaigns.token_id AND status = 'approved' AND reason IN ('verified_owner_onchain','verified_role_onchain')))) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 0)) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND token_type = 'erc20')) AND (? = 0 OR ? IN ('', 'native') OR EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 1 AND token_type = 'native'))`, campaign.Name, campaign.TokenID, string(campaign.Scope), budget, boolInt(campaign.Enabled), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), tokenAddressHex(campaign.OwnerAddress), formatTime(campaign.UpdatedAt), campaign.ID, boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, campaign.TokenID)
	if err != nil {
		return domain.Campaign{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.Campaign{}, err
	}
	if n != 1 {
		return domain.Campaign{}, ErrNotFound
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action,actor,target,detail,created_at) VALUES (?,?,?,?,?)`, "campaign_update", actor, campaign.ID, "", formatTime(campaign.UpdatedAt))
	if err != nil {
		return domain.Campaign{}, err
	}
	// Capture the exact row modified by this transaction. A post-commit
	// GetCampaign can observe a concurrent update or fail after a successful
	// commit when the caller context is canceled.
	persisted, err := scanCampaign(tx.QueryRowContext(ctx, `SELECT id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at FROM campaigns WHERE id = ?`, campaign.ID))
	if err != nil {
		return domain.Campaign{}, err
	}
	if key != "" {
		snapshot, snapshotErr := campaignRowSnapshot5972(ctx, tx, campaign.ID)
		if snapshotErr != nil {
			return domain.Campaign{}, snapshotErr
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO admin_campaign_mutation_results(operation,request_key,campaign_id,actor,created_at,request_hash,campaign_snapshot_sha256) VALUES('update',?,?,?,?,?,?)`, key, campaign.ID, actor, formatTime(campaign.UpdatedAt), campaignUpdateFingerprint4402(persisted), snapshot); err != nil {
			return domain.Campaign{}, err
		}
	}
	if err = ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	// Iter1826: do not use julianday() for enabled-campaign expiry. Recheck
	// the nanosecond-precise deadline while the write transaction is held.
	if err := validateCampaignWriteSchedule1034(campaign); err != nil {
		return domain.Campaign{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.Campaign{}, err
	}
	return persisted, nil
}

// UpdateCampaign replaces mutable campaign fields while preserving caller-provided
// creation metadata. It is used by the admin plane for audited campaign edits.
func (s *Store) UpdateCampaign(ctx context.Context, campaign domain.Campaign) (domain.Campaign, error) {
	if s == nil || s.db == nil {
		return domain.Campaign{}, errors.New("campaign update requires sqlite store")
	}
	if ctx == nil {
		return domain.Campaign{}, errors.New("campaign update requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}

	if campaign.ID == "" || campaign.ID != strings.TrimSpace(campaign.ID) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign identifier")
	}
	if campaign.TokenID != strings.TrimSpace(campaign.TokenID) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign token identifier")
	}
	campaign.Name = strings.TrimSpace(campaign.Name)
	if campaign.ID == "" || campaign.Name == "" || !domain.IsValidCampaignScope(campaign.Scope) {
		return domain.Campaign{}, fmt.Errorf("invalid campaign")
	}
	if campaign.CreatedAt.IsZero() {
		return domain.Campaign{}, fmt.Errorf("invalid campaign created_at")
	}
	if err := validateCampaignWriteSchedule1034(campaign); err != nil {
		return domain.Campaign{}, err
	}
	// Iter3705: admin mutation chronology is server-owned on both update
	// paths. A caller-supplied timestamp must not backdate or future-date
	// an edit relative to its persisted administrative state.
	campaign.UpdatedAt = time.Now().UTC()
	budget := ""
	if campaign.BudgetWei != nil {
		if campaign.BudgetWei.Sign() < 0 {
			return domain.Campaign{}, fmt.Errorf("invalid campaign budget")
		}
		budget = campaign.BudgetWei.String()
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Campaign{}, fmt.Errorf("begin campaign update: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck
	// Iter4877: the direct campaign writer must use the same persisted-version
	// fence as audited updates and disables. Read inside this transaction so a
	// failed parse cannot partially publish an update or advance its version.
	var priorVersion string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id = ?`, campaign.ID).Scan(&priorVersion); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Campaign{}, ErrNotFound
		}
		return domain.Campaign{}, err
	}
	previous, err := parseTime(priorVersion)
	if err != nil {
		return domain.Campaign{}, fmt.Errorf("invalid persisted campaign version: %w", err)
	}
	if !campaign.UpdatedAt.After(previous) {
		campaign.UpdatedAt = previous.Add(time.Nanosecond)
	}
	if err := validateCampaignAdminAccounting3655(ctx, tx, campaign.ID, campaign.TokenID, campaign.BudgetWei); err != nil {
		return domain.Campaign{}, err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE campaigns
		SET name = ?, token_id = ?, scope = ?, budget_wei = ?, enabled = ?, starts_at = ?, ends_at = ?, owner_address = ?, updated_at = ?
		WHERE id = ? AND (? = 0 OR (NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain')) AND NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = campaigns.token_id AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain')))) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 0)) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND token_type = 'erc20')) AND (? = 0 OR ? IN ('', 'native') OR EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 1 AND token_type = 'native'))
	`, campaign.Name, campaign.TokenID, string(campaign.Scope), budget, boolInt(campaign.Enabled), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), tokenAddressHex(campaign.OwnerAddress), formatTime(campaign.UpdatedAt), campaign.ID, boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, boolInt(campaign.Enabled), campaign.TokenID, campaign.TokenID)
	if err != nil {
		return domain.Campaign{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.Campaign{}, fmt.Errorf("campaign update affected rows: %w", err)
	}
	if n != 1 {
		if campaign.Enabled {
			var blocked bool
			checkErr := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain'))`, campaign.TokenID).Scan(&blocked)
			if checkErr != nil {
				return domain.Campaign{}, checkErr
			}
			if blocked {
				return domain.Campaign{}, ErrAuthorityRevalidationRequired
			}
		}
		return domain.Campaign{}, ErrNotFound
	}
	// Capture the row before commit so concurrent writers cannot replace the response.
	updated, err := scanCampaign(tx.QueryRowContext(ctx, `SELECT id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at FROM campaigns WHERE id = ?`, campaign.ID))
	if err != nil {
		return domain.Campaign{}, fmt.Errorf("read updated campaign: %w", err)
	}
	// Iter1826: fail closed if the activation deadline elapsed during this transaction.
	if err := validateCampaignWriteSchedule1034(campaign); err != nil {
		return domain.Campaign{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Campaign{}, fmt.Errorf("commit campaign update: %w", err)
	}
	return updated, nil
}

func (s *Store) GetCampaign(ctx context.Context, id string) (domain.Campaign, error) {
	if s == nil || s.db == nil {
		return domain.Campaign{}, errors.New("campaign lookup requires sqlite store")
	}
	if ctx == nil {
		return domain.Campaign{}, errors.New("campaign lookup requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return domain.Campaign{}, errors.New("campaign id must be canonical")
	}

	row := s.db.QueryRowContext(ctx, `SELECT id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at FROM campaigns WHERE id = ?`, id)
	return scanCampaign(row)
}

func (s *Store) ListCampaigns(ctx context.Context, limit, offset int) ([]domain.Campaign, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("campaign listing requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("campaign listing requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at FROM campaigns ORDER BY unixepoch(substr(created_at, 1, 19) || CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) DESC, CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE substr(substr(created_at, instr(created_at, '.') + 1, length(created_at) - instr(created_at, '.') - CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id ASC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Campaign
	for rows.Next() {
		c, err := scanCampaign(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListCampaignsByOwner filters by owner before applying pagination.
func (s *Store) ListCampaignsByOwner(ctx context.Context, owner common.Address, limit, offset int) ([]domain.Campaign, error) {
	if owner == (common.Address{}) {
		return nil, ErrNotFound
	}
	if s == nil || s.db == nil {
		return nil, errors.New("owner campaign listing requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("owner campaign listing requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at FROM campaigns WHERE lower(owner_address) = lower(?) AND EXISTS (SELECT 1 FROM faucet_tokens WHERE faucet_tokens.id = campaigns.token_id AND lower(faucet_tokens.owner_address) = lower(?)) ORDER BY unixepoch(substr(created_at, 1, 19) || CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) DESC, CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE substr(substr(created_at, instr(created_at, '.') + 1, length(created_at) - instr(created_at, '.') - CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id ASC LIMIT ? OFFSET ?`, owner.Hex(), owner.Hex(), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.Campaign, 0)
	for rows.Next() {
		c, err := scanCampaign(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) requireLifecycleWrite1043(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("lifecycle store unavailable")
	}
	if ctx == nil {
		return errors.New("lifecycle context unavailable")
	}
	return ctx.Err()
}

func (s *Store) DisableCampaign(ctx context.Context, id string) error {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return ErrNotFound
	}
	// Under concurrent redemption a deferred WAL read transaction can lose
	// its writer upgrade (SQLITE_BUSY_SNAPSHOT). Restart the entire CAS,
	// never just the UPDATE, so a newer disable/version remains visible.
	return retryBusyLifecycle5963(ctx, func() error { return s.disableCampaignAttempt5963(ctx, id) })
}

func (s *Store) disableCampaignAttempt5963(ctx context.Context, id string) error {
	// Iter4874: Keep direct SQLite campaign revocations monotonic just like
	// fallback campaign revocations. Read and write in the same transaction;
	// malformed stored chronology fails closed instead of being overwritten.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck
	var stored string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id = ?`, id).Scan(&stored); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	previous, err := parseTime(stored)
	if err != nil {
		return fmt.Errorf("invalid persisted campaign updated_at: %w", err)
	}
	now := time.Now().UTC()
	if !now.After(previous) {
		now = previous.Add(time.Nanosecond)
	}
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled = 0, updated_at = ? WHERE id = ? AND updated_at = ?`, formatTime(now), id, stored)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite affected rows: %w", err)
	}
	if n != 1 {
		return errors.New("campaign disable version conflict")
	}
	return tx.Commit()
}

// SetCampaignEnabled updates only the enabled flag. It is used by the
// admin service as a best-effort rollback primitive if durable audit writing
// fails after a disable operation.
func (s *Store) SetCampaignEnabled(ctx context.Context, id string, enabled bool) error {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return ErrNotFound
	}
	// Iter1824: The rollback activation path must validate the stored schedule
	// against the persisted window. julianday() rounds nanoseconds and can
	// misclassify a one-nanosecond valid interval. This is a compare-and-swap
	// over the schedule fields, NOT a transaction-wide time lock: concurrent
	// changes to those fields cannot silently bypass the validation.
	var starts, ends sql.NullString
	if enabled {
		err := s.db.QueryRowContext(ctx, `SELECT starts_at, ends_at FROM campaigns WHERE id = ?`, id).Scan(&starts, &ends)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var begin, finish *time.Time
		if starts.Valid {
			t, err := parseTime(starts.String)
			if err != nil {
				return err
			}
			begin = &t
		}
		if ends.Valid {
			t, err := parseTime(ends.String)
			if err != nil {
				return err
			}
			finish = &t
		}
		if err := validateCampaignWriteSchedule1034(domain.Campaign{Enabled: true, StartsAt: begin, EndsAt: finish}); err != nil {
			return err
		}
	}
	// Compare schedule columns against the snapshot: a concurrent edit cannot
	// silently change the window between the Go validation and this UPDATE.
	query := `UPDATE campaigns SET enabled = ?, updated_at = ? WHERE id = ? AND (? = 0 OR ((starts_at IS ? OR starts_at = ?) AND (ends_at IS ? OR ends_at = ?))) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = campaigns.token_id AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain'))) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM faucet_tokens WHERE id = campaigns.token_id AND enabled = 0)) AND (? = 0 OR NOT EXISTS (SELECT 1 FROM faucet_tokens WHERE id = campaigns.token_id AND token_type = 'erc20')) AND (? = 0 OR campaigns.token_id IN ('', 'native') OR EXISTS (SELECT 1 FROM faucet_tokens WHERE id = campaigns.token_id AND enabled = 1 AND token_type = 'native'))`
	var startValue, endValue interface{}
	if starts.Valid {
		startValue = starts.String
	}
	if ends.Valid {
		endValue = ends.String
	}
	res, err := s.db.ExecContext(ctx, query, boolInt(enabled), formatTime(time.Now().UTC()), id, boolInt(enabled), startValue, startValue, endValue, endValue, boolInt(enabled), boolInt(enabled), boolInt(enabled), boolInt(enabled))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("SetCampaignEnabled rows affected: %w", err)
	}
	if n == 0 {
		if enabled {
			campaign, lookupErr := s.GetCampaign(ctx, id)
			if lookupErr == nil {
				blocked, checkErr := s.autoApprovedTokenActivationBlocked(ctx, campaign.TokenID)
				if checkErr != nil {
					return checkErr
				}
				if blocked {
					return ErrAuthorityRevalidationRequired
				}
			} else if !errors.Is(lookupErr, ErrNotFound) {
				return lookupErr
			}
		}
		return ErrNotFound
	}
	return nil
}

// DeleteCampaign removes a campaign that has no dependent rows. It is intended
// for admin rollback after an audit failure immediately following creation.
func (s *Store) DeleteCampaign(ctx context.Context, id string) error {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return ErrNotFound
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM campaigns WHERE id = ?
        AND NOT EXISTS (SELECT 1 FROM admin_audit_logs WHERE target = campaigns.id)
        -- Iter4636: invitation-create audits store the campaign in detail,
        -- while target identifies the invitation; preserve orphaned audit history.
        AND NOT EXISTS (SELECT 1 FROM admin_audit_logs WHERE action = 'invitation_create' AND detail = campaigns.id)
        AND NOT EXISTS (SELECT 1 FROM admin_campaign_mutation_results WHERE campaign_id = campaigns.id)
        AND NOT EXISTS (SELECT 1 FROM admin_allowlist_request_results WHERE campaign_id = campaigns.id)
        -- Iter4635: a keyed invitation replay may outlive its invitation row;
        -- preserve the campaign referenced by that durable replay receipt.
        AND NOT EXISTS (SELECT 1 FROM admin_invitation_request_results
            WHERE json_valid(result_json) = 1
              AND json_extract(result_json, '$.CampaignID') = campaigns.id)
        -- Iter4630: compensation cannot erase a campaign with durable dependent state.
        -- Keep the checks in the DELETE to close the concurrent writer window.
        AND NOT EXISTS (SELECT 1 FROM invitation_codes WHERE campaign_id = campaigns.id)
        AND NOT EXISTS (SELECT 1 FROM campaign_allowlist WHERE campaign_id = campaigns.id)
        AND NOT EXISTS (SELECT 1 FROM requests WHERE campaign_id = campaigns.id)`, strings.TrimSpace(id))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite affected rows: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CreateInvitationCode(ctx context.Context, code domain.InvitationCode) (domain.InvitationCode, error) {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return domain.InvitationCode{}, err
	}
	if code.Code == "" || code.CampaignID == "" || code.Code != strings.TrimSpace(code.Code) || code.CampaignID != strings.TrimSpace(code.CampaignID) || code.MaxUses < 0 || code.Uses < 0 || (code.MaxUses > 0 && code.Uses > code.MaxUses) {
		return domain.InvitationCode{}, fmt.Errorf("invalid invitation code")
	}
	if _, err := s.GetCampaign(ctx, code.CampaignID); err != nil {
		return domain.InvitationCode{}, err
	}
	now := time.Now().UTC()
	if code.CreatedAt.IsZero() {
		code.CreatedAt = now
	}
	if code.UpdatedAt.IsZero() {
		code.UpdatedAt = code.CreatedAt
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO invitation_codes (code, campaign_id, max_uses, uses, enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, code.Code, code.CampaignID, code.MaxUses, code.Uses, boolInt(code.Enabled), formatTime(code.CreatedAt), formatTime(code.UpdatedAt))
	if err != nil {
		return domain.InvitationCode{}, err
	}
	return code, nil
}

func (s *Store) GetInvitationCode(ctx context.Context, code string) (domain.InvitationCode, error) {
	if code == "" || code != strings.TrimSpace(code) {
		return domain.InvitationCode{}, ErrNotFound
	}
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return domain.InvitationCode{}, err
	}
	row := s.db.QueryRowContext(ctx, `SELECT code, campaign_id, max_uses, uses, enabled, created_at, updated_at FROM invitation_codes WHERE code = ?`, code)
	return scanInvitationCode(row)
}

func (s *Store) ConsumeInvitationCode(ctx context.Context, code string) error {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return err
	}
	if code == "" || code != strings.TrimSpace(code) {
		return ErrNotFound
	}
	// Every retry repeats the single conditional statement; it must not
	// perform a read-then-write reservation which could redeem after disable.
	return retryBusyLifecycle5963(ctx, func() error { return s.consumeInvitationAttempt5963(ctx, code) })
}

func (s *Store) consumeInvitationAttempt5963(ctx context.Context, code string) error {
	// Iter1785: a malformed SQLite counter must never be coerced by arithmetic,
	// and unlimited invitation codes must not overflow int64 after repeated use.
	// Keep the guard in the atomic UPDATE so separate processes cannot race it.
	res, err := s.db.ExecContext(ctx, `UPDATE invitation_codes SET uses = uses + 1, updated_at = ?
		WHERE code = ? AND enabled = 1
		  AND typeof(uses) = 'integer' AND uses >= 0 AND uses < ?
		  AND typeof(max_uses) = 'integer' AND max_uses >= 0
		  AND typeof(enabled) = 'integer' AND enabled = 1
		  AND typeof(code) = 'text' AND typeof(campaign_id) = 'text'
		  AND typeof(created_at) = 'text' AND typeof(updated_at) = 'text'
		  AND (max_uses = 0 OR uses < max_uses)
		  AND EXISTS (SELECT 1 FROM campaigns WHERE campaigns.id = invitation_codes.campaign_id AND campaigns.enabled = 1)`, formatTime(time.Now().UTC()), code, int64(math.MaxInt64))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite affected rows: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteInvitationCode removes an invitation created by an admin operation that
// could not be durably audited.
func (s *Store) DeleteInvitationCode(ctx context.Context, code string) error {
	if code == "" || code != strings.TrimSpace(code) {
		return ErrNotFound
	}
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return err
	}
	// Iter4606: administrative rollback must fail closed on corrupted counters.
	// SQLite's numeric affinity can otherwise treat a coerced zero as unused.
	res, err := s.db.ExecContext(ctx, `DELETE FROM invitation_codes
		WHERE code = ? AND typeof(uses) = 'integer' AND uses = 0
		  AND typeof(max_uses) = 'integer' AND max_uses >= 0
		  AND typeof(enabled) = 'integer' AND enabled IN (0, 1)
		  AND typeof(campaign_id) = 'text' AND typeof(created_at) = 'text'
		  AND typeof(updated_at) = 'text'
		  AND NOT EXISTS (SELECT 1 FROM requests WHERE invitation_code = invitation_codes.code)
          AND NOT EXISTS (SELECT 1 FROM admin_audit_logs WHERE target = invitation_codes.code)
          AND NOT EXISTS (SELECT 1 FROM admin_invitation_request_results WHERE json_valid(result_json) = 1 AND json_extract(result_json, '$.Code') = invitation_codes.code)`, code)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite affected rows: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) AddCampaignAllowlistEntry(ctx context.Context, entry domain.CampaignAllowlistEntry) error {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return err
	}
	if entry.CampaignID == "" || entry.CampaignID != strings.TrimSpace(entry.CampaignID) || entry.Address == (common.Address{}) {
		return fmt.Errorf("invalid allowlist entry")
	}
	if _, err := s.GetCampaign(ctx, entry.CampaignID); err != nil {
		return err
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO campaign_allowlist (campaign_id, address, note, created_at) VALUES (?, ?, ?, ?)`, entry.CampaignID, entry.Address.Hex(), strings.TrimSpace(entry.Note), formatTime(entry.CreatedAt))
	return err
}

func (s *Store) IsAddressAllowlisted(ctx context.Context, campaignID string, address common.Address) (bool, error) {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return false, err
	}
	if campaignID == "" || campaignID != strings.TrimSpace(campaignID) {
		return false, fmt.Errorf("campaign id must be canonical")
	}
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_allowlist WHERE campaign_id = ? AND address = ?`, campaignID, address.Hex()).Scan(&count)
	return count > 0, err
}

// RemoveCampaignAllowlistEntry removes one allowlist entry for admin rollback.
func (s *Store) RemoveCampaignAllowlistEntry(ctx context.Context, campaignID string, address common.Address) error {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return err
	}
	if campaignID == "" || campaignID != strings.TrimSpace(campaignID) {
		return fmt.Errorf("campaign id must be canonical")
	}
	// Iter4613: this is a compensation-only API. A keyed replay receipt
	// identifies the exact entry; a campaign-level audit has no address field,
	// so conservatively preserve entries whenever such an audit exists.
	res, err := s.db.ExecContext(ctx, `DELETE FROM campaign_allowlist
		WHERE campaign_id = ? AND address = ?
		  AND NOT EXISTS (SELECT 1 FROM admin_allowlist_request_results
		    WHERE campaign_id = campaign_allowlist.campaign_id AND address = campaign_allowlist.address)
		  AND NOT EXISTS (SELECT 1 FROM admin_audit_logs
		    WHERE action = 'campaign_allowlist_add' AND target = campaign_allowlist.campaign_id)`, campaignID, address.Hex())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite affected rows: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// validateUsageStatuses3528 applies the same status vocabulary to usage reads
// as approval writes. Unknown or repeated statuses are not meaningful budget
// evidence; accepting them would silently produce misleading zero usage.
func validateUsageStatuses3528(statuses []domain.ClaimStatus) error {
	seen := make(map[domain.ClaimStatus]struct{}, len(statuses))
	for _, status := range statuses {
		if !domain.IsValidClaimStatus(status) {
			return fmt.Errorf("invalid usage status %q", status)
		}
		if _, ok := seen[status]; ok {
			return fmt.Errorf("duplicate usage status %q", status)
		}
		seen[status] = struct{}{}
	}
	return nil
}

// campaignUsageRows3541 validates every persisted status before applying the
// requested accounting filter. Filtering in SQL first could silently omit an
// unknown status from a campaign's budget evidence (fail-open accounting).
// Both approval and the public usage API share this exact interpretation.
func campaignUsageRows3541(ctx context.Context, q claimAmountQuerier, campaignID string, statuses []domain.ClaimStatus) (*big.Int, int, error) {
	// Iter4594: internal campaign budget readers must preserve the exact scope.
	if campaignID != strings.TrimSpace(campaignID) {
		return nil, 0, fmt.Errorf("campaign id must be canonical")
	}
	if ctx == nil {
		return nil, 0, errors.New("campaign usage requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	if q == nil {
		return nil, 0, errors.New("campaign usage requires query source")
	}
	if err := validateUsageStatuses3528(statuses); err != nil {
		return nil, 0, err
	}
	used := big.NewInt(0)
	if campaignID == "" {
		return used, 0, nil
	}
	// Iter3601: an empty accounting filter means zero selected claims, not
	// permission to ignore corrupted persisted campaign evidence. Inspect
	// every row before returning a zero total, including when no statuses
	// were requested. The writer and public reader share this guard.

	selected := make(map[domain.ClaimStatus]struct{}, len(statuses))
	for _, st := range statuses {
		selected[st] = struct{}{}
	}
	rows, err := q.QueryContext(ctx, `SELECT amount_wei, typeof(amount_wei), status, typeof(status) FROM requests WHERE campaign_id = ?`, campaignID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var raw, amountClass, statusRaw, statusClass string
		if err := rows.Scan(&raw, &amountClass, &statusRaw, &statusClass); err != nil {
			return nil, 0, err
		}
		status := domain.ClaimStatus(statusRaw)
		if statusClass != "text" || !domain.IsValidClaimStatus(status) {
			return nil, 0, fmt.Errorf("invalid persisted campaign claim status %q", statusRaw)
		}
		// Iter3545: validate every persisted amount before filtering statuses.
		// An excluded row with corrupt accounting evidence must not be hidden
		// from the shared campaign approval and usage readers.
		v, ok := new(big.Int).SetString(raw, 10)
		if !ok || v.Sign() < 0 || raw != v.String() || amountClass != "text" {
			return nil, 0, fmt.Errorf("invalid campaign amount wei: %s", raw)
		}
		if _, ok := selected[status]; !ok {
			continue
		}
		used.Add(used, v)
		count++
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return used, count, nil
}

func claimAmountWeiForCampaign(ctx context.Context, q claimAmountQuerier, campaignID string, statuses []domain.ClaimStatus) (*big.Int, error) {
	used, _, err := campaignUsageRows3541(ctx, q, campaignID, statuses)
	return used, err
}

func (s *Store) CampaignUsage(ctx context.Context, campaignID string, statuses []domain.ClaimStatus) (domain.CampaignUsage, error) {
	usage := domain.CampaignUsage{CampaignID: campaignID, UsedWei: big.NewInt(0)}
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return usage, err
	}
	if campaignID == "" || campaignID != strings.TrimSpace(campaignID) {
		return usage, fmt.Errorf("campaign id must be canonical")
	}
	used, count, err := campaignUsageRows3541(ctx, s.db, campaignID, statuses)
	if err != nil {
		return usage, err
	}
	usage.UsedWei = used
	usage.ClaimCount = int64(count)
	return usage, nil
}

type campaignScanner interface{ Scan(dest ...any) error }

func scanCampaign(scanner campaignScanner) (domain.Campaign, error) {
	var id, name, tokenID, scope, budget, ownerAddress, createdAt, updatedAt string
	var enabled int
	var startsAt, endsAt sql.NullString
	if err := scanner.Scan(&id, &name, &tokenID, &scope, &budget, &enabled, &startsAt, &endsAt, &ownerAddress, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Campaign{}, ErrNotFound
		}
		return domain.Campaign{}, err
	}
	created, err := parseTime(createdAt)
	if err != nil {
		return domain.Campaign{}, err
	}
	updated, err := parseTime(updatedAt)
	if err != nil {
		return domain.Campaign{}, err
	}
	// Iter1843: never normalize corrupt persisted lifecycle state into a
	// seemingly valid campaign. The audit/recovery consumer must inspect it.
	if created.IsZero() || updated.IsZero() || created.After(updated) ||
		(enabled != 0 && enabled != 1) {
		return domain.Campaign{}, fmt.Errorf("invalid persisted campaign lifecycle for %q", id)
	}
	var starts, ends *time.Time
	if startsAt.Valid {
		t, err := parseTime(startsAt.String)
		if err != nil {
			return domain.Campaign{}, err
		}
		starts = &t
	}
	if endsAt.Valid {
		t, err := parseTime(endsAt.String)
		if err != nil {
			return domain.Campaign{}, err
		}
		ends = &t
	}
	// Iter3552: direct campaign readers must not expose corrupted eligibility
	// or inverted campaign windows as legitimate distribution policy.
	// Disabled legacy campaigns may retain an inverted schedule for repair;
	// an enabled campaign must never expose one as an active policy.
	if !domain.IsValidCampaignScope(domain.CampaignScope(scope)) ||
		(enabled == 1 && starts != nil && ends != nil && !starts.Before(*ends)) {
		return domain.Campaign{}, fmt.Errorf("invalid persisted campaign eligibility or window for %q", id)
	}
	var b *big.Int
	if strings.TrimSpace(budget) != "" {
		v, ok := new(big.Int).SetString(budget, 10)
		// Iter3532: never expose a corrupted campaign limit as valid policy.
		// This reader must agree with the approval-time budget validation.
		if !ok || v.Sign() < 0 || budget != v.String() {
			return domain.Campaign{}, fmt.Errorf("invalid campaign budget wei: %s", budget)
		}
		b = v
	}
	campaign := domain.Campaign{ID: id, Name: name, TokenID: tokenID, Scope: domain.CampaignScope(scope), BudgetWei: b, Enabled: enabled != 0, StartsAt: starts, EndsAt: ends, CreatedAt: created, UpdatedAt: updated}
	// Iter3602: a malformed nonempty owner must not be silently normalized
	// to the zero address. Empty owner is retained for legacy campaigns.
	if ownerAddress != "" {
		if !common.IsHexAddress(ownerAddress) {
			return domain.Campaign{}, fmt.Errorf("invalid persisted campaign owner address for %q", id)
		}
		campaign.OwnerAddress = common.HexToAddress(ownerAddress)
	}
	return campaign, nil
}

func scanInvitationCode(scanner campaignScanner) (domain.InvitationCode, error) {
	var c domain.InvitationCode
	var createdAt, updatedAt string
	var enabled int
	if err := scanner.Scan(&c.Code, &c.CampaignID, &c.MaxUses, &c.Uses, &enabled, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.InvitationCode{}, ErrNotFound
		}
		return domain.InvitationCode{}, err
	}
	// Iter1790: reading an invitation must not normalize corrupt counters or
	// non-boolean enabled flags into an apparently valid domain object.
	if c.Code == "" || c.CampaignID == "" || c.MaxUses < 0 || c.Uses < 0 ||
		(c.MaxUses > 0 && c.Uses > c.MaxUses) || (enabled != 0 && enabled != 1) {
		return domain.InvitationCode{}, errors.New("invalid persisted invitation code")
	}
	created, err := parseTime(createdAt)
	if err != nil {
		return domain.InvitationCode{}, err
	}
	updated, err := parseTime(updatedAt)
	if err != nil {
		return domain.InvitationCode{}, err
	}
	// Iter3556: a zero timestamp is not valid lifecycle evidence even when
	// its chronological ordering is otherwise consistent.
	if created.IsZero() || updated.IsZero() || created.After(updated) {
		return domain.InvitationCode{}, errors.New("invalid persisted invitation chronology")
	}
	c.Enabled = enabled != 0
	c.CreatedAt = created
	c.UpdatedAt = updated
	return c, nil
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
func nullableTime(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}
	return formatTime(*t)
}

// CreateWalletChallenge stores a short-lived non-secret wallet challenge.
func (s *Store) CreateWalletChallenge(ctx context.Context, challenge domain.WalletChallenge) (domain.WalletChallenge, error) {
	if s == nil || s.db == nil || ctx == nil {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if err := ctx.Err(); err != nil {
		return domain.WalletChallenge{}, err
	}
	// Reject malformed or pre-consumed challenges at the persistence boundary.
	// Expiration against wall time is enforced by the read/consume paths;
	// historical fixtures may persist expired challenges for negative tests.
	if strings.TrimSpace(challenge.ID) == "" || challenge.ID != strings.TrimSpace(challenge.ID) || strings.TrimSpace(challenge.Nonce) == "" ||
		strings.TrimSpace(challenge.Message) == "" || challenge.Address == (common.Address{}) ||
		challenge.CreatedAt.IsZero() || challenge.ExpiresAt.IsZero() ||
		!challenge.ExpiresAt.After(challenge.CreatedAt) || challenge.ConsumedAt != nil {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if err := s.insertWalletChallenge6571(ctx, challenge); err != nil {
		return domain.WalletChallenge{}, fmt.Errorf("create wallet challenge: %w", err)
	}
	return challenge, nil
}

// walletChallengeValidAt1025 rejects malformed persisted records and challenges
// whose creation instant is in the future. The caller clock cannot override
// the server clock; both must be inside the challenge validity interval.
func walletChallengeValidAt1025(c domain.WalletChallenge, address common.Address, callerNow, serverNow time.Time) bool {
	return strings.TrimSpace(c.ID) != "" && strings.TrimSpace(c.Nonce) != "" &&
		strings.TrimSpace(c.Message) != "" && address != (common.Address{}) &&
		c.Address == address && c.ConsumedAt == nil &&
		!c.CreatedAt.IsZero() && !c.ExpiresAt.IsZero() &&
		c.ExpiresAt.After(c.CreatedAt) &&
		!callerNow.Before(c.CreatedAt) && callerNow.Before(c.ExpiresAt) &&
		!serverNow.Before(c.CreatedAt) && serverNow.Before(c.ExpiresAt)
}

// GetWalletChallenge returns an unexpired, unconsumed challenge without consuming it.
func (s *Store) GetWalletChallenge(ctx context.Context, id string, address common.Address, now time.Time) (domain.WalletChallenge, error) {
	if s == nil || s.db == nil {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if ctx == nil {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if err := ctx.Err(); err != nil {
		return domain.WalletChallenge{}, err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	var c domain.WalletChallenge
	var addressText, expiresAt, consumedAt, createdAt string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, address, nonce, message, expires_at, COALESCE(consumed_at, ''), created_at
		FROM wallet_challenges
		WHERE id = ? AND typeof(id) = 'text' AND typeof(address) = 'text' AND typeof(nonce) = 'text' AND typeof(message) = 'text' AND typeof(expires_at) = 'text' AND typeof(created_at) = 'text'
	`, id).Scan(&c.ID, &addressText, &c.Nonce, &c.Message, &expiresAt, &consumedAt, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if err != nil {
		return domain.WalletChallenge{}, err
	}
	if !common.IsHexAddress(addressText) {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	c.Address = common.HexToAddress(addressText)
	c.ExpiresAt, err = parseTime(expiresAt)
	if err != nil {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	c.CreatedAt, err = parseTime(createdAt)
	if err != nil {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if consumedAt != "" {
		t, err := parseTime(consumedAt)
		if err != nil {
			return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
		}
		c.ConsumedAt = &t
	}
	if err := ctx.Err(); err != nil {
		return domain.WalletChallenge{}, err
	}
	if !walletChallengeValidAt1025(c, address, now.UTC(), time.Now().UTC()) {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	return c, nil
}

// ConsumeWalletChallenge atomically marks an unexpired challenge as consumed.
//
// Impl26/6559: acquire the SQLite write reservation on the *first* statement
// inside the transaction.  A SELECT followed by UPDATE on a WAL snapshot can
// fail with SQLITE_BUSY_SNAPSHOT when another writer commits between them;
// busy_timeout does not make that read-to-write upgrade safe.  UPDATE RETURNING
// selects and claims the unconsumed row in one write statement.  All existing
// validity checks still run in Go BEFORE commit, and every failed check rolls
// back the tentative consumption.  No retries or proof replays are introduced.
func (s *Store) ConsumeWalletChallenge(ctx context.Context, id string, address common.Address, now time.Time) (domain.WalletChallenge, error) {
	if s == nil || s.db == nil || ctx == nil {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if err := ctx.Err(); err != nil {
		return domain.WalletChallenge{}, err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.WalletChallenge{}, err
	}
	defer tx.Rollback()

	// The SQL predicate preserves the historical TEXT evidence contract.  An
	// invalid record is never committed, even though its write is tentative.
	consumed := time.Now().UTC()
	var c domain.WalletChallenge
	var addressText, expiresAt, createdAt string
	err = tx.QueryRowContext(ctx, `
		UPDATE wallet_challenges SET consumed_at = ?
		WHERE id = ? AND consumed_at IS NULL
		  AND typeof(id) = 'text' AND typeof(address) = 'text'
		  AND typeof(nonce) = 'text' AND typeof(message) = 'text'
		  AND typeof(expires_at) = 'text' AND typeof(created_at) = 'text'
		RETURNING id, address, nonce, message, expires_at, created_at
	`, formatTime(consumed), id).Scan(&c.ID, &addressText, &c.Nonce, &c.Message, &expiresAt, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if err != nil {
		return domain.WalletChallenge{}, err
	}
	if !common.IsHexAddress(addressText) {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	c.Address = common.HexToAddress(addressText)
	c.ExpiresAt, err = parseTime(expiresAt)
	if err != nil {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	c.CreatedAt, err = parseTime(createdAt)
	if err != nil {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if !walletChallengeValidAt1025(c, address, now.UTC(), time.Now().UTC()) {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if err := ctx.Err(); err != nil {
		return domain.WalletChallenge{}, err
	}
	// The caller timestamp is not proof of validity at commit time.  A delayed
	// writer must not consume an already-expired challenge.
	if !time.Now().UTC().Before(c.ExpiresAt) {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	if err := tx.Commit(); err != nil {
		return domain.WalletChallenge{}, err
	}
	c.ConsumedAt = &consumed
	return c, nil
}

// CreateFaucetToken inserts a runtime-managed token. Config tokens with the
// same id remain authoritative in service-layer precedence, but duplicate
// dynamic ids are rejected by SQLite.
func (s *Store) CreateFaucetToken(ctx context.Context, token domain.FaucetTokenCatalogEntry) (domain.FaucetTokenCatalogEntry, error) {
	if s == nil || s.db == nil || ctx == nil {
		return domain.FaucetTokenCatalogEntry{}, errors.New("token creation requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if token.ID == "" || token.ID != strings.TrimSpace(token.ID) {
		return domain.FaucetTokenCatalogEntry{}, errors.New("invalid token creation identifier")
	}
	if token.CreatedAt.IsZero() {
		token.CreatedAt = time.Now().UTC()
	}
	if token.UpdatedAt.IsZero() {
		token.UpdatedAt = token.CreatedAt
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, strings.TrimSpace(token.ID), strings.TrimSpace(token.Symbol), strings.TrimSpace(token.Name), string(token.Type), tokenAddressHex(token.Address), token.Decimals, bigString(token.AmountWei), bigString(token.DailyBudgetWei), boolInt(token.Enabled), tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Source), strings.TrimSpace(token.Metadata), formatTime(token.CreatedAt), formatTime(token.UpdatedAt))
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	return s.GetFaucetToken(ctx, token.ID)
}

// CreateFaucetTokenWithAudit commits the catalog insertion and admin audit
// together. An audit failure cannot leave an unaudited catalog token behind.
func (s *Store) CreateFaucetTokenWithAudit(ctx context.Context, token domain.FaucetTokenCatalogEntry, actor string) (domain.FaucetTokenCatalogEntry, error) {
	// A privileged catalog mutation must have a live context and attributable operator.
	if s == nil || s.db == nil || ctx == nil {
		return domain.FaucetTokenCatalogEntry{}, errors.New("token audit requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	actor = strings.TrimSpace(actor)
	if token.ID == "" || token.ID != strings.TrimSpace(token.ID) {
		return domain.FaucetTokenCatalogEntry{}, errors.New("invalid token update identifier")
	}
	if actor == "" {
		return domain.FaucetTokenCatalogEntry{}, errors.New("token audit actor required")
	}
	// Privileged audit chronology is server-owned, regardless of caller timestamps.
	now := time.Now().UTC()
	token.CreatedAt = now
	token.UpdatedAt = now
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO faucet_tokens (id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, strings.TrimSpace(token.ID), strings.TrimSpace(token.Symbol), strings.TrimSpace(token.Name), string(token.Type), tokenAddressHex(token.Address), token.Decimals, bigString(token.AmountWei), bigString(token.DailyBudgetWei), boolInt(token.Enabled), tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Source), strings.TrimSpace(token.Metadata), formatTime(token.CreatedAt), formatTime(token.UpdatedAt))
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "token_create", actor, token.ID, "", formatTime(now))
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, fmt.Errorf("token create audit: %w", err)
	}
	persisted, err := scanFaucetToken(tx.QueryRowContext(ctx, `SELECT id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at FROM faucet_tokens WHERE id = ?`, strings.TrimSpace(token.ID)))
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	return persisted, nil
}

// autoApprovedTokenActivationBlocked checks the durable registration decision,
// not mutable token metadata. A wallet token must not become enabled based only
// on authority evidence collected during its initial registration.
func (s *Store) autoApprovedTokenActivationBlocked(ctx context.Context, id string) (bool, error) {
	var blocked bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain'))`, strings.TrimSpace(id)).Scan(&blocked)
	return blocked, err
}

// UpdateFaucetToken replaces mutable metadata for a runtime-managed token.
func (s *Store) UpdateFaucetToken(ctx context.Context, token domain.FaucetTokenCatalogEntry) (domain.FaucetTokenCatalogEntry, error) {
	if s == nil || s.db == nil || ctx == nil {
		return domain.FaucetTokenCatalogEntry{}, errors.New("token update requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if token.ID == "" || token.ID != strings.TrimSpace(token.ID) {
		return domain.FaucetTokenCatalogEntry{}, errors.New("invalid token update identifier")
	}
	if token.Enabled {
		blocked, err := s.autoApprovedTokenActivationBlocked(ctx, token.ID)
		if err != nil {
			return domain.FaucetTokenCatalogEntry{}, err
		}
		if blocked {
			return domain.FaucetTokenCatalogEntry{}, ErrAuthorityRevalidationRequired
		}
	}
	// A verified approval binds a specific contract, owner and ERC20 identity.
	// Preserve that binding even while disabled; otherwise a later activation
	// gate could accidentally authorize a different asset. The SQL predicate
	// below repeats this check atomically against concurrent modifications.
	var immutableMismatch bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(
		SELECT 1 FROM faucet_tokens t
		WHERE t.id = ? AND EXISTS (SELECT 1 FROM token_registrations r
		WHERE r.token_id = t.id AND r.status = 'approved'
		AND r.reason IN ('verified_owner_onchain', 'verified_role_onchain'))
		AND (t.token_type <> ? OR t.token_address <> ? OR t.owner_address <> ?
		OR t.symbol <> ? OR t.name <> ? OR t.decimals <> ?))`,
		strings.TrimSpace(token.ID), string(token.Type), tokenAddressHex(token.Address),
		tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Symbol),
		strings.TrimSpace(token.Name), token.Decimals).Scan(&immutableMismatch)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if immutableMismatch {
		return domain.FaucetTokenCatalogEntry{}, ErrVerifiedTokenIdentityImmutable
	}
	// Iter4808: callers may submit a stale catalog snapshot (including its
	// UpdatedAt). A direct edit must never move the persisted version backward;
	// align with the audited path, which already advances past the last version.
	var previousVersion string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id=?`, token.ID).Scan(&previousVersion); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.FaucetTokenCatalogEntry{}, ErrNotFound
		}
		return domain.FaucetTokenCatalogEntry{}, err
	}
	previous, err := parseTime(previousVersion)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	token.UpdatedAt = time.Now().UTC()
	if !token.UpdatedAt.After(previous) {
		token.UpdatedAt = previous.Add(time.Nanosecond)
	}
	res, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET symbol = ?, name = ?, token_type = ?, token_address = ?, decimals = ?, amount_wei = ?, daily_budget_wei = ?, enabled = ?, owner_address = ?, source = source, metadata = ?, updated_at = ? WHERE id = ? AND (? = 0 OR NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = faucet_tokens.id AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain'))) AND (NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = faucet_tokens.id AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain')) OR (token_type = ? AND token_address = ? AND owner_address = ? AND symbol = ? AND name = ? AND decimals = ?)) AND (? = 1 OR NOT EXISTS (SELECT 1 FROM campaigns WHERE token_id = faucet_tokens.id AND enabled = 1)) AND (NOT EXISTS (SELECT 1 FROM campaigns WHERE token_id = faucet_tokens.id AND enabled = 1) OR (token_type = ? AND token_address = ? AND owner_address = ?)) AND (? = 0 OR enabled = 1) AND updated_at = ?`, strings.TrimSpace(token.Symbol), strings.TrimSpace(token.Name), string(token.Type), tokenAddressHex(token.Address), token.Decimals, bigString(token.AmountWei), bigString(token.DailyBudgetWei), boolInt(token.Enabled), tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Metadata), formatTime(token.UpdatedAt), strings.TrimSpace(token.ID), boolInt(token.Enabled), string(token.Type), tokenAddressHex(token.Address), tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Symbol), strings.TrimSpace(token.Name), token.Decimals, boolInt(token.Enabled), string(token.Type), tokenAddressHex(token.Address), tokenAddressHex(token.OwnerAddress), boolInt(token.Enabled), previousVersion)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, fmt.Errorf("sqlite token update affected rows: %w", err)
	}
	if n == 0 {
		if current, lookupErr := s.GetFaucetToken(ctx, token.ID); lookupErr == nil {
			// Iter4812: the version read before the UPDATE is a compare-and-swap
			// guard. Another writer may have committed between that read and
			// this statement; never overwrite it with an older computed version.
			// Preserve the more specific revocation error below.
			if token.Enabled && !current.Enabled {
				return domain.FaucetTokenCatalogEntry{}, ErrAuthorityRevalidationRequired
			}
			if formatTime(current.UpdatedAt) != previousVersion {
				return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
			}
			if token.Enabled {
				blocked, checkErr := s.autoApprovedTokenActivationBlocked(ctx, token.ID)
				if checkErr != nil {
					return domain.FaucetTokenCatalogEntry{}, checkErr
				}
				if blocked {
					return domain.FaucetTokenCatalogEntry{}, ErrAuthorityRevalidationRequired
				}
			}
			// Iter4845: a suppressed UPDATE or an intervening state gate is
			// not evidence of an immutable verified identity mismatch. That
			// error is reserved for the explicit identity check above.
			return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
		} else if !errors.Is(lookupErr, ErrNotFound) {
			return domain.FaucetTokenCatalogEntry{}, lookupErr
		}
		return domain.FaucetTokenCatalogEntry{}, ErrNotFound
	}
	return s.GetFaucetToken(ctx, token.ID)
}

// tokenUpdateFingerprint6017 retains the byte-identical canonical request
// hash introduced before this cut. Source and server-owned times are excluded
// by the original update contract; legacy replay hashes remain accepted.
func tokenUpdateFingerprint6017(token domain.FaucetTokenCatalogEntry, actor string) string {
	raw, _ := json.Marshal([]string{"token_update", actor, token.ID, strings.TrimSpace(token.Symbol), strings.TrimSpace(token.Name), string(token.Type), tokenAddressHex(token.Address), fmt.Sprint(token.Decimals), bigString(token.AmountWei), bigString(token.DailyBudgetWei), fmt.Sprint(token.Enabled), tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Metadata)})
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}

// UpdateFaucetTokenWithAudit commits a token mutation and its audit entry together.
func (s *Store) UpdateFaucetTokenWithAudit(ctx context.Context, token domain.FaucetTokenCatalogEntry, actor string) (domain.FaucetTokenCatalogEntry, error) {
	return s.updateFaucetTokenWithAuditKey(ctx, token, actor, "")
}

// UpdateFaucetTokenWithAuditKey persists the request result in the same transaction
// as the catalog update and audit, allowing replay after a lost HTTP response.
func (s *Store) UpdateFaucetTokenWithAuditKey(ctx context.Context, token domain.FaucetTokenCatalogEntry, actor, requestKey string) (domain.FaucetTokenCatalogEntry, error) {
	if !validAdminTokenKey4463(requestKey) {
		return domain.FaucetTokenCatalogEntry{}, errors.New("invalid token update request key")
	}
	return s.updateFaucetTokenWithAuditKey(ctx, token, actor, requestKey)
}

func (s *Store) updateFaucetTokenWithAuditKey(ctx context.Context, token domain.FaucetTokenCatalogEntry, actor, requestKey string) (domain.FaucetTokenCatalogEntry, error) {
	// A privileged catalog mutation must have a live context and attributable operator.
	if s == nil || s.db == nil || ctx == nil {
		return domain.FaucetTokenCatalogEntry{}, errors.New("token audit requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	actor = strings.TrimSpace(actor)
	if token.ID == "" || token.ID != strings.TrimSpace(token.ID) {
		return domain.FaucetTokenCatalogEntry{}, errors.New("invalid token update identifier")
	}
	if actor == "" {
		return domain.FaucetTokenCatalogEntry{}, errors.New("token audit actor required")
	}
	if requestKey == "" && token.Enabled {
		blocked, err := s.autoApprovedTokenActivationBlocked(ctx, token.ID)
		if err != nil {
			return domain.FaucetTokenCatalogEntry{}, err
		}
		if blocked {
			return domain.FaucetTokenCatalogEntry{}, ErrAuthorityRevalidationRequired
		}
	}
	// A verified approval binds a specific contract, owner and ERC20 identity.
	// Preserve that binding even while disabled; otherwise a later activation
	// gate could accidentally authorize a different asset. The SQL predicate
	// below repeats this check atomically against concurrent modifications.
	var immutableMismatch bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(
		SELECT 1 FROM faucet_tokens t
		WHERE t.id = ? AND EXISTS (SELECT 1 FROM token_registrations r
		WHERE r.token_id = t.id AND r.status = 'approved'
		AND r.reason IN ('verified_owner_onchain', 'verified_role_onchain'))
		AND (t.token_type <> ? OR t.token_address <> ? OR t.owner_address <> ?
		OR t.symbol <> ? OR t.name <> ? OR t.decimals <> ?))`,
		strings.TrimSpace(token.ID), string(token.Type), tokenAddressHex(token.Address),
		tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Symbol),
		strings.TrimSpace(token.Name), token.Decimals).Scan(&immutableMismatch)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if immutableMismatch && requestKey == "" {
		return domain.FaucetTokenCatalogEntry{}, ErrVerifiedTokenIdentityImmutable
	}
	// The audited mutation and its audit record share a server-owned instant.
	now := time.Now().UTC()
	token.UpdatedAt = now
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	defer tx.Rollback()
	var requestHash string
	if requestKey != "" {
		// The key namespace is shared with token disable: cross-operation reuse conflicts.
		requestHash = tokenUpdateFingerprint6017(token, actor)
		var oldHash, result, receiptAt string
		lookupErr := tx.QueryRowContext(ctx, `SELECT request_hash,result_json,created_at FROM admin_token_request_results WHERE actor=? AND request_key=?`, actor, requestKey).Scan(&oldHash, &result, &receiptAt)
		if lookupErr == nil {
			// Iter4826: retain replay compatibility for request hashes committed
			// before Source was excluded from the update fingerprint. New keys
			// ignore this immutable input; old keys still accept their exact
			// original payload, without weakening conflict detection.
			legacyRaw, _ := json.Marshal([]string{"token_update", actor, token.ID, token.Symbol, token.Name, string(token.Type), tokenAddressHex(token.Address), fmt.Sprint(token.Decimals), bigString(token.AmountWei), bigString(token.DailyBudgetWei), fmt.Sprint(token.Enabled), tokenAddressHex(token.OwnerAddress), token.Source, token.Metadata})
			legacyDigest := sha256.Sum256(legacyRaw)
			legacyHash := hex.EncodeToString(legacyDigest[:])
			// Iter4830: before canonicalization, new-format fingerprints still
			// hashed untrimmed text, even though SQL persisted trimmed values.
			// Accept those exact historic requests without allowing a changed
			// effective payload to replay.
			priorRaw, _ := json.Marshal([]string{"token_update", actor, token.ID, token.Symbol, token.Name, string(token.Type), tokenAddressHex(token.Address), fmt.Sprint(token.Decimals), bigString(token.AmountWei), bigString(token.DailyBudgetWei), fmt.Sprint(token.Enabled), tokenAddressHex(token.OwnerAddress), token.Metadata})
			priorDigest := sha256.Sum256(priorRaw)
			priorHash := hex.EncodeToString(priorDigest[:])
			if oldHash != requestHash && oldHash != priorHash && oldHash != legacyHash {
				return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenRequestKeyConflict
			}
			var saved domain.FaucetTokenCatalogEntry
			if json.Unmarshal([]byte(result), &saved) != nil || saved.ID != token.ID {
				return domain.FaucetTokenCatalogEntry{}, errors.New("invalid persisted token update result")
			}
			current, readErr := scanFaucetToken(tx.QueryRowContext(ctx, `SELECT id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at FROM faucet_tokens WHERE id=?`, token.ID))
			if readErr != nil {
				return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
			}
			if !reflect.DeepEqual(current, saved) {
				return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
			}
			// Iter6017: the update's audited instant is the same server-owned
			// instant persisted in its result and receipt. State and JSON can
			// otherwise be forged together without changing the audit lineage.
			if saved.CreatedAt.IsZero() || saved.UpdatedAt.IsZero() || saved.CreatedAt.After(saved.UpdatedAt) || formatTime(saved.UpdatedAt) != receiptAt {
				return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
			}
			// Compare the canonical effective request with the cached response,
			// including historic keys whose original hash used raw strings or
			// Source. Do not silently restore a different requested policy.
			if tokenUpdateFingerprint6017(saved, actor) != requestHash {
				return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
			}
			auditOK, auditErr := adminReceiptAuditAt5922(ctx, tx, "token_update", actor, token.ID, "", receiptAt)
			if auditErr != nil {
				return domain.FaucetTokenCatalogEntry{}, auditErr
			}
			if !auditOK {
				return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
			}
			if err := ctx.Err(); err != nil {
				return domain.FaucetTokenCatalogEntry{}, err
			}
			if err := tx.Commit(); err != nil {
				return domain.FaucetTokenCatalogEntry{}, err
			}
			return saved, nil
		}
		if !errors.Is(lookupErr, sql.ErrNoRows) {
			return domain.FaucetTokenCatalogEntry{}, lookupErr
		}
		if immutableMismatch {
			return domain.FaucetTokenCatalogEntry{}, ErrVerifiedTokenIdentityImmutable
		}

	}
	// A keyed first write must obey the same activation gate as an unkeyed
	// update. Check inside the transaction, after replay lookup, so an already
	// committed request can still be recovered without a second mutation.
	if requestKey != "" && token.Enabled {
		var blocked bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain'))`, strings.TrimSpace(token.ID)).Scan(&blocked); err != nil {
			return domain.FaucetTokenCatalogEntry{}, err
		}
		if blocked {
			return domain.FaucetTokenCatalogEntry{}, ErrAuthorityRevalidationRequired
		}
	}
	// A catalog edit is not an activation endpoint. In particular a revoked
	// token cannot be re-enabled by a fresh update key after disable.
	if token.Enabled {
		var currentlyEnabled bool
		if err := tx.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id=?`, token.ID).Scan(&currentlyEnabled); err != nil {
			// Iter4805: a missing catalog row is a domain-level absence,
			// regardless of whether the caller used an audit or replay key.
			// Do not expose sql.ErrNoRows through the administrative API.
			if errors.Is(err, sql.ErrNoRows) {
				return domain.FaucetTokenCatalogEntry{}, ErrNotFound
			}
			return domain.FaucetTokenCatalogEntry{}, err
		}
		if !currentlyEnabled {
			return domain.FaucetTokenCatalogEntry{}, ErrAuthorityRevalidationRequired
		}
	}
	// Iter4512: retain a strictly increasing version after the replay/authority gates.
	var previousVersion string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id=?`, strings.TrimSpace(token.ID)).Scan(&previousVersion); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.FaucetTokenCatalogEntry{}, ErrNotFound
		}
		return domain.FaucetTokenCatalogEntry{}, err
	}
	previous, err := parseTime(previousVersion)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if !token.UpdatedAt.After(previous) {
		token.UpdatedAt = previous.Add(time.Nanosecond)
	}
	now = token.UpdatedAt
	res, err := tx.ExecContext(ctx, `UPDATE faucet_tokens SET symbol = ?, name = ?, token_type = ?, token_address = ?, decimals = ?, amount_wei = ?, daily_budget_wei = ?, enabled = ?, owner_address = ?, source = source, metadata = ?, updated_at = ? WHERE id = ? AND (? = 0 OR NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = faucet_tokens.id AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain'))) AND (NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = faucet_tokens.id AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain')) OR (token_type = ? AND token_address = ? AND owner_address = ? AND symbol = ? AND name = ? AND decimals = ?)) AND (? = 1 OR NOT EXISTS (SELECT 1 FROM campaigns WHERE token_id = faucet_tokens.id AND enabled = 1)) AND (NOT EXISTS (SELECT 1 FROM campaigns WHERE token_id = faucet_tokens.id AND enabled = 1) OR (token_type = ? AND token_address = ? AND owner_address = ?)) AND (? = 0 OR enabled = 1) AND updated_at = ?`, strings.TrimSpace(token.Symbol), strings.TrimSpace(token.Name), string(token.Type), tokenAddressHex(token.Address), token.Decimals, bigString(token.AmountWei), bigString(token.DailyBudgetWei), boolInt(token.Enabled), tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Metadata), formatTime(token.UpdatedAt), strings.TrimSpace(token.ID), boolInt(token.Enabled), string(token.Type), tokenAddressHex(token.Address), tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Symbol), strings.TrimSpace(token.Name), token.Decimals, boolInt(token.Enabled), string(token.Type), tokenAddressHex(token.Address), tokenAddressHex(token.OwnerAddress), boolInt(token.Enabled), previousVersion)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, fmt.Errorf("sqlite token update affected rows: %w", err)
	}
	if n == 0 {
		// Release the write transaction before querying through the store.
		// Otherwise a single-connection pool can deadlock on its own held
		// connection, and a multi-connection pool can observe SQLITE_BUSY.
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return domain.FaucetTokenCatalogEntry{}, rollbackErr
		}
		if current, lookupErr := s.GetFaucetToken(ctx, token.ID); lookupErr == nil {
			// Iter4816: the audited update also uses the exact persisted
			// version as a CAS fence. A competing writer cannot silently
			// overwrite a newer catalog state, nor can a no-op count as success.
			// Revocation remains the more specific authorization failure.
			if token.Enabled && !current.Enabled {
				return domain.FaucetTokenCatalogEntry{}, ErrAuthorityRevalidationRequired
			}
			if formatTime(current.UpdatedAt) != previousVersion {
				return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
			}
			if token.Enabled {
				blocked, checkErr := s.autoApprovedTokenActivationBlocked(ctx, token.ID)
				if checkErr != nil {
					return domain.FaucetTokenCatalogEntry{}, checkErr
				}
				if blocked {
					return domain.FaucetTokenCatalogEntry{}, ErrAuthorityRevalidationRequired
				}
			}
			// Iter4847: a suppressed audited UPDATE is a state conflict, not
			// proof of a verified identity mismatch. The transaction is
			// already rolled back, so neither audit nor replay key is saved.
			return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
		} else if !errors.Is(lookupErr, ErrNotFound) {
			return domain.FaucetTokenCatalogEntry{}, lookupErr
		}
		return domain.FaucetTokenCatalogEntry{}, ErrNotFound
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "token_update", actor, token.ID, "", formatTime(now))
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, fmt.Errorf("token update audit: %w", err)
	}
	persisted, err := scanFaucetToken(tx.QueryRowContext(ctx, `SELECT id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at FROM faucet_tokens WHERE id = ?`, strings.TrimSpace(token.ID)))
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if requestKey != "" {
		result, marshalErr := json.Marshal(persisted)
		if marshalErr != nil {
			return domain.FaucetTokenCatalogEntry{}, marshalErr
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO admin_token_request_results(actor,request_key,request_hash,result_json,created_at) VALUES(?,?,?,?,?)`, actor, requestKey, requestHash, string(result), formatTime(now)); err != nil {
			return domain.FaucetTokenCatalogEntry{}, err
		}
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	return persisted, nil
}

func (s *Store) GetFaucetToken(ctx context.Context, id string) (domain.FaucetTokenCatalogEntry, error) {
	if s == nil || s.db == nil {
		return domain.FaucetTokenCatalogEntry{}, errors.New("token lookup requires sqlite store")
	}
	if ctx == nil {
		return domain.FaucetTokenCatalogEntry{}, errors.New("token lookup requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return domain.FaucetTokenCatalogEntry{}, errors.New("token id must be canonical")
	}
	row := s.db.QueryRowContext(ctx, `SELECT id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at FROM faucet_tokens WHERE id = ?`, id)
	return scanFaucetToken(row)
}

// ListEnabledFaucetTokens reads the complete enabled catalog using a single
// SQLite SELECT snapshot, avoiding offset-page drift during concurrent edits.
func (s *Store) ListEnabledFaucetTokens(ctx context.Context) ([]domain.FaucetTokenCatalogEntry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at FROM faucet_tokens ft WHERE enabled = 1 AND `+lifecycleTokenGateSQL6572("ft.id")+` ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.FaucetTokenCatalogEntry{}
	for rows.Next() {
		token, err := scanFaucetToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, token)
	}
	return out, rows.Err()
}

func (s *Store) ListFaucetTokens(ctx context.Context, includeDisabled bool, limit, offset int) ([]domain.FaucetTokenCatalogEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	query := `SELECT id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at FROM faucet_tokens`
	args := []any{}
	if !includeDisabled {
		query += ` WHERE enabled = 1`
	}
	// Match InMemoryAdminService.ListTokens: stable ID ordering before pagination.
	query += ` ORDER BY id ASC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.FaucetTokenCatalogEntry{}
	for rows.Next() {
		token, err := scanFaucetToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, token)
	}
	return out, rows.Err()
}

func (s *Store) SetFaucetTokenEnabled(ctx context.Context, id string, enabled bool) error {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return ErrNotFound
	}
	if enabled {
		blocked, err := s.autoApprovedTokenActivationBlocked(ctx, id)
		if err != nil {
			return err
		}
		if blocked {
			return ErrAuthorityRevalidationRequired
		}
	}
	// Iter4835: toggling enabled is also a catalog mutation. Read and fence the
	// persisted version so a future-dated version cannot move backward, and a
	// concurrent writer cannot be overwritten by a stale toggle.
	var previousVersion string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id=?`, id).Scan(&previousVersion); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	previous, err := parseTime(previousVersion)
	if err != nil {
		return err
	}
	next := time.Now().UTC()
	if !next.After(previous) {
		next = previous.Add(time.Nanosecond)
	}
	res, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled = ?, updated_at = ? WHERE id = ? AND (? = 0 OR NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = faucet_tokens.id AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain'))) AND (? = 1 OR NOT EXISTS (SELECT 1 FROM campaigns WHERE token_id = faucet_tokens.id AND enabled = 1)) AND (? = 0 OR token_type IN ('native', 'erc20')) AND updated_at = ?`, boolInt(enabled), formatTime(next), id, boolInt(enabled), boolInt(enabled), boolInt(enabled), previousVersion)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("SetFaucetTokenEnabled rows affected: %w", err)
	}
	if n == 0 {
		// Iter4836: distinguish a failed optimistic version fence from a
		// missing token, without misreporting a suppressed authority gate.
		if current, lookupErr := s.GetFaucetToken(ctx, id); lookupErr == nil {
			if formatTime(current.UpdatedAt) != previousVersion {
				return ErrAdminTokenReplayStateConflict
			}
		} else if !errors.Is(lookupErr, ErrNotFound) {
			return lookupErr
		}
		if enabled {
			blocked, checkErr := s.autoApprovedTokenActivationBlocked(ctx, id)
			if checkErr != nil {
				return checkErr
			}
			if blocked {
				if _, lookupErr := s.GetFaucetToken(ctx, id); lookupErr == nil {
					return ErrAuthorityRevalidationRequired
				} else if !errors.Is(lookupErr, ErrNotFound) {
					return lookupErr
				}
			}
		}
		// Iter4840: an existing token rejected by the atomic campaign/type
		// predicates is a state conflict, not a missing catalog entry. The
		// caller must not interpret a failed disable as successful deletion.
		if _, lookupErr := s.GetFaucetToken(ctx, id); lookupErr == nil {
			return ErrAdminTokenReplayStateConflict
		} else if !errors.Is(lookupErr, ErrNotFound) {
			return lookupErr
		}
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteFaucetToken(ctx context.Context, id string) error {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return ErrNotFound
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM faucet_tokens WHERE id = ? AND NOT EXISTS (SELECT 1 FROM admin_audit_logs WHERE target = faucet_tokens.id) AND NOT EXISTS (SELECT 1 FROM admin_token_request_results WHERE json_valid(result_json) = 1 AND json_extract(result_json, '$.ID') = faucet_tokens.id) AND NOT EXISTS (SELECT 1 FROM campaigns WHERE token_id = faucet_tokens.id) AND NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = faucet_tokens.id) AND NOT EXISTS (SELECT 1 FROM requests WHERE token_id = faucet_tokens.id)`, strings.TrimSpace(id))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// validateRegistrationIdentity4553 keeps pending, audited and verified writers
// consistent: registration and token identities must not change in transit.
func validateRegistrationIdentity4553(reg domain.FaucetTokenRegistration) error {
	if reg.ID == "" || reg.TokenID == "" || reg.ID != strings.TrimSpace(reg.ID) || reg.TokenID != strings.TrimSpace(reg.TokenID) {
		return errors.New("registration id and token id must be canonical")
	}
	return nil
}

func (s *Store) CreateTokenRegistration(ctx context.Context, registration domain.FaucetTokenRegistration) (domain.FaucetTokenRegistration, error) {
	if s == nil || s.db == nil {
		return domain.FaucetTokenRegistration{}, errors.New("registration store unavailable")
	}
	if ctx == nil {
		return domain.FaucetTokenRegistration{}, errors.New("registration context unavailable")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	// Only an audited atomic review may transition a pending submission.
	// Verified on-chain registration uses its separate evidence-checked writer.
	if registration.Status != domain.TokenRegistrationPending {
		return domain.FaucetTokenRegistration{}, errors.New("direct registration creation requires pending status")
	}
	if err := validateRegistrationIdentity4553(registration); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if registration.CreatedAt.IsZero() {
		registration.CreatedAt = time.Now().UTC()
	}
	if registration.UpdatedAt.IsZero() {
		registration.UpdatedAt = registration.CreatedAt
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations (id, token_id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, owner_address, status, reason, wallet_challenge_id, remote_ip, fingerprint, created_at, updated_at) SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ? WHERE NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'pending')`, registration.ID, registration.TokenID, registration.Symbol, registration.Name, string(registration.Type), tokenAddressHex(registration.Address), registration.Decimals, bigString(registration.AmountWei), bigString(registration.DailyBudgetWei), registration.OwnerAddress.Hex(), string(registration.Status), registration.Reason, registration.WalletChallengeID, registration.RemoteIP, registration.Fingerprint, formatTime(registration.CreatedAt), formatTime(registration.UpdatedAt), registration.TokenID)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	n, affectedErr := res.RowsAffected()
	if affectedErr != nil {
		return domain.FaucetTokenRegistration{}, affectedErr
	}
	if n != 1 {
		return domain.FaucetTokenRegistration{}, fmt.Errorf("%w: pending token registration already exists for %q", domain.ErrTokenRegistrationPending, registration.TokenID)
	}
	return s.GetTokenRegistration(ctx, registration.ID)
}

// consumeRegistrationChallengeTx consumes a previously signature-verified challenge
// inside the same transaction as its registration. The conditional UPDATE prevents
// replay, including when two requests race to register the same challenge.
func consumeRegistrationChallengeTx(ctx context.Context, tx *sql.Tx, reg domain.FaucetTokenRegistration, now time.Time) error {
	if strings.TrimSpace(reg.WalletChallengeID) == "" || reg.OwnerAddress == (common.Address{}) {
		return domain.ErrWalletChallengeInvalid
	}
	// 6570: the first statement MUST acquire the writer reservation, not
	// establish a read snapshot. A deferred SELECT then UPDATE cannot safely
	// upgrade a WAL snapshot while another connection writes (SQLITE_BUSY or
	// SQLITE_BUSY_SNAPSHOT). Tentative consumption rolls back on ANY failure.
	var expiryText, createdText, nonce, message string
	err := tx.QueryRowContext(ctx, `UPDATE wallet_challenges SET consumed_at = ?
        WHERE id = ? AND address = ? COLLATE NOCASE AND consumed_at IS NULL
          AND typeof(id) = 'text' AND typeof(address) = 'text'
          AND typeof(nonce) = 'text' AND typeof(message) = 'text'
          AND typeof(expires_at) = 'text' AND typeof(created_at) = 'text'
        RETURNING expires_at, created_at, nonce, message`, formatTime(time.Now().UTC()), strings.TrimSpace(reg.WalletChallengeID), reg.OwnerAddress.Hex()).Scan(&expiryText, &createdText, &nonce, &message)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrWalletChallengeInvalid
	}
	if err != nil {
		return domain.RegistrationStage6570("sqlite.challenge.reserve", err)
	}
	expiry, expiryErr := parseTime(expiryText)
	created, createdErr := parseTime(createdText)
	serverNow := time.Now().UTC()
	if expiryErr != nil || createdErr != nil || strings.TrimSpace(nonce) == "" || strings.TrimSpace(message) == "" ||
		created.IsZero() || !expiry.After(created) || created.After(now) || created.After(serverNow) ||
		!expiry.After(now) || !expiry.After(serverNow) {
		return domain.ErrWalletChallengeInvalid
	}
	// Persist the actual post-reservation time, not the pre-wait instant.
	result, err := tx.ExecContext(ctx, `UPDATE wallet_challenges SET consumed_at = ? WHERE id = ? AND address = ? COLLATE NOCASE AND consumed_at IS NOT NULL`, formatTime(serverNow), strings.TrimSpace(reg.WalletChallengeID), reg.OwnerAddress.Hex())
	if err != nil {
		return domain.RegistrationStage6570("sqlite.challenge.timestamp", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return domain.RegistrationStage6570("sqlite.challenge.timestamp", err)
	}
	if rows != 1 {
		return domain.ErrWalletChallengeInvalid
	}
	return ctx.Err()
}

// Called after the challenge write has acquired the SQLite writer lock.
// A catalog entry or approved registration may have appeared since HTTP preflight.
func checkRegistrationIdentity6570(ctx context.Context, tx *sql.Tx, tokenID string) error {
	var exists int
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM faucet_tokens WHERE id=? UNION ALL SELECT 1 FROM token_registrations WHERE token_id=? AND status='approved')`, tokenID, tokenID).Scan(&exists)
	if err != nil {
		return err
	}
	if exists != 0 {
		return domain.ErrTokenRegistrationExists6570
	}
	return nil
}

// validateConsumedChallengeAtCommit1019 prevents an expired wallet signature
// challenge from authorizing a registration after a slow SQLite transaction.
// The caller-supplied challenge timestamp is only suitable for the initial
// consumption check; commit authority uses the actual current time.
func validateConsumedChallengeAtCommit1019(ctx context.Context, tx *sql.Tx, reg domain.FaucetTokenRegistration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var expiry, created string
	err := tx.QueryRowContext(ctx, `SELECT expires_at, created_at FROM wallet_challenges WHERE id = ? AND address = ? COLLATE NOCASE AND consumed_at IS NOT NULL AND typeof(consumed_at) = 'text' AND typeof(id) = 'text' AND typeof(address) = 'text' AND typeof(nonce) = 'text' AND typeof(message) = 'text' AND typeof(expires_at) = 'text' AND typeof(created_at) = 'text' AND length(trim(nonce)) > 0 AND length(trim(message)) > 0`, strings.TrimSpace(reg.WalletChallengeID), reg.OwnerAddress.Hex()).Scan(&expiry, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrWalletChallengeInvalid
	}
	if err != nil {
		return err
	}
	until, err := parseTime(expiry)
	if err != nil {
		return domain.ErrWalletChallengeInvalid
	}
	from, err := parseTime(created)
	if err != nil || from.IsZero() || !until.After(from) || time.Now().Before(from) || !time.Now().Before(until) {
		return domain.ErrWalletChallengeInvalid
	}
	return ctx.Err()
}

// CreateTokenRegistrationWithChallenge atomically consumes the verified wallet
// challenge and persists the registration and its audit. Failed writes roll back
// the challenge consumption.
func (s *Store) CreateTokenRegistrationWithChallenge(ctx context.Context, reg domain.FaucetTokenRegistration, audit domain.AdminAuditEntry, now time.Time) (domain.FaucetTokenRegistration, error) {
	return s.createTokenRegistrationWithAudit(ctx, reg, audit, &now)
}

// CreateTokenRegistrationWithAudit commits the registration and its audit as one unit.
// A failed audit insert must never leave an unreviewed, unaudited registration.
func (s *Store) CreateTokenRegistrationWithAudit(ctx context.Context, registration domain.FaucetTokenRegistration, audit domain.AdminAuditEntry) (domain.FaucetTokenRegistration, error) {
	return s.createTokenRegistrationWithAudit(ctx, registration, audit, nil)
}

func (s *Store) createTokenRegistrationWithAudit(ctx context.Context, registration domain.FaucetTokenRegistration, audit domain.AdminAuditEntry, challengeNow *time.Time) (_ domain.FaucetTokenRegistration, retErr error) {
	stage := "sqlite.manual.preflight"
	defer func() { retErr = domain.RegistrationStage6570(stage, retErr) }()
	if s == nil || s.db == nil {
		return domain.FaucetTokenRegistration{}, errors.New("registration store unavailable")
	}
	if ctx == nil {
		return domain.FaucetTokenRegistration{}, errors.New("registration context unavailable")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if err := validateRegistrationIdentity4553(registration); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if registration.Status != domain.TokenRegistrationPending {
		return domain.FaucetTokenRegistration{}, errors.New("audited registration creation requires pending status")
	}
	if registration.CreatedAt.IsZero() {
		registration.CreatedAt = time.Now().UTC()
	}
	if registration.UpdatedAt.IsZero() {
		registration.UpdatedAt = registration.CreatedAt
	}
	stage = "sqlite.manual.begin"
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	defer tx.Rollback()
	if challengeNow != nil {
		stage = "sqlite.challenge.consume"
		if err := consumeRegistrationChallengeTx(ctx, tx, registration, *challengeNow); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
		stage = "sqlite.identity.check"
		if err := checkRegistrationIdentity6570(ctx, tx, registration.TokenID); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
	}
	stage = "sqlite.manual.registration"
	res, err := tx.ExecContext(ctx, `INSERT INTO token_registrations (id, token_id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, owner_address, status, reason, wallet_challenge_id, remote_ip, fingerprint, created_at, updated_at) SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ? WHERE NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'pending')`, registration.ID, registration.TokenID, registration.Symbol, registration.Name, string(registration.Type), tokenAddressHex(registration.Address), registration.Decimals, bigString(registration.AmountWei), bigString(registration.DailyBudgetWei), registration.OwnerAddress.Hex(), string(registration.Status), registration.Reason, registration.WalletChallengeID, registration.RemoteIP, registration.Fingerprint, formatTime(registration.CreatedAt), formatTime(registration.UpdatedAt), registration.TokenID)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	n, affectedErr := res.RowsAffected()
	if affectedErr != nil {
		return domain.FaucetTokenRegistration{}, affectedErr
	}
	if n != 1 {
		return domain.FaucetTokenRegistration{}, fmt.Errorf("%w: pending token registration already exists for %q", domain.ErrTokenRegistrationPending, registration.TokenID)
	}
	stage = "sqlite.manual.audit"
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, strings.TrimSpace(audit.Action), strings.TrimSpace(audit.Actor), strings.TrimSpace(audit.Target), strings.TrimSpace(audit.Detail), strings.TrimSpace(audit.CreatedAt))
	if err != nil {
		return domain.FaucetTokenRegistration{}, fmt.Errorf("append registration audit: %w", err)
	}
	stage = "sqlite.manual.readback"
	persisted, err := scanTokenRegistration(tx.QueryRowContext(ctx, `SELECT id, token_id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, owner_address, status, reason, wallet_challenge_id, remote_ip, fingerprint, created_at, updated_at FROM token_registrations WHERE id = ?`, registration.ID))
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if challengeNow != nil {
		stage = "sqlite.challenge.commit_validation"
		if err := validateConsumedChallengeAtCommit1019(ctx, tx, registration); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
	}
	stage = "sqlite.manual.commit"
	if err = tx.Commit(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	return persisted, nil
}

// CreateVerifiedTokenRegistration atomically records a positively verified ERC20,
// creates its catalog entry and commits the on-chain evidence to the audit log.
// This path is opt-in and never runs for unverified or mismatched metadata.
func (s *Store) CreateVerifiedTokenRegistrationWithChallenge(ctx context.Context, reg domain.FaucetTokenRegistration, evidence chain.AuthorityEvidence, now time.Time) (domain.FaucetTokenRegistration, error) {
	return s.createVerifiedTokenRegistration(ctx, reg, evidence, &now)
}

func (s *Store) CreateVerifiedTokenRegistration(ctx context.Context, reg domain.FaucetTokenRegistration, evidence chain.AuthorityEvidence) (domain.FaucetTokenRegistration, error) {
	return s.createVerifiedTokenRegistration(ctx, reg, evidence, nil)
}

func (s *Store) createVerifiedTokenRegistration(ctx context.Context, reg domain.FaucetTokenRegistration, evidence chain.AuthorityEvidence, challengeNow *time.Time) (_ domain.FaucetTokenRegistration, retErr error) {
	stage := "sqlite.verified.preflight"
	defer func() { retErr = domain.RegistrationStage6570(stage, retErr) }()
	// This privileged, auto-approval path must fail closed before touching a
	// database handle, including a typed-nil Store or a nil/cancelled context.
	// In particular, do not let a nil context reach database/sql's BeginTx.
	if s == nil || s.db == nil {
		return domain.FaucetTokenRegistration{}, errors.New("verified registration requires sqlite store")
	}
	if ctx == nil {
		return domain.FaucetTokenRegistration{}, errors.New("verified registration requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if err := validateRegistrationIdentity4553(reg); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if reg.Type != domain.TokenTypeERC20 || reg.Status != domain.TokenRegistrationPending ||
		reg.OwnerAddress != evidence.Signer || reg.OwnerAddress != evidence.Owner ||
		reg.Address != evidence.Contract || reg.Symbol != evidence.Symbol || reg.Name != evidence.Name ||
		reg.Decimals != int(evidence.Decimals) || (evidence.Mechanism != "owner()" && !validAuthorityRoleMechanism(evidence.Mechanism)) || evidence.ChainID <= 0 ||
		reg.AmountWei == nil || reg.AmountWei.Sign() <= 0 || evidence.VerifiedAt.IsZero() ||
		evidence.Block == 0 || evidence.BlockHash == (common.Hash{}) ||
		(reg.DailyBudgetWei != nil && reg.DailyBudgetWei.Sign() < 0) ||
		reg.Decimals < 0 || reg.Decimals > 36 {
		return domain.FaucetTokenRegistration{}, errors.New("invalid verified token registration")
	}
	// Evidence is a short-lived authorization observation, not a permanent grant.
	// Reject stale or future-dated evidence even when a caller bypasses the HTTP path.
	age := time.Since(evidence.VerifiedAt)
	if age < -30*time.Second || age > 2*time.Minute {
		return domain.FaucetTokenRegistration{}, errors.New("stale verified token authority evidence")
	}
	stage = "sqlite.verified.begin"
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	defer tx.Rollback()
	if challengeNow != nil {
		stage = "sqlite.challenge.consume"
		if err := consumeRegistrationChallengeTx(ctx, tx, reg, *challengeNow); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
		stage = "sqlite.identity.check"
		if err := checkRegistrationIdentity6570(ctx, tx, reg.TokenID); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
	}
	// A transaction can wait for SQLite's writer lock. Do not persist a
	// registration based on evidence that expired while waiting.
	stage = "sqlite.verified.authority_freshness"
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if age := time.Since(evidence.VerifiedAt); age < -30*time.Second || age > 2*time.Minute {
		return domain.FaucetTokenRegistration{}, errors.New("stale verified token authority evidence before write")
	}
	reg.Status = domain.TokenRegistrationApproved
	if evidence.Mechanism == "owner()" {
		reg.Reason = "verified_owner_onchain"
	} else {
		reg.Reason = "verified_role_onchain"
	}
	reg.UpdatedAt = time.Now().UTC()
	if reg.CreatedAt.IsZero() {
		reg.CreatedAt = reg.UpdatedAt
	}
	stage = "sqlite.verified.registration"
	res, err := tx.ExecContext(ctx, `INSERT INTO token_registrations (id, token_id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, owner_address, status, reason, wallet_challenge_id, remote_ip, fingerprint, created_at, updated_at) SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ? WHERE NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'pending')`, reg.ID, reg.TokenID, reg.Symbol, reg.Name, string(reg.Type), tokenAddressHex(reg.Address), reg.Decimals, bigString(reg.AmountWei), bigString(reg.DailyBudgetWei), reg.OwnerAddress.Hex(), string(reg.Status), reg.Reason, reg.WalletChallengeID, reg.RemoteIP, reg.Fingerprint, formatTime(reg.CreatedAt), formatTime(reg.UpdatedAt), reg.TokenID)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	n, affectedErr := res.RowsAffected()
	if affectedErr != nil {
		return domain.FaucetTokenRegistration{}, affectedErr
	}
	if n != 1 {
		return domain.FaucetTokenRegistration{}, fmt.Errorf("%w: pending token registration already exists", domain.ErrTokenRegistrationPending)
	}
	stage = "sqlite.verified.token"
	_, err = tx.ExecContext(ctx, `INSERT INTO faucet_tokens (id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, ?, 'wallet_registration', '', ?, ?)`, reg.TokenID, reg.Symbol, reg.Name, string(reg.Type), tokenAddressHex(reg.Address), reg.Decimals, bigString(reg.AmountWei), bigString(reg.DailyBudgetWei), reg.OwnerAddress.Hex(), formatTime(reg.UpdatedAt), formatTime(reg.UpdatedAt))
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	// 6569: verified Wallet registration publishes a provisional listing
	// without enabling distribution. Both rows and proof commit together.
	if challengeNow != nil {
		stage = "sqlite.verified.publication"
		if _, err := tx.ExecContext(ctx, `INSERT INTO wallet_token_publication_6569
			(token_id,owner_address,token_address,listed,curation_status,updated_at)
			VALUES (?,?,?,1,'provisional',?)`, reg.TokenID, reg.OwnerAddress.Hex(),
			reg.Address.Hex(), formatTime(reg.UpdatedAt)); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
	}
	// Preserve the canonical block identity in the durable audit record. A block
	// number alone cannot distinguish competing forks at the same height.
	detail := fmt.Sprintf("token=%s chain=%d block=%d block_hash=%s contract=%s owner=%s mechanism=%s name=%q symbol=%q decimals=%d verified_at=%s", reg.TokenID, evidence.ChainID, evidence.Block, evidence.BlockHash.Hex(), evidence.Contract.Hex(), evidence.Owner.Hex(), evidence.Mechanism, evidence.Name, evidence.Symbol, evidence.Decimals, evidence.VerifiedAt.UTC().Format(time.RFC3339Nano))
	stage = "sqlite.verified.audit"
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "token_registration_auto_approved", reg.OwnerAddress.Hex(), reg.ID, detail, reg.UpdatedAt.Format(time.RFC3339))
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	// Fail closed if the request was canceled or the evidence expired while
	// inserting the registration, token and audit rows. Rollback is deferred.
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if age := time.Since(evidence.VerifiedAt); age < -30*time.Second || age > 2*time.Minute {
		return domain.FaucetTokenRegistration{}, errors.New("stale verified token authority evidence before commit")
	}
	if challengeNow != nil {
		stage = "sqlite.challenge.commit_validation"
		if err := validateConsumedChallengeAtCommit1019(ctx, tx, reg); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
	}
	if err = ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if challengeNow != nil {
		if err = maybeEnrollLifecycleToken6572(ctx, tx, reg.TokenID); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
	}
	stage = "sqlite.verified.commit"
	if err = tx.Commit(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	return reg, nil
}

func (s *Store) GetTokenRegistration(ctx context.Context, id string) (domain.FaucetTokenRegistration, error) {
	if s == nil || s.db == nil {
		return domain.FaucetTokenRegistration{}, errors.New("registration store unavailable")
	}
	if ctx == nil {
		return domain.FaucetTokenRegistration{}, errors.New("registration context unavailable")
	}
	if id == "" || id != strings.TrimSpace(id) {
		return domain.FaucetTokenRegistration{}, errors.New("registration id must be canonical")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	row := s.db.QueryRowContext(ctx, `SELECT id, token_id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, owner_address, status, reason, wallet_challenge_id, remote_ip, fingerprint, created_at, updated_at FROM token_registrations WHERE id = ?`, id)
	return scanTokenRegistration(row)
}

func (s *Store) ListTokenRegistrations(ctx context.Context, status domain.TokenRegistrationStatus, limit, offset int) ([]domain.FaucetTokenRegistration, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	query := `SELECT id, token_id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, owner_address, status, reason, wallet_challenge_id, remote_ip, fingerprint, created_at, updated_at FROM token_registrations`
	args := []any{}
	if status != "" {
		query += ` WHERE status = ?`
		args = append(args, string(status))
	}
	query += ` ORDER BY unixepoch(substr(created_at, 1, 19) || CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) DESC, CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE substr(substr(created_at, instr(created_at, '.') + 1, length(created_at) - instr(created_at, '.') - CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id ASC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.FaucetTokenRegistration{}
	for rows.Next() {
		reg, err := scanTokenRegistration(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, reg)
	}
	return out, rows.Err()
}

// SetTokenRegistrationStatus must not bypass the audited, transactional review
// path. In particular, a direct status flip cannot create a token, enforce
// pending-only transitions, or durably record the reviewing operator.
func (s *Store) SetTokenRegistrationStatus(ctx context.Context, id string, status domain.TokenRegistrationStatus, reason string) (domain.FaucetTokenRegistration, error) {
	return domain.FaucetTokenRegistration{}, errors.New("direct registration status updates are disabled; use ReviewTokenRegistrationAtomic")
}

// ReviewTokenRegistrationAtomic applies a registration decision, optional token creation,
// and its durable audit in one SQLite transaction. No partial approval is visible.
func (s *Store) ReviewTokenRegistrationAtomic(ctx context.Context, id string, status domain.TokenRegistrationStatus, reason, actor string, now time.Time) (domain.FaucetTokenRegistration, error) {
	return s.reviewTokenRegistrationAtomic4305(ctx, id, status, reason, actor, now, "")
}

// ReviewTokenRegistrationAtomicKey4305 stores the decision and its replay receipt
// in the same transaction. An actor/key pair is never reusable for another decision.
func (s *Store) ReviewTokenRegistrationAtomicKey4305(ctx context.Context, id string, status domain.TokenRegistrationStatus, reason, actor string, now time.Time, key string) (domain.FaucetTokenRegistration, error) {
	if !validAdminTokenKey4463(key) {
		return domain.FaucetTokenRegistration{}, errors.New("invalid registration review request key")
	}
	return s.reviewTokenRegistrationAtomic4305(ctx, id, status, reason, actor, now, key)
}

var ErrRegistrationReviewKeyConflict4305 = errors.New("registration review idempotency key conflict")
var ErrRegistrationReviewReplayStale6018 = errors.New("registration review replay state conflict")

func (s *Store) reviewTokenRegistrationAtomic4305(ctx context.Context, id string, status domain.TokenRegistrationStatus, reason, actor string, now time.Time, key string) (domain.FaucetTokenRegistration, error) {
	if s == nil || s.db == nil {
		return domain.FaucetTokenRegistration{}, errors.New("registration review store unavailable")
	}
	if ctx == nil {
		return domain.FaucetTokenRegistration{}, errors.New("registration review context unavailable")
	}
	if id == "" || id != strings.TrimSpace(id) {
		return domain.FaucetTokenRegistration{}, errors.New("registration review id must be canonical")
	}
	if status != domain.TokenRegistrationApproved && status != domain.TokenRegistrationRejected {
		return domain.FaucetTokenRegistration{}, fmt.Errorf("invalid registration status: %s", status)
	}
	// Decisions must have a durable operator identity and a valid event time.
	// An empty actor would otherwise create an unactionable audit trail.
	actor = strings.TrimSpace(actor)
	if actor == "" || now.IsZero() {
		return domain.FaucetTokenRegistration{}, errors.New("registration review requires actor and timestamp")
	}
	// Never accept a caller-provided future event time as proof that a
	// persisted registration is already eligible for review.
	if now.After(time.Now().UTC().Add(2 * time.Minute)) {
		return domain.FaucetTokenRegistration{}, errors.New("registration review timestamp is in the future")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	defer tx.Rollback()
	if key != "" {
		var oldID, oldStatus, oldReason, receiptAt string
		err := tx.QueryRowContext(ctx, `SELECT registration_id, status, reason, created_at FROM admin_registration_review_results WHERE actor=? AND request_key=?`, actor, key).Scan(&oldID, &oldStatus, &oldReason, &receiptAt)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return domain.FaucetTokenRegistration{}, err
		}
		if err == nil {
			if oldID != id || oldStatus != string(status) || oldReason != strings.TrimSpace(reason) {
				return domain.FaucetTokenRegistration{}, ErrRegistrationReviewKeyConflict4305
			}
			// Iter6019: a receipt is evidence of the original review transition,
			// not unconditional permission to accept a later, unrelated row.
			// The original writer persisted nanoseconds in receipt/registration,
			// but truncated the audit timestamp to RFC3339 seconds. Preserve
			// that historical encoding rather than inventing retroactive hashes.
			reviewAt, timeErr := parseTime(receiptAt)
			if timeErr != nil || formatTime(reviewAt) != receiptAt {
				return domain.FaucetTokenRegistration{}, ErrRegistrationReviewReplayStale6018
			}
			current, readErr := scanTokenRegistration(tx.QueryRowContext(ctx, `SELECT id, token_id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, owner_address, status, reason, wallet_challenge_id, remote_ip, fingerprint, created_at, updated_at FROM token_registrations WHERE id=?`, id))
			if readErr != nil || current.Status != status || current.Reason != oldReason || current.UpdatedAt.IsZero() || current.CreatedAt.IsZero() || current.CreatedAt.After(reviewAt) || formatTime(current.UpdatedAt) != receiptAt {
				return domain.FaucetTokenRegistration{}, ErrRegistrationReviewReplayStale6018
			}
			auditOK, auditErr := adminReceiptAuditAt5922(ctx, tx, "token_registration_review", actor, id, string(status), reviewAt.UTC().Format(time.RFC3339))
			if auditErr != nil {
				return domain.FaucetTokenRegistration{}, auditErr
			}
			if !auditOK {
				return domain.FaucetTokenRegistration{}, ErrRegistrationReviewReplayStale6018
			}
			if err := ctx.Err(); err != nil {
				return domain.FaucetTokenRegistration{}, err
			}
			if err := tx.Commit(); err != nil {
				return domain.FaucetTokenRegistration{}, err
			}
			return current, nil
		}
	}
	var reg domain.FaucetTokenRegistration
	var typ, addr, owner, amount, budget, oldStatus, created, updated string
	var challengeID, remoteIP, fingerprint string
	err = tx.QueryRowContext(ctx, `SELECT id, token_id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, owner_address, status, reason, wallet_challenge_id, remote_ip, fingerprint, created_at, updated_at FROM token_registrations WHERE id = ?`, id).Scan(&reg.ID, &reg.TokenID, &reg.Symbol, &reg.Name, &typ, &addr, &reg.Decimals, &amount, &budget, &owner, &oldStatus, &reg.Reason, &challengeID, &remoteIP, &fingerprint, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.FaucetTokenRegistration{}, ErrNotFound
	}
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if oldStatus != string(domain.TokenRegistrationPending) {
		return domain.FaucetTokenRegistration{}, fmt.Errorf("registration already reviewed")
	}
	reg.WalletChallengeID, reg.RemoteIP, reg.Fingerprint = challengeID, remoteIP, fingerprint
	reg.Type = domain.TokenType(typ)
	if common.IsHexAddress(addr) {
		reg.Address = common.HexToAddress(addr)
	}
	if common.IsHexAddress(owner) {
		reg.OwnerAddress = common.HexToAddress(owner)
	}
	var amountOK, budgetOK bool
	reg.AmountWei, amountOK = new(big.Int).SetString(amount, 10)
	if budget == "" {
		reg.DailyBudgetWei = nil
		budgetOK = true
	} else {
		reg.DailyBudgetWei, budgetOK = new(big.Int).SetString(budget, 10)
	}
	// A malformed persisted registration must never be promoted into an
	// enabled faucet token. Rejection remains possible for operator cleanup.
	// Validate the raw persisted address and timestamps rather than relying
	// on HexToAddress, which silently maps malformed values to zero.
	createdAt, createdErr := parseTime(created)
	updatedAt, updatedErr := parseTime(updated)
	validHistory := createdErr == nil && updatedErr == nil && !createdAt.IsZero() &&
		!updatedAt.IsZero() && !updatedAt.Before(createdAt) && !createdAt.After(now) && !updatedAt.After(now)
	// Approval must not normalize malformed identifiers or monetary encodings
	// that were inserted by an older writer or modified outside this API.
	validIdentity := reg.TokenID == strings.TrimSpace(reg.TokenID) && strings.TrimSpace(reg.TokenID) != "" &&
		reg.Symbol == strings.TrimSpace(reg.Symbol) && strings.TrimSpace(reg.Symbol) != "" &&
		reg.Name == strings.TrimSpace(reg.Name) && strings.TrimSpace(reg.Name) != "" &&
		reg.ID == strings.TrimSpace(reg.ID) && strings.TrimSpace(reg.ID) != ""
	validAmounts := amountOK && reg.AmountWei != nil && reg.AmountWei.Sign() > 0 && reg.AmountWei.String() == amount &&
		budgetOK && (reg.DailyBudgetWei == nil || (reg.DailyBudgetWei.Sign() >= 0 && reg.DailyBudgetWei.String() == budget))
	validAddresses := common.IsHexAddress(owner) && common.HexToAddress(owner) != (common.Address{}) &&
		(reg.Type != domain.TokenTypeERC20 || (common.IsHexAddress(addr) && common.HexToAddress(addr) != (common.Address{}))) &&
		(reg.Type != domain.TokenTypeNative || addr == "" || (common.IsHexAddress(addr) && common.HexToAddress(addr) == (common.Address{})))
	if status == domain.TokenRegistrationApproved &&
		(!validHistory || !validAddresses || !validIdentity || !validAmounts ||
			reg.TokenID == "" || reg.Symbol == "" || reg.Name == "" ||
			reg.OwnerAddress == (common.Address{}) || reg.Decimals < 0 || reg.Decimals > 36 ||
			(reg.Type != domain.TokenTypeNative && reg.Type != domain.TokenTypeERC20) ||
			(reg.Type == domain.TokenTypeERC20 && reg.Address == (common.Address{}))) {
		return domain.FaucetTokenRegistration{}, errors.New("invalid persisted token registration for approval")
	}
	if status == domain.TokenRegistrationApproved {
		_, err = tx.ExecContext(ctx, `INSERT INTO faucet_tokens (id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, 'wallet_registration', '', ?, ?)`, reg.TokenID, reg.Symbol, reg.Name, typ, addr, reg.Decimals, amount, budget, owner, formatTime(now), formatTime(now))
		if err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
	}
	reg.Status, reg.Reason, reg.UpdatedAt = status, strings.TrimSpace(reason), now.UTC()
	result, err := tx.ExecContext(ctx, `UPDATE token_registrations SET status = ?, reason = ?, updated_at = ? WHERE id = ? AND status = ?`, string(status), reg.Reason, formatTime(now), reg.ID, string(domain.TokenRegistrationPending))
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if changed != 1 {
		return domain.FaucetTokenRegistration{}, fmt.Errorf("registration already reviewed")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES ('token_registration_review', ?, ?, ?, ?)`, strings.TrimSpace(actor), reg.ID, string(status), now.UTC().Format(time.RFC3339))
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if key != "" {
		_, err = tx.ExecContext(ctx, `INSERT INTO admin_registration_review_results(actor,request_key,registration_id,status,reason,created_at) VALUES(?,?,?,?,?,?)`, actor, key, reg.ID, string(status), reg.Reason, formatTime(now))
		if err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
	}
	if err = ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	return reg, nil
}

func (s *Store) DeleteTokenRegistration(ctx context.Context, id string) error {
	if s == nil || s.db == nil {
		return errors.New("registration store unavailable")
	}
	if ctx == nil {
		return errors.New("registration context unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return errors.New("registration id must be canonical")
	}
	// This operation exists for rollback of pending submissions only.
	// Approved/rejected decisions must retain their audit provenance.
	result, err := s.db.ExecContext(ctx, `DELETE FROM token_registrations WHERE id = ? AND status = 'pending' AND NOT EXISTS (SELECT 1 FROM admin_audit_logs WHERE target = token_registrations.id) AND NOT EXISTS (SELECT 1 FROM admin_registration_review_results WHERE registration_id = token_registrations.id)`, id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrNotFound
	}
	return nil
}

type faucetTokenScanner interface{ Scan(dest ...any) error }

func scanFaucetToken(scanner faucetTokenScanner) (domain.FaucetTokenCatalogEntry, error) {
	var t domain.FaucetTokenCatalogEntry
	var typ, addr, amount, budget, owner, created, updated string
	var enabled int
	if err := scanner.Scan(&t.ID, &t.Symbol, &t.Name, &typ, &addr, &t.Decimals, &amount, &budget, &enabled, &owner, &t.Source, &t.Metadata, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.FaucetTokenCatalogEntry{}, ErrNotFound
		}
		return domain.FaucetTokenCatalogEntry{}, err
	}
	t.Type = domain.TokenType(typ)
	if common.IsHexAddress(addr) {
		t.Address = common.HexToAddress(addr)
	}
	if common.IsHexAddress(owner) {
		t.OwnerAddress = common.HexToAddress(owner)
	}
	var err error
	t.AmountWei, err = parseOptionalBig(amount, true)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	t.DailyBudgetWei, err = parseOptionalBig(budget, false)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	t.Enabled = enabled != 0
	t.CreatedAt, err = parseTime(created)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	t.UpdatedAt, err = parseTime(updated)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	return t, nil
}

func scanTokenRegistration(scanner faucetTokenScanner) (domain.FaucetTokenRegistration, error) {
	var r domain.FaucetTokenRegistration
	var typ, addr, amount, budget, owner, status, created, updated string
	if err := scanner.Scan(&r.ID, &r.TokenID, &r.Symbol, &r.Name, &typ, &addr, &r.Decimals, &amount, &budget, &owner, &status, &r.Reason, &r.WalletChallengeID, &r.RemoteIP, &r.Fingerprint, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.FaucetTokenRegistration{}, ErrNotFound
		}
		return domain.FaucetTokenRegistration{}, err
	}
	r.Type = domain.TokenType(typ)
	if common.IsHexAddress(addr) {
		r.Address = common.HexToAddress(addr)
	}
	if common.IsHexAddress(owner) {
		r.OwnerAddress = common.HexToAddress(owner)
	}
	var err error
	r.AmountWei, err = parseOptionalBig(amount, true)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	r.DailyBudgetWei, err = parseOptionalBig(budget, false)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	r.Status = domain.TokenRegistrationStatus(status)
	r.CreatedAt, err = parseTime(created)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	r.UpdatedAt, err = parseTime(updated)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	return r, nil
}

func bigString(v *big.Int) string {
	if v == nil {
		return ""
	}
	return v.String()
}

func parseOptionalBig(text string, required bool) (*big.Int, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		if required {
			return nil, errors.New("big integer is required")
		}
		return nil, nil
	}
	v, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return nil, fmt.Errorf("invalid big integer: %s", text)
	}
	return v, nil
}

// validAuthorityRoleMechanism permits only canonical, non-default role evidence.
// The operator allowlist is enforced by the service before invoking the verifier.
func validAuthorityRoleMechanism(mechanism string) bool {
	const prefix = "access_control:0x"
	if !strings.HasPrefix(mechanism, prefix) || len(mechanism) != len(prefix)+64 {
		return false
	}
	role := mechanism[len(prefix):]
	if strings.Trim(role, "0") == "" {
		return false
	}
	for _, ch := range role {
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
			return false
		}
	}
	return true
}

// nullableBigInt3318 distinguishes a budget branch not evaluated from a
// measured zero balance. Never infer historical usage from current requests.
func nullableBigInt3318(n *big.Int) interface{} {
	if n == nil {
		return nil
	}
	return n.String()
}
