package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// TestSQLiteURI864SubtestIsolation verifies that SQLite's URI parsing does not
// redirect databases whose parent directory includes URI fragment characters.
// Each subtest writes an independent marker and must never see another marker.
func TestSQLiteURI864SubtestIsolation(t *testing.T) {
	const cases = 4
	paths := make([]string, cases)
	for i := 0; i < cases; i++ {
		t.Run("", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "fixture#% space.db")
			s, err := Open(path)
			if err != nil {
				t.Fatalf("open SQLite URI fixture: %v", err)
			}
			defer s.Close()
			if _, err := s.db.ExecContext(context.Background(), `CREATE TABLE IF NOT EXISTS isolation_864 (marker TEXT NOT NULL)`); err != nil {
				t.Fatal(err)
			}
			var existing int
			if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM isolation_864`).Scan(&existing); err != nil {
				t.Fatal(err)
			}
			if existing != 0 {
				t.Fatalf("fixture leaked %d rows from a different subtest", existing)
			}
			if _, err := s.db.ExecContext(context.Background(), `INSERT INTO isolation_864(marker) VALUES (?)`, t.Name()); err != nil {
				t.Fatal(err)
			}
			var marker string
			if err := s.db.QueryRowContext(context.Background(), `SELECT marker FROM isolation_864`).Scan(&marker); err != nil {
				t.Fatal(err)
			}
			if marker != t.Name() {
				t.Fatalf("marker %q, want %q", marker, t.Name())
			}
			paths[i] = path
		})
	}
	for i := 0; i < cases; i++ {
		for j := i + 1; j < cases; j++ {
			if paths[i] == paths[j] {
				t.Fatalf("subtests %d and %d reused database path %q", i, j, paths[i])
			}
		}
	}
}
