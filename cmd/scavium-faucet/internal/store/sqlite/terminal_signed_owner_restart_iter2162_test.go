package sqlite

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2162: the signed-payment ownership fence is durable across SQLite
// handles, not an in-memory watcher snapshot. A second process/connection
// must reject terminal settlement of a legacy sent row after restart.
func TestTerminal2162ForeignJournalOwnershipAcrossReopenedStore(t *testing.T) {
	image, err := migratedTestSchemaImage()
	if err != nil {
		t.Fatal(err)
	}
	path := testDatabasePath(t, "foreign-signed-owner.db")
	if err := os.WriteFile(strings.SplitN(path, "?", 2)[0], image, 0600); err != nil {
		t.Fatal(err)
	}
	writer, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	const candidate = "legacy-sent-2162"
	makeSentClaim624(t, writer, candidate)
	var hash string
	if err := writer.db.QueryRowContext(ctx, `SELECT tx_hash FROM transactions WHERE request_id=?`, candidate).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	signedHash, signed, sender := signedFixture93(t, 19)
	const owner = "journal-owner-2162"
	if _, err := writer.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, owner, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	if err := writer.PrepareSignedTransaction(ctx, owner, signedHash, signed, 19, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=?,resolved_at=? WHERE claim_id=?`, "0x"+strings.ToUpper(hash[2:]), time.Now().UTC().Format(time.RFC3339Nano), owner); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err := reader.ConfirmObservedTransaction642(ctx, candidate, common.HexToHash(hash), 10, 21000); err == nil {
		t.Fatal("reopened store settled a payment owned by another signed claim")
	}
	var status, txStatus string
	if err := reader.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, candidate).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := reader.db.QueryRowContext(ctx, `SELECT status FROM transactions WHERE request_id=?`, candidate).Scan(&txStatus); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || txStatus != "sent" {
		t.Fatalf("non-atomic cross-process terminal rejection: %s/%s", status, txStatus)
	}
}
