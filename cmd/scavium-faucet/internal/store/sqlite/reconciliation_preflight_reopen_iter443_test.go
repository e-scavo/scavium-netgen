package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

// Iter443: the replay guard must survive reopening the physical SQLite file.
func TestConfirmedPreflight443ReopenResolvedValidatedHistory(t *testing.T) {
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=prepared_at WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='validated' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	var seq int
	var name, path string
	if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := reopened.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "reopen-replay-443", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(ctx); err == nil {
		t.Fatal("reopened validated signed history accepted")
	}
	var status string
	if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "validated" || rpc.sends != 0 {
		t.Fatalf("unsafe reopened state %s sends=%d", status, rpc.sends)
	}
}
