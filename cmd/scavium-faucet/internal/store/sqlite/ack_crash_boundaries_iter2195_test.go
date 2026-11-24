package sqlite

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2195: an acknowledged signed payout must survive process-state loss;
// a restarted worker cannot acknowledge it again or reopen its journal.
func TestAck2195CommittedRestartRejectsReplay(t *testing.T) {
	ctx := context.Background()
	image, err := migratedTestSchemaImage()
	if err != nil {
		t.Fatal(err)
	}
	path := testDatabasePath(t, "ack-commit-2195.db")
	if err = os.WriteFile(strings.SplitN(path, "?", 2)[0], image, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const id = "ack-commit-2195"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err = s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("committed payout replay acknowledged")
	}
	var status string
	var transactions, resolved int
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&transactions); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || transactions != 1 || resolved != 1 {
		t.Fatalf("replay damaged committed payout: %s %d %d", status, transactions, resolved)
	}
}

// Iter2196: transaction insertion is not a commit boundary. If SQLite
// rejects the insert, the reservation and signed journal must remain pending.
func TestAck2196TransactionInsertFailureRollsBackJournal(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	const id = "ack-insert-2196"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail_ack_insert_2196 BEFORE INSERT ON transactions BEGIN SELECT RAISE(ABORT,'injected transaction insert failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("insert failure accepted")
	}
	var status string
	var transactions, unresolved int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&transactions); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || transactions != 0 || unresolved != 1 {
		t.Fatalf("partial insert failure: %s %d %d", status, transactions, unresolved)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fail_ack_insert_2196`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
}

// Iter2197: separate store handles share only SQLite durable state. Concurrent
// acknowledgements must have one winner and leave no unresolved journal.
func TestAck2197TwoStoreHandlesExactlyOnce(t *testing.T) {
	ctx := context.Background()
	image, err := migratedTestSchemaImage()
	if err != nil {
		t.Fatal(err)
	}
	path := testDatabasePath(t, "ack-crosshandle-2197.db")
	if err = os.WriteFile(strings.SplitN(path, "?", 2)[0], image, 0600); err != nil {
		t.Fatal(err)
	}
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	const id = "ack-crosshandle-2197"
	if _, err = first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err = first.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	out := make(chan error, 2)
	var wg sync.WaitGroup
	for _, s := range []*Store{first, second} {
		wg.Add(1)
		go func(s *Store) { defer wg.Done(); <-start; out <- s.Ack(ctx, id, domain.Transaction{Hash: hash}) }(s)
	}
	close(start)
	wg.Wait()
	close(out)
	success := 0
	for err := range out {
		if err == nil {
			success++
		} else if errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	}
	if success != 1 {
		t.Fatalf("expected one winner across handles, got %d", success)
	}
	var status string
	var rows, resolved int
	if err = second.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if err = second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || rows != 1 || resolved != 1 {
		t.Fatalf("cross-handle mismatch: %s %d %d", status, rows, resolved)
	}
}
