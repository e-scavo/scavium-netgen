package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter438: a second SQLite handle must not treat a detached unresolved journal
// as an empty recovery inventory, even after the first handle has closed.
func TestConfirmedPreflight438DetachedJournalSurvivesReopen(t *testing.T) {
	first, id := setupSendingRPC235(t)
	if _, err := first.db.ExecContext(context.Background(), `UPDATE requests SET status='failed' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	var seq int
	var name, path string
	if err := first.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := second.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "detached-reopen-438", LeaseTTL: time.Second, MaxClaims: 1})
	for i := 0; i < 2; i++ {
		if err := cb(context.Background()); err == nil {
			t.Fatal("reopened detached journal accepted")
		}
	}
	count, err := second.UnresolvedSignedTransactionCount(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("journal changed after reopen: count=%d err=%v", count, err)
	}
	if rpc.sends != 0 {
		t.Fatal("reopened detached journal triggered broadcast")
	}
}
