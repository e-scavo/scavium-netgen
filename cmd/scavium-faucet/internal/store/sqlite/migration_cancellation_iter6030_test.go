package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// A migration cancelled while another SQLite writer holds the reservation
// must not leave a provisional marker or partially created table. The same
// migration must be safe to run after the competing transaction releases it.
func TestMigration6030CancelledUnderExternalWriterRetriable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "migration-cancel6030.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	lockDB, err := sql.Open("sqlite", sqliteDSN(path))
	if err != nil {
		t.Fatal(err)
	}
	defer lockDB.Close()
	conn, err := lockDB.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	locked := true
	defer func() {
		if locked {
			_, _ = conn.ExecContext(context.Background(), `ROLLBACK`)
		}
	}()

	const name = "999_test_cancel_6030.sql"
	const statement = "CREATE TABLE migration_cancel6030(id INTEGER PRIMARY KEY);"
	canceled, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	begin := time.Now()
	err = s.applyMigration(canceled, name, statement)
	if err == nil {
		t.Fatal("writer lock ignored cancellation")
	}
	// Driver errors may surface SQLITE_BUSY instead of context.DeadlineExceeded
	// when the underlying SQLite busy handler has not been interrupted yet.
	if time.Since(begin) > 7*time.Second {
		t.Fatalf("cancelled migration hung: %v", err)
	}
	if !errors.Is(canceled.Err(), context.DeadlineExceeded) {
		t.Fatalf("unexpected context state: %v", canceled.Err())
	}
	if _, err := conn.ExecContext(ctx, `ROLLBACK`); err != nil {
		t.Fatal(err)
	}
	locked = false
	var markers int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name=?`, name).Scan(&markers); err != nil || markers != 0 {
		t.Fatalf("cancelled migration left marker: %d / %v", markers, err)
	}
	var tables int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='migration_cancel6030'`).Scan(&tables); err != nil || tables != 0 {
		t.Fatalf("cancelled migration created table: %d / %v", tables, err)
	}
	if err := s.applyMigration(ctx, name, statement); err != nil {
		t.Fatalf("retry after cancelling: %v", err)
	}
	if err := s.applyMigration(ctx, name, statement); err != nil {
		t.Fatalf("idempotent retry: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name=?`, name).Scan(&markers); err != nil || markers != 1 {
		t.Fatalf("retry marker: %d / %v", markers, err)
	}
}
