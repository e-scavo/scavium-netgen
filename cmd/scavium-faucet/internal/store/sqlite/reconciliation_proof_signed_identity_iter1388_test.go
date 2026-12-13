package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

// seedHistoricalGuardedRows6569_6 prepares rows that a current writer cannot
// create. Only the private test database loses the explicitly named guards;
// their exact captured DDL is restored in the same transaction before readers
// inspect the historical rows. All other schema constraints stay active.
func seedHistoricalGuardedRows6569_6(t *testing.T, s *Store, guards []string, seed func(*sql.Tx)) {
	t.Helper()
	ctx := context.Background()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ddls := make([]string, len(guards))
	for i, guard := range guards {
		if err := tx.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?`, guard).Scan(&ddls[i]); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, `DROP TRIGGER "`+strings.ReplaceAll(guard, `"`, `""`)+`"`); err != nil {
			t.Fatal(err)
		}
	}
	seed(tx)
	for i, guard := range guards {
		if _, err := tx.ExecContext(ctx, ddls[i]); err != nil {
			t.Fatalf("restore guard %s: %v", guard, err)
		}
		var restored string
		if err := tx.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?`, guard).Scan(&restored); err != nil {
			t.Fatal(err)
		}
		if restored != ddls[i] {
			t.Fatalf("restored guard %s DDL differs from the original", guard)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// A rejected live mutation is asserted separately from the reader's rejection
// of the historical row, so SQL immutability cannot replace reader coverage.
func seedHistoricalSignedMutation6569_6(t *testing.T, s *Store, query string, args ...any) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, query, args...); err == nil || !strings.Contains(err.Error(), "signed journal identity is immutable") {
		t.Fatalf("current identity guard did not reject mutation: %v", err)
	}
	seedHistoricalGuardedRows6569_6(t, s, []string{"signed_attempt_identity_immutable_2586"}, func(tx *sql.Tx) {
		result, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			t.Fatalf("seed historical journal mutation: %v", err)
		}
		if rows, err := result.RowsAffected(); err != nil || rows != 1 {
			t.Fatalf("seed changed %d rows, want one: %v", rows, err)
		}
	})
}

// Iter1386-1388: a valid historical confirmation cannot survive a detached
// signed payload or a forged journal identity, even if its persisted tx_hash
// and all terminal confirmation fields remain untouched.
func TestProofReader1388RejectsSignedJournalCorruption(t *testing.T) {
	cases := []struct{ name, query string }{
		{"payload", `UPDATE signed_transaction_attempts SET signed_tx=X'01020304'`},
		{"nonce", `UPDATE signed_transaction_attempts SET nonce=nonce+1`},
		{"chain", `UPDATE signed_transaction_attempts SET chain_id=chain_id+1`},
		{"sender", `UPDATE signed_transaction_attempts SET sender_address='0x1111111111111111111111111111111111111111'`},
		{"prepared_invalid", `UPDATE signed_transaction_attempts SET prepared_at='not-rfc3339'`},
		{"prepared_future", `UPDATE signed_transaction_attempts SET prepared_at='2999-01-01T00:00:00Z'`},
		{"payload_type", `UPDATE signed_transaction_attempts SET signed_tx=CAST(signed_tx AS TEXT)`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupConfirmedProof317(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.LoadFencedConfirmationProof(ctx, claim); err != nil {
				t.Fatalf("valid baseline: %v", err)
			}
			seedHistoricalSignedMutation6569_6(t, s, tc.query+" WHERE claim_id=?", claim)
			if proof, err := s.LoadFencedConfirmationProof(ctx, claim); err == nil || proof != nil {
				t.Fatalf("accepted detached signed journal: %+v, %v", proof, err)
			}
		})
	}
}
