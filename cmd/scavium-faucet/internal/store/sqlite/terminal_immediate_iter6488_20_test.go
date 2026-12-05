package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// A reader holding a DEFERRED snapshot does not reserve the WAL writer slot.
// A second connection can commit a fence heartbeat before the first UPDATE,
// producing SQLITE_BUSY_SNAPSHOT on every watcher poll. BEGIN IMMEDIATE must
// reserve the slot before the first evidence SELECT, not after it.
func TestTerminal6488_20ReservesWriterBeforeReadingReceiptEvidence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	const id = "terminal-6488-20-concurrency"
	makeSentClaim624(t, s, id)

	if _, err := s.db.Exec(`CREATE TABLE terminal_6488_20_writer (x INTEGER)`); err != nil {
		t.Fatal(err)
	}
	writer, err := s.db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.ExecContext(context.Background(), `PRAGMA busy_timeout=100`); err != nil {
		t.Fatal(err)
	}

	var h string
	if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&h); err != nil {
		t.Fatal(err)
	}
	receiptHash := common.HexToHash(h)

	reachedRead := make(chan struct{})
	releaseRead := make(chan struct{})
	done := make(chan error, 1)
	ctx := context.WithValue(context.Background(), terminalReadCheckpointKey6488_20{}, func() {
		close(reachedRead)
		<-releaseRead
	})
	go func() { done <- s.ConfirmObservedTransaction642(ctx, id, receiptHash, 8980223, 21000) }()

	select {
	case <-reachedRead:
	case <-time.After(5 * time.Second):
		close(releaseRead)
		t.Fatal("terminal read checkpoint never reached")
	}
	// Any competing writer must wait for the receipt-bound transition to
	// commit or rollback; otherwise a stale WAL snapshot can be committed.
	_, blockedErr := writer.ExecContext(context.Background(), `INSERT INTO terminal_6488_20_writer(x) VALUES(1)`)
	close(releaseRead)
	var coded interface{ Code() int }
	if blockedErr == nil || !errors.As(blockedErr, &coded) || coded.Code()&0xff != 5 {
		t.Fatalf("competing writer not blocked by terminal BEGIN IMMEDIATE: %v", blockedErr)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("terminal confirmation after writer conflict: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("terminal transition never finished")
	}
	if _, err := writer.ExecContext(context.Background(), `INSERT INTO terminal_6488_20_writer(x) VALUES(2)`); err != nil {
		t.Fatalf("write slot not released after commit: %v", err)
	}
	var claimStatus, txStatus string
	var block int64
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&claimStatus); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow(`SELECT status, block_number FROM transactions WHERE request_id=?`, id).Scan(&txStatus, &block); err != nil {
		t.Fatal(err)
	}
	if claimStatus != "confirmed" || txStatus != "confirmed" || block != 8980223 {
		t.Fatalf("non-atomic confirmation: claim=%s tx=%s block=%d", claimStatus, txStatus, block)
	}
}

func TestTerminal6488_20WaitsForBriefCompetingWriterThenConfirms(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	const id = "terminal-6488-20-release"
	makeSentClaim624(t, s, id)
	var hash string
	if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}

	competing, err := s.db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer competing.Close()
	if _, err := competing.ExecContext(context.Background(), `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 8980223, 21000)
	}()
	select {
	case err := <-done:
		t.Fatalf("terminal transition bypassed competing writer: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	if _, err := competing.ExecContext(context.Background(), `COMMIT`); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("transition did not proceed once writer released: %v", err)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("writer release did not allow terminal confirmation")
	}
}

func TestTerminal6488_20WrongHashRollsBackAndReleasesWriter(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	const id = "terminal-6488-20-mismatch"
	makeSentClaim624(t, s, id)
	err := s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash("0x1234"), 8980223, 21000)
	if err == nil || !strings.Contains(err.Error(), "receipt hash differs") {
		t.Fatalf("mismatch accepted or misclassified: %v", err)
	}
	var req, tx string
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&req); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id=?`, id).Scan(&tx); err != nil {
		t.Fatal(err)
	}
	if req != "sent" || tx != "sent" {
		t.Fatalf("rollback lost sent rows: %s %s", req, tx)
	}
	var hash string
	if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 8980223, 21000); err != nil {
		t.Fatalf("writer slot leaked after rollback: %v", err)
	}
	if err := s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 8980223, 21000); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second confirmation should fail closed: %v", err)
	}
}

func TestTerminal6488_20RevertedReceiptUsesImmediateAndPreservesIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	const id = "terminal-6488-20-revert"
	makeSentClaim624(t, s, id)
	var hash string
	if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := s.FailObservedTransaction642(context.Background(), id, common.HexToHash(hash), "on-chain reverted"); err != nil {
		t.Fatalf("failed receipt transition: %v", err)
	}
	var req, tx, persistedHash string
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&req); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow(`SELECT status, tx_hash FROM transactions WHERE request_id=?`, id).Scan(&tx, &persistedHash); err != nil {
		t.Fatal(err)
	}
	if req != "failed" || tx != "failed" || !strings.EqualFold(hash, persistedHash) {
		t.Fatalf("reverted transition failed to preserve receipt identity: %s %s %s", req, tx, persistedHash)
	}
}

// Prove the old DEFERRED read->write sequence is vulnerable in modernc SQLite
// itself. This is diagnostic only: production uses BEGIN IMMEDIATE above.
func TestTerminal6488_20DeferredReadWritePromotionReproducesSQLiteBusy(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	const id = "terminal-6488-20-old-deferred"
	makeSentClaim624(t, s, id)
	if _, err := s.db.Exec(`CREATE TABLE terminal_6488_20_probe (id INTEGER)`); err != nil {
		t.Fatal(err)
	}
	deferred, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer deferred.Rollback()
	var status string
	if err := deferred.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sent" {
		t.Fatalf("bad test baseline %q", status)
	}
	// Independent writer commits to WAL after the deferred transaction's
	// snapshot is opened, but before it can promote its snapshot to writer.
	if _, err := s.db.Exec(`INSERT INTO terminal_6488_20_probe(id) VALUES(1)`); err != nil {
		t.Fatalf("competing WAL commit: %v", err)
	}
	_, err = deferred.ExecContext(context.Background(), `UPDATE requests SET status='confirmed' WHERE id=?`, id)
	var coded interface{ Code() int }
	if err == nil || !errors.As(err, &coded) || coded.Code()&0xff != 5 {
		t.Fatalf("expected old deferred snapshot upgrade to reject with SQLite BUSY; err=%v", err)
	}
}
