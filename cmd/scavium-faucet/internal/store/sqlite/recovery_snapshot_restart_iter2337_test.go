package sqlite

import (
	"context"
	"testing"
)

// Iter2337-2340: the bounded recovery reader must not trade durable integrity
// for a small batch limit. Each check uses a fresh SQLite connection so the
// result is independent of in-process cached state.
func TestRecovery2337To2340BoundedSnapshotRestartIntegrity(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mutation string
	}{
		{"2337-malformed-unresolved-bytes", `UPDATE signed_transaction_attempts SET signed_tx=x'010203' WHERE resolved_at IS NULL`},
		{"2338-malformed-resolved-history", `UPDATE signed_transaction_attempts SET resolved_at='1999-01-02T00:00:00Z' WHERE resolved_at IS NULL`},
		{"2339-invalid-preparation-storage-class", `UPDATE signed_transaction_attempts SET prepared_at=CAST(prepared_at AS BLOB) WHERE resolved_at IS NULL`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := setupSendingRPC235(t)
			ctx := context.Background()
			var path string
			if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			// Versioned journals are immutable. Reject the corruption at the
			// write boundary instead of expecting a corrupt persisted row.
			if _, err := s.db.ExecContext(ctx, tc.mutation); err == nil {
				t.Fatal("journal corruption unexpectedly accepted")
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			if attempts, err := reopened.listUnresolvedSignedAttemptsLimited323(ctx, 1); err != nil || len(attempts) != 1 {
				t.Fatalf("bounded reader lost intact journal: %+v %v", attempts, err)
			}
			if attempts, err := reopened.ListUnresolvedSignedAttempts(ctx); err != nil || len(attempts) != 1 {
				t.Fatalf("unbounded reader lost intact journal: %+v %v", attempts, err)
			}
			var count int
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&count); err != nil || count != 1 {
				t.Fatalf("journal changed: count=%d err=%v", count, err)
			}
		})
	}
	t.Run("2340-canceled-snapshot", func(t *testing.T) {
		s, _ := setupSendingRPC235(t)
		defer s.Close()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 1); err == nil {
			t.Fatal("bounded reader accepted canceled context")
		}
		if _, err := s.ListUnresolvedSignedAttempts(ctx); err == nil {
			t.Fatal("unbounded reader accepted canceled context")
		}
		var count int
		if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("canceled read modified journal: %d", count)
		}
	})
}
