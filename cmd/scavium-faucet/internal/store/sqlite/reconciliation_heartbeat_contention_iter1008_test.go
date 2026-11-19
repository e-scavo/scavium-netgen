package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type blockedReceipt1008 struct {
	*reconciliationRPC86
	entered  chan struct{}
	canceled chan struct{}
}

func (r *blockedReceipt1008) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	select {
	case r.entered <- struct{}{}:
	default:
	}
	<-ctx.Done()
	close(r.canceled)
	return nil, ctx.Err()
}

// A blocked RPC must be canceled when a competing SQLite writer prevents
// heartbeat renewal. The unresolved signed attempt remains untouched.
func TestRenewingBatch1008WriterContentionCancelsRPC(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var seq int
	var name, path string
	if err := s.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	rpc := &blockedReceipt1008{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102}, entered: make(chan struct{}, 1), canceled: make(chan struct{})}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, e := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "lock-1008", 600*time.Millisecond, 1)
		result <- e
	}()
	select {
	case <-rpc.entered:
	case <-ctx.Done():
		t.Fatal("RPC never started", ctx.Err())
	}
	conn, err := other.db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err = conn.ExecContext(context.Background(), `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	// The renewal begins at ttl/3 and has ttl/2 to complete. Holding the
	// writer longer than both windows must fail closed, never resume the RPC.
	select {
	case <-rpc.canceled:
	case <-time.After(2 * time.Second):
		_, _ = conn.ExecContext(context.Background(), `ROLLBACK`)
		t.Fatal("RPC was not canceled after heartbeat writer contention")
	}
	if _, err = conn.ExecContext(context.Background(), `ROLLBACK`); err != nil {
		t.Fatal(err)
	}
	select {
	case err = <-result:
		if err == nil || !strings.Contains(err.Error(), "renew reconciliation fence") {
			t.Fatalf("expected heartbeat failure, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("reconciliation did not stop")
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("reconciliation broadcasted payout")
	}
}

// Short contention must not spuriously abort an otherwise valid recovery
// heartbeat. The receipt is deliberately slow enough to require renewal.
func TestRenewingBatch1008TransientWriterContentionCompletes(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var seq int
	var name, path string
	if err := s.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	rpc := &slowReceiptRPC352{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}, delay: 1400 * time.Millisecond}
	conn, err := other.db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// The heartbeat first ticks at 300 ms. Lock during that first tick, then
	// release early enough for its bounded renewal retry to succeed.
	done := make(chan error, 1)
	go func() {
		_, e := s.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), rpc, 3, "short-lock-1008", 900*time.Millisecond, 1)
		done <- e
	}()
	time.Sleep(150 * time.Millisecond)
	if _, err = conn.ExecContext(context.Background(), `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if _, err = conn.ExecContext(context.Background(), `ROLLBACK`); err != nil {
		t.Fatal(err)
	}
	select {
	case err = <-done:
		if err != nil {
			t.Fatalf("transient contention aborted heartbeat: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("reconciliation hung")
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
