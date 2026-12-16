package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestQueue6572_1ActualSnapshotRollbackWitness(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "snapshot.sqlite")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(100)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("CREATE TABLE probe(n INTEGER); INSERT INTO probe VALUES(1)"); err != nil {
		t.Fatal(err)
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var n int
	if err = tx.QueryRow("SELECT n FROM probe").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err = db.Exec("UPDATE probe SET n=2"); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec("UPDATE probe SET n=3")
	if code := queueBusyCode6572_1(err); code != 517 {
		t.Fatalf("actual snapshot code=%d err=%v", code, err)
	}
	if code := queueBusyCode6572_1(errors.Join(err, errors.New("other failure"))); code != 0 {
		t.Fatal("mixed error accepted")
	}
	commit := false
	result := fmt.Errorf("update: %w", err)
	finishQueueTx6572_1(conn, tx, domain.QueueRecover6572_1, &commit, &result)
	marked, ok := result.(*domain.QueueContention6572_1)
	if !ok || marked.Code() != 517 || marked.Stage() != domain.QueueRecover6572_1 {
		t.Fatalf("missing witness %v", result)
	}
	if err = conn.QueryRowContext(ctx, "SELECT n FROM probe").Scan(&n); err != nil || n != 2 {
		t.Fatalf("rollback failed %d %v", n, err)
	}
}

// A rollback-journal reader can force COMMIT itself to fail with BUSY.
// This deliberately uses DELETE only in a private driver fixture, to exercise
// the commit-error path deterministically; the production WAL DSN is unchanged.
func TestQueue6572_1CommitBusyIsFatalAndConnectionDiscarded(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "commit.sqlite")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(DELETE)&_pragma=busy_timeout(75)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("CREATE TABLE probe(n INTEGER); INSERT INTO probe VALUES(1)"); err != nil {
		t.Fatal(err)
	}
	reader, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Rollback()
	var n int
	if err = reader.QueryRow("SELECT n FROM probe").Scan(&n); err != nil {
		t.Fatal(err)
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec("UPDATE probe SET n=2"); err != nil {
		t.Fatal(err)
	}
	result := tx.Commit()
	if code := queueBusyCode6572_1(result); code != 5 {
		t.Fatalf("expected actual commit BUSY, code=%d err=%v", code, result)
	}
	commit := true
	finishQueueTx6572_1(conn, tx, domain.QueueReserve6572_1, &commit, &result)
	if _, ok := result.(*domain.QueueContention6572_1); ok {
		t.Fatal("ambiguous commit was marked replayable")
	}
	if err = conn.Raw(func(any) error { return nil }); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("connection not discarded: %v", err)
	}
	if err = reader.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT n FROM probe").Scan(&n); err != nil || n != 1 {
		t.Fatalf("failed commit escaped %d %v", n, err)
	}
}

func TestQueue6572_1NoLockedOrUnknownCodeWitness(t *testing.T) {
	cause := errors.New("fixture")
	for _, code := range []int{6, 262, 518, 19, 11, 0, 999, 1} {
		if err := domain.NewQueueContention6572_1(domain.QueueRecover6572_1, code, cause); err != cause {
			t.Fatalf("unsafe code %d", code)
		}
	}
	for _, code := range []int{5, 261, 517, 773} {
		err := domain.NewQueueContention6572_1(domain.QueueReserve6572_1, code, cause)
		if marked, ok := err.(*domain.QueueContention6572_1); !ok || marked.Code() != code || !errors.Is(err, cause) {
			t.Fatalf("missing code %d", code)
		}
	}
}
