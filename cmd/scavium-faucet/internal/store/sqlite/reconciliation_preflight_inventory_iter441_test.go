package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter441: a journal-less sending reservation is ambiguous even after a
// separate SQLite connection is opened; neither handle may clear it.
func TestConfirmedPreflight441JournalLessTwoHandles(t *testing.T) {
	first, id := setupSendingRPC235(t)
	defer first.Close()
	if _, err := first.db.ExecContext(context.Background(), `DELETE FROM signed_transaction_attempts WHERE claim_id=?`, id); err == nil {
		t.Fatal("immutable signed journal unexpectedly deleted")
	}
	var seq int
	var name, path string
	if err := first.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	for i, s := range []*Store{first, second} {
		cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "two-handles-441", LeaseTTL: time.Second, MaxClaims: 1})
		if err := cb(context.Background()); err == nil {
			t.Fatalf("handle %d accepted unresolved broadcast", i)
		}
	}
	var status string
	if err := second.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || rpc.sends != 0 {
		t.Fatalf("unsafe state: status=%s sends=%d", status, rpc.sends)
	}
}
