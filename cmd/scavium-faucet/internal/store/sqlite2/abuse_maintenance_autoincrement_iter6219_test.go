package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A non-AUTOINCREMENT primary key can reuse a deleted max ID, invalidating a
// high-water/cursor assumption even though PRAGMA table_info reports the
// same INTEGER PRIMARY KEY shape.
func TestMaintenance6219RejectsTableRebuiltWithoutAutoincrement(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "recreated.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, stmt := range []string{
		`DROP TABLE abuse_signals`,
		`CREATE TABLE abuse_signals (id INTEGER PRIMARY KEY,kind TEXT NOT NULL,address TEXT NOT NULL DEFAULT '',remote_ip TEXT NOT NULL DEFAULT '',fingerprint TEXT NOT NULL DEFAULT '',user_agent TEXT NOT NULL DEFAULT '',claim_id TEXT NOT NULL DEFAULT '',reason TEXT NOT NULL DEFAULT '',score INTEGER NOT NULL DEFAULT 0,created_at TEXT NOT NULL)`,
		`CREATE INDEX idx_abuse_signals_kind ON abuse_signals(kind)`,
		`CREATE INDEX idx_abuse_signals_address ON abuse_signals(address)`,
		`CREATE INDEX idx_abuse_signals_remote_ip ON abuse_signals(remote_ip)`,
		`CREATE INDEX idx_abuse_signals_fingerprint ON abuse_signals(fingerprint)`,
		`CREATE INDEX idx_abuse_signals_claim_id ON abuse_signals(claim_id)`,
		`CREATE INDEX idx_abuse_signals_created_at ON abuse_signals(created_at)`,
	} {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
		t.Fatal("accepted non-monotonic row IDs with same PRAGMA column shape")
	}
}
