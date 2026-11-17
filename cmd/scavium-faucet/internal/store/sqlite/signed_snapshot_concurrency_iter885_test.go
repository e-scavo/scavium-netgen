package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// A WAL snapshot must not mix a journal inventory read with a concurrent
// resolution committed by another connection. This checks the actual SQLite
// isolation property relied on by the recovery readers, not merely a fixture.
func TestSignedSnapshot885ConcurrentResolutionIsStable(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('snapshot885',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 885)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('snapshot885',?,?,?,?,31337,'2026-01-01T00:00:00Z')`, hash.Hex(), signed, 885, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	// Force the read transaction to acquire its snapshot before the writer runs.
	snapshot, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Rollback()
	var initial int
	if err := snapshot.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&initial); err != nil || initial != 1 {
		t.Fatalf("initial snapshot: %d %v", initial, err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='snapshot885'`)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("concurrent resolution: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("WAL writer blocked by recovery read snapshot")
	}
	var stable int
	if err := snapshot.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&stable); err != nil || stable != 1 {
		t.Fatalf("snapshot changed after concurrent commit: %d %v", stable, err)
	}
	if err := snapshot.Commit(); err != nil {
		t.Fatal(err)
	}
	fresh, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || fresh != 0 {
		t.Fatalf("fresh recovery snapshot: count=%d err=%v", fresh, err)
	}
}

// Concurrent recovery readers must return a consistent inventory or a
// documented SQLite error, never invent a partially decoded signed attempt.
func TestSignedSnapshot885ParallelRecoveryReaders(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	errors := make(chan error, 24)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				count, err := s.UnresolvedSignedTransactionCount(ctx)
				if err != nil {
					errors <- err
					return
				}
				if count != 0 {
					errors <- fmt.Errorf("unexpected count %d", count)
					return
				}
				entries, err := s.ListUnresolvedSignedAttempts(ctx)
				if err != nil {
					errors <- err
					return
				}
				if len(entries) != 0 {
					errors <- fmt.Errorf("unexpected entries %d", len(entries))
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
}
