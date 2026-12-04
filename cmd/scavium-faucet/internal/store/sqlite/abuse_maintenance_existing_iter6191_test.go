package sqlite

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

// A writable connection must not recreate a SQLite file that disappeared
// after the read-only preflight; an accidentally recreated file is dangerous
// even if subsequent marker checks reject the request.
func TestMaintenance6191WriterDSNRequiresExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vanished?literal.db")
	db, err := sql.Open("sqlite", abuseMaintenanceWriterDSN6192(path))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err == nil {
		t.Fatal("writer opened a nonexistent file instead of failing closed")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("writer created file after vanished preflight: %v", err)
	}
}
