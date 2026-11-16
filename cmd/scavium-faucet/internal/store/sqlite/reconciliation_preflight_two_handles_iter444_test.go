package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

// Iter444: two independent handles must reject the same durable replay risk.
func TestConfirmedPreflight444TwoHandlesRejectResolvedReceivedHistory(t *testing.T) {
	first, id := setupSendingRPC235(t)
	defer first.Close()
	ctx := context.Background()
	if _, err := first.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=prepared_at WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `UPDATE requests SET status='received' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	var seq int
	var name, path string
	if err := first.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	for i, s := range []*Store{first, second} {
		cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "two-handles-replay-444", LeaseTTL: time.Second, MaxClaims: 1})
		if err := cb(ctx); err == nil {
			t.Fatalf("handle %d accepted replay", i)
		}
	}
	var status string
	if err := second.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "received" || rpc.sends != 0 {
		t.Fatalf("unsafe shared state %s sends=%d", status, rpc.sends)
	}
}
