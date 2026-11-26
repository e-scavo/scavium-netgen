package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter435: a sending reservation with a missing journal remains ambiguous
// after reopening the DB. Neither the restart nor the preflight may invent
// evidence that the transaction was never broadcast.
func TestConfirmedPreflight435JournalLossPersistsAcrossReopen(t *testing.T) {
	s, claimID := setupSendingRPC235(t)
	if _, err := s.db.ExecContext(context.Background(), `DELETE FROM signed_transaction_attempts WHERE claim_id=?`, claimID); err == nil {
		t.Fatal("immutable signed journal was deleted")
	}
	var seq int
	var name, dbPath string
	if err := s.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &dbPath); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	other, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := other.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "missing-after-restart-435", LeaseTTL: time.Second, MaxClaims: 1,
	})
	for i := 0; i < 2; i++ {
		if err := cb(context.Background()); err == nil {
			t.Fatal("journal-less sending accepted")
		}
	}
	evidence, err := other.InspectSendingRecoveryEvidence(context.Background())
	if err != nil || len(evidence) != 1 || evidence[0].ClaimID != claimID || evidence[0].Classification == SendingNoJournal {
		t.Fatalf("ambiguous reservation lost: %+v err=%v", evidence, err)
	}
	if rpc.sends != 0 {
		t.Fatal("journal-less restart broadcast")
	}
}

// Iter435: a separate database handle sees the same clean inventory and the
// optional preflight remains non-broadcasting when there is nothing to repair.
// Use a lease sized for full-inventory SQLite inspection: the former one-second
// fixture could expire under CPU contention before its first fence recheck.
func TestConfirmedPreflight435EmptySecondHandle(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var seq int
	var name, dbPath string
	if err := first.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &dbPath); err != nil {
		t.Fatal(err)
	}
	second, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := second.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "empty-second-435", LeaseTTL: 15 * time.Second, MaxClaims: 1,
	})
	if err := cb(context.Background()); err != nil {
		t.Fatalf("clean second handle: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("empty second handle broadcast")
	}
	// A second invocation must release the first lease cleanly and must
	// remain non-broadcasting across consecutive acquisitions.
	if err := cb(context.Background()); err != nil {
		t.Fatalf("clean second handle repeated preflight: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("repeated empty second handle broadcast")
	}
}
