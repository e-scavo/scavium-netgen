package sqlite

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// Iter2208-2210: an AFTER trigger can undo or corrupt a successful retry
// UPDATE without changing RowsAffected. No chain calls are made.
func TestFail2208AfterTriggerRollbackAndRetry(t *testing.T) {
	for _, terminal := range []bool{false, true} {
		for _, corruption := range []string{"status", "retry_count", "next_attempt_at", "reason"} {
			t.Run(fmt.Sprintf("terminal=%v/%s", terminal, corruption), func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				ctx := context.Background()
				id := "fail-postcondition-2208"
				past := formatTime(time.Now().UTC().Add(-time.Minute))
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?)`, id, "0x0000000000000000000000000000000000001234", "1", "sending", past, past); err != nil {
					t.Fatal(err)
				}
				target := "queued"
				maxRetries := 2
				if terminal {
					target = "failed"
					maxRetries = 1
				}
				change := map[string]string{"status": "status='sending'", "retry_count": "retry_count=0", "next_attempt_at": "next_attempt_at=NULL", "reason": "reason='tampered'"}[corruption]
				if terminal && corruption == "next_attempt_at" {
					change = "next_attempt_at='2099-01-01T00:00:00Z'"
				}
				trigger := fmt.Sprintf(`CREATE TRIGGER undo_fail_2208 AFTER UPDATE OF status ON requests WHEN NEW.status='%s' BEGIN UPDATE requests SET %s WHERE id=NEW.id; END`, target, change)
				if _, err := s.db.ExecContext(ctx, trigger); err != nil {
					t.Fatal(err)
				}
				if err := s.Fail(ctx, id, "retry", maxRetries); err == nil {
					t.Fatal("accepted silently corrupted failed-send transition")
				}
				var status string
				var retries int
				var reason string
				if err := s.db.QueryRowContext(ctx, `SELECT status,retry_count,COALESCE(reason,'') FROM requests WHERE id=?`, id).Scan(&status, &retries, &reason); err != nil {
					t.Fatal(err)
				}
				if status != "sending" || retries != 0 || reason != "" {
					t.Fatalf("partial commit: %s %d %q", status, retries, reason)
				}
				if _, err := s.db.ExecContext(ctx, `DROP TRIGGER undo_fail_2208`); err != nil {
					t.Fatal(err)
				}
				if err := s.Fail(ctx, id, "retry", maxRetries); err != nil {
					t.Fatalf("retry after fault removed: %v", err)
				}
			})
		}
	}
}

// Iter2209: a BEFORE trigger can ignore a guarded retry UPDATE without
// producing an SQL error. No release or partial write may be committed.
func TestFail2209RejectsTriggerInsertedPayoutEvidence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "fail-evidence-2209"
	past := formatTime(time.Now().UTC().Add(-time.Minute))
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?)`, id, "0x0000000000000000000000000000000000001234", "1", "sending", past, past); err != nil {
		t.Fatal(err)
	}
	// An ignored UPDATE is another SQLite success-without-persistence case.
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ignore_fail_2209 BEFORE UPDATE OF status ON requests WHEN OLD.status='sending' BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Fail(ctx, id, "retry", 2); err == nil {
		t.Fatal("accepted ignored failed-send transition")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("changed state after ignored update: %s", status)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ignore_fail_2209`); err != nil {
		t.Fatal(err)
	}
	if err := s.Fail(ctx, id, "retry", 2); err != nil {
		t.Fatal(err)
	}
}
