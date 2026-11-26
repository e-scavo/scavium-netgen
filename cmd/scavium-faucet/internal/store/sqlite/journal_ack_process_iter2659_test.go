package sqlite

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2659: exercise the actual SQLite journal across independent OS processes.
// The child exits after durable preparation (the pre-RPC crash boundary). A
// successor must neither prepare a competing payout nor release the reservation.
func TestJournal2659PreparedChildBlocksSuccessorUntilAck(t *testing.T) {
	image, err := migratedTestSchemaImage()
	if err != nil {
		t.Fatal(err)
	}
	path := testDatabasePath(t, "journal-process-2659.db")
	if err := os.WriteFile(strings.SplitN(path, "?", 2)[0], image, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const id = "journal-process-2659"
	if _, err = s.db.ExecContext(context.Background(), `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestJournal2659Child$")
	child.Env = append(os.Environ(), "SCAVIUM_JOURNAL_2659_CHILD=1", "SCAVIUM_JOURNAL_2659_PATH="+path)
	if out, err := child.CombinedOutput(); err != nil {
		t.Fatalf("prepare child: %v %s", err, out)
	}
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	hash, raw, sender := signedFixture93(t, 12)
	if err = successor.PrepareSignedTransaction(context.Background(), "competitor-2659", hash, raw, 12, sender, 31337); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("successor bypassed journal: %v", err)
	}
	var status string
	if err = successor.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("prepared reservation released: %s", status)
	}
	var committedHash string
	if err = successor.db.QueryRowContext(context.Background(), `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&committedHash); err != nil {
		t.Fatal(err)
	}
	durableHash := common.HexToHash(committedHash)
	if err = successor.Ack(context.Background(), id, domain.Transaction{Hash: durableHash}); err != nil {
		t.Fatalf("ACK after process exit: %v", err)
	}
	if err = successor.Ack(context.Background(), id, domain.Transaction{Hash: durableHash}); err == nil {
		t.Fatal("duplicate ACK accepted")
	}
	var transactions, unresolved int
	if err = successor.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&transactions); err != nil {
		t.Fatal(err)
	}
	if err = successor.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if transactions != 1 || unresolved != 0 {
		t.Fatalf("incorrect durable resolution: tx=%d unresolved=%d", transactions, unresolved)
	}
}

func TestJournal2659Child(t *testing.T) {
	if os.Getenv("SCAVIUM_JOURNAL_2659_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_JOURNAL_2659_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 12)
	if err = s.PrepareSignedTransaction(context.Background(), "journal-process-2659", hash, raw, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
}

// Iter2660: after the successor has committed an ACK (representing a separately
// verified broadcast), a third independent process must observe exactly one
// transaction and no unresolved signed attempt. This is persistence coverage,
// not a substitute for canonical RPC confirmation.
func TestJournal2660ThirdProcessObservesCommittedAck(t *testing.T) {
	image, err := migratedTestSchemaImage()
	if err != nil {
		t.Fatal(err)
	}
	path := testDatabasePath(t, "journal-process-2660.db")
	if err = os.WriteFile(strings.SplitN(path, "?", 2)[0], image, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const id = "journal-process-2660"
	if _, err = s.db.ExecContext(context.Background(), `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 13)
	if err = s.PrepareSignedTransaction(context.Background(), id, hash, raw, 13, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(context.Background(), id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestJournal2660Child$")
	child.Env = append(os.Environ(), "SCAVIUM_JOURNAL_2660_CHILD=1", "SCAVIUM_JOURNAL_2660_PATH="+path)
	if out, err := child.CombinedOutput(); err != nil {
		t.Fatalf("independent restart failed: %v %s", err, out)
	}
}

func TestJournal2660Child(t *testing.T) {
	if os.Getenv("SCAVIUM_JOURNAL_2660_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_JOURNAL_2660_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const id = "journal-process-2660"
	var status string
	var txCount, unresolved int
	if err = s.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&txCount); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || txCount != 1 || unresolved != 0 {
		t.Fatalf("restart observed inconsistent ACK: status=%s tx=%d unresolved=%d", status, txCount, unresolved)
	}
}
