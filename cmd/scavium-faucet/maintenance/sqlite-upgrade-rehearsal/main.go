// Command sqlite-upgrade-rehearsal exercises all embedded faucet migrations on
// a consistent copy of an existing SQLite database. It NEVER migrates the input.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
	store "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/migrations"
)

// Report records the evidence of a complete, isolated migration + restore drill.
// A report is only published after each verification succeeds.
type Report struct {
	Status             string           `json:"status"`
	Source             string           `json:"source"`
	BeforeMigrations   int              `json:"before_migrations"`
	AfterMigrations    int              `json:"after_migrations"`
	ExpectedMigrations int              `json:"expected_migrations"`
	PreservedRows      map[string]int64 `json:"preserved_rows"`
	BackupSHA256       string           `json:"backup_sha256"`
	RestoreSHA256      string           `json:"restore_sha256"`
	UpgradedSHA256     string           `json:"upgraded_sha256"`
	TimestampUTC       string           `json:"timestamp_utc"`
}

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "upgrade rehearsal:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) (err error) {
	flags := flag.NewFlagSet("sqlite-upgrade-rehearsal", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	source := flags.String("database", "", "path to existing faucet SQLite database (never changed)")
	result := flags.String("output-dir", "", "new directory for backup, upgraded copy and restore proof")
	verify := flags.String("verify-bundle", "", "verify a completed rehearsal bundle without modification")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *verify != "" {
		if *source != "" || *result != "" || len(flags.Args()) != 0 {
			return errors.New("--verify-bundle is exclusive of migration options")
		}
		return verifyBundle6333(ctx, *verify, out)
	}
	if len(flags.Args()) != 0 || *source == "" || *result == "" {
		return errors.New("usage: --database /path/to/existing.sqlite --output-dir /path/to/new-directory")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	absSource, e := filepath.Abs(*source)
	if e != nil {
		return e
	}
	absDest, e := filepath.Abs(*result)
	if e != nil {
		return e
	}
	st, e := os.Lstat(absSource)
	if e != nil {
		return fmt.Errorf("input database: %w", e)
	}
	if !st.Mode().IsRegular() || st.Size() == 0 {
		return errors.New("input must be a non-empty regular SQLite file, not a symlink")
	}
	if absSource == absDest {
		return errors.New("source and output must be separate")
	}
	// Reserve a new output directory; never reuse, replace or truncate a prior rehearsal.
	if e := os.Mkdir(absDest, 0700); e != nil {
		return fmt.Errorf("create new output directory: %w", e)
	}
	completed := false
	defer func() {
		if !completed {
			_ = os.RemoveAll(absDest)
		}
	}()
	snapshot := filepath.Join(absDest, "pre-upgrade.sqlite")
	clone := filepath.Join(absDest, "upgraded.sqlite")
	restored := filepath.Join(absDest, "restore-verified.sqlite")
	srcDB, e := openReadonly6330(absSource)
	if e != nil {
		return e
	}
	defer srcDB.Close()
	if e := integrity6330(ctx, srcDB); e != nil {
		return fmt.Errorf("source database integrity: %w", e)
	}
	expected, e := migrationNames6330()
	if e != nil {
		return e
	}
	before, e := checkMarkers6330(ctx, srcDB, expected, false)
	if e != nil {
		return fmt.Errorf("source migration inventory: %w", e)
	}
	names := []string{"requests", "transactions", "signed_transaction_attempts", "abuse_signals"}
	oldRows, e := rowInventory6330(ctx, srcDB, names)
	if e != nil {
		return fmt.Errorf("source row inventory: %w", e)
	}
	// VACUUM INTO is a SQLite-supported, transactionally consistent backup,
	// including WAL content not yet merged into the main database file.
	if _, e = srcDB.ExecContext(ctx, `VACUUM INTO ?`, snapshot); e != nil {
		return fmt.Errorf("consistent snapshot: %w", e)
	}
	snapDB, e := openReadonly6330(snapshot)
	if e != nil {
		return e
	}
	if e = integrity6330(ctx, snapDB); e != nil {
		_ = snapDB.Close()
		return fmt.Errorf("snapshot integrity: %w", e)
	}
	snapRows, e := rowInventory6330(ctx, snapDB, names)
	_ = snapDB.Close()
	if e != nil {
		return e
	}
	if e = compareRows6330(oldRows, snapRows); e != nil {
		return fmt.Errorf("snapshot inventory: %w", e)
	}
	if e = copyFile6330(ctx, snapshot, clone); e != nil {
		return e
	}
	// The normal production migrator executes ONLY on the disposable clone.
	if e = migrateClone6337(ctx, clone); e != nil {
		return fmt.Errorf("migration rehearsal failed (input untouched): %w", e)
	}
	cloneDB, e := openReadonly6330(clone)
	if e != nil {
		return e
	}
	if e = integrity6330(ctx, cloneDB); e != nil {
		_ = cloneDB.Close()
		return fmt.Errorf("upgraded clone integrity: %w", e)
	}
	after, e := checkMarkers6330(ctx, cloneDB, expected, true)
	if e != nil {
		_ = cloneDB.Close()
		return fmt.Errorf("upgraded clone markers: %w", e)
	}
	newRows, e := rowInventory6330(ctx, cloneDB, names)
	_ = cloneDB.Close()
	if e != nil {
		return e
	}
	// Migrations may create new tables, but must not delete existing claims,
	// payouts or evidence. Preserve counts only for tables that existed before.
	if e = compareRows6330(oldRows, newRows); e != nil {
		return fmt.Errorf("upgrade lost records: %w", e)
	}
	// Restore drill: independently reopen a byte-for-byte copy of the pre-upgrade
	// snapshot and verify its original marker inventory and rows.
	if e = copyFile6330(ctx, snapshot, restored); e != nil {
		return e
	}
	sh, e := hashFile6330(snapshot)
	if e != nil {
		return e
	}
	ch, e := hashFile6330(clone)
	if e != nil {
		return e
	}
	rh, e := hashFile6330(restored)
	if e != nil {
		return e
	}
	if sh != rh {
		return errors.New("restore proof differs from pre-upgrade backup")
	}
	restoredDB, e := openReadonly6330(restored)
	if e != nil {
		return e
	}
	if e = integrity6330(ctx, restoredDB); e != nil {
		_ = restoredDB.Close()
		return fmt.Errorf("restored database integrity: %w", e)
	}
	rcount, e := checkMarkers6330(ctx, restoredDB, expected, false)
	if e == nil {
		var rows map[string]int64
		rows, e = rowInventory6330(ctx, restoredDB, names)
		if e == nil {
			e = compareRows6330(oldRows, rows)
		}
	}
	_ = restoredDB.Close()
	if e != nil || rcount != before {
		return fmt.Errorf("restore rehearsal failed: %v", e)
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	rep := Report{Status: "passed", Source: absSource, BeforeMigrations: before, AfterMigrations: after, ExpectedMigrations: len(expected), PreservedRows: oldRows, BackupSHA256: sh, RestoreSHA256: rh, UpgradedSHA256: ch, TimestampUTC: time.Now().UTC().Format(time.RFC3339)}
	data, e := json.MarshalIndent(rep, "", "  ")
	if e != nil {
		return e
	}
	data = append(data, '\n')
	if e = os.WriteFile(filepath.Join(absDest, "report.json"), data, 0600); e != nil {
		return e
	}
	if e = verifyBundle6333(ctx, absDest, io.Discard); e != nil {
		return fmt.Errorf("verify completed rehearsal bundle: %w", e)
	}
	completed = true
	_, _ = fmt.Fprintf(out, "PASS: migrations %d -> %d; backup and restore SHA256 %s; output %s\n", before, after, sh, absDest)
	return nil
}

func openReadonly6330(path string) (*sql.DB, error) {
	u := &url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}
func integrity6330(ctx context.Context, db *sql.DB) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	rows, err := db.QueryContext(ctx, "PRAGMA integrity_check")
	if err != nil {
		return err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var s string
		if err = rows.Scan(&s); err != nil {
			return err
		}
		n++
		if s != "ok" {
			return fmt.Errorf("SQLite integrity_check: %s", s)
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if n != 1 {
		return errors.New("missing or ambiguous SQLite integrity_check result")
	}
	return nil
}
func migrationNames6330() (map[string]bool, error) {
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			known[entry.Name()] = true
		}
	}
	if len(known) == 0 {
		return nil, errors.New("no embedded migrations")
	}
	return known, nil
}
func checkMarkers6330(ctx context.Context, db *sql.DB, known map[string]bool, complete bool) (int, error) {
	rows, err := db.QueryContext(ctx, "SELECT name FROM schema_migrations")
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			return 0, err
		}
		if !known[name] {
			return 0, fmt.Errorf("unknown migration marker %q: refusing to rehearse with an older migrator", name)
		}
		if seen[name] {
			return 0, fmt.Errorf("duplicate migration marker %q", name)
		}
		seen[name] = true
	}
	if err = rows.Err(); err != nil {
		return 0, err
	}
	if len(seen) == 0 {
		return 0, errors.New("database has no recorded migrations; not an existing faucet database")
	}
	if complete && len(seen) != len(known) {
		missing := make([]string, 0)
		for s := range known {
			if !seen[s] {
				missing = append(missing, s)
			}
		}
		sort.Strings(missing)
		return 0, fmt.Errorf("incomplete migration set: %v", missing)
	}
	return len(seen), nil
}
func rowInventory6330(ctx context.Context, db *sql.DB, names []string) (map[string]int64, error) {
	found := map[string]int64{}
	for _, name := range names {
		var present int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&present); err != nil {
			return nil, err
		}
		if present == 0 {
			continue
		}
		// names come from a fixed internal list, never from untrusted input.
		var count int64
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM "+name).Scan(&count); err != nil {
			return nil, err
		}
		found[name] = count
	}
	return found, nil
}
func compareRows6330(before, after map[string]int64) error {
	for name, n := range before {
		if x, exists := after[name]; !exists || x != n {
			return fmt.Errorf("table %s row count changed: before=%d after=%d exists=%t", name, n, x, exists)
		}
	}
	return nil
}
func copyFile6330(ctx context.Context, from, to string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	input, err := os.Open(from)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	buf := make([]byte, 128*1024)
	for {
		if err := ctx.Err(); err != nil {
			_ = output.Close()
			return err
		}
		n, e := input.Read(buf)
		if n > 0 {
			if _, w := output.Write(buf[:n]); w != nil {
				_ = output.Close()
				return w
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			_ = output.Close()
			return e
		}
	}
	if err = output.Sync(); err != nil {
		_ = output.Close()
		return err
	}
	return output.Close()
}
func hashFile6330(path string) (string, error) {
	b, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer b.Close()
	h := sha256.New()
	if _, err = io.Copy(h, b); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// verifyBundle6333 is an independent, read-only gate for transferring an
// upgrade rehearsal to another operator or machine. It never trusts a bare
// status=passed field: all three copies and the migration inventory are checked.
func verifyBundle6333(ctx context.Context, bundle string, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := filepath.Abs(bundle)
	if err != nil {
		return err
	}
	var report Report
	data, err := os.ReadFile(filepath.Join(path, "report.json"))
	if err != nil {
		return err
	}
	if len(data) > 65536 {
		return errors.New("rehearsal report exceeds 64 KiB")
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&report); err != nil {
		return err
	}
	if err = dec.Decode(new(any)); err != io.EOF {
		return errors.New("trailing report content")
	}
	known, err := migrationNames6330()
	if err != nil {
		return err
	}
	if report.Status != "passed" || report.ExpectedMigrations != len(known) || report.BeforeMigrations < 1 || report.AfterMigrations != len(known) || report.BeforeMigrations > report.AfterMigrations || report.BackupSHA256 == "" || report.UpgradedSHA256 == "" || report.RestoreSHA256 == "" || report.BackupSHA256 != report.RestoreSHA256 {
		return errors.New("invalid rehearsal report counters or fingerprints")
	}
	type artifact struct {
		name, digest string
		full         bool
		want         int
	}
	files := []artifact{{"pre-upgrade.sqlite", report.BackupSHA256, false, report.BeforeMigrations}, {"upgraded.sqlite", report.UpgradedSHA256, true, report.AfterMigrations}, {"restore-verified.sqlite", report.RestoreSHA256, false, report.BeforeMigrations}}
	for _, a := range files {
		if err = ctx.Err(); err != nil {
			return err
		}
		file := filepath.Join(path, a.name)
		info, e := os.Lstat(file)
		if e != nil {
			return fmt.Errorf("%s: %w", a.name, e)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s not a regular file", a.name)
		}
		hash, e := hashFile6330(file)
		if e != nil {
			return e
		}
		if hash != a.digest {
			return fmt.Errorf("%s SHA256 mismatch", a.name)
		}
		db, e := openReadonly6330(file)
		if e != nil {
			return e
		}
		e = integrity6330(ctx, db)
		if e == nil {
			var n int
			n, e = checkMarkers6330(ctx, db, known, a.full)
			if e == nil && n != a.want {
				e = fmt.Errorf("migration markers %d, report expected %d", n, a.want)
			}
		}
		if e == nil {
			var rows map[string]int64
			rows, e = rowInventory6330(ctx, db, []string{"requests", "transactions", "signed_transaction_attempts", "abuse_signals"})
			if e == nil {
				e = compareRows6330(report.PreservedRows, rows)
			}
		}
		_ = db.Close()
		if e != nil {
			return fmt.Errorf("%s verification: %w", a.name, e)
		}
	}
	_, err = fmt.Fprintf(out, "PASS: independently verified %d embedded migrations, snapshot, upgrade and restoration in %s\n", len(known), path)
	return err
}

// migrateClone6337 uses the exact production Store.Migrate implementation,
// but treats the path as a literal file (not Store.Open's optional DSN syntax).
// mode=rw fails if the previously copied clone disappeared before migration.
func migrateClone6337(ctx context.Context, path string) error {
	u := &url.URL{Scheme: "file", Path: path}
	q := u.Query()
	q.Set("mode", "rw")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "busy_timeout(5000)")
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	if err = db.PingContext(ctx); err != nil {
		return err
	}
	return store.New(db).Migrate(ctx)
}
