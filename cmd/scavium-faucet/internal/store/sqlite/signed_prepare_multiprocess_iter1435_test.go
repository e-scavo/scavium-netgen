package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

// Iter1435: distinct SQLite connections emulate independent faucet processes.
// Only one competing preparation may commit for a claim. The loser must not
// leave a second durable journal row, regardless of lock scheduling.
func TestPrepare1435TwoConnectionsCannotDoubleCommit(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var seq int
	var name, path string
	if err := first.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	signed := signedReconciliationTestTx(t, key)
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('claim-1435',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, store := range []*Store{first, second} {
		wg.Add(1)
		go func(s *Store) {
			defer wg.Done()
			<-start
			results <- s.PrepareSignedTransaction(ctx, "claim-1435", signed.Hash(), raw, signed.Nonce(), sender, 31337)
		}(store)
	}
	close(start)
	wg.Wait()
	close(results)
	success := 0
	for e := range results {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly one durable preparation, got %d", success)
	}
	var n int
	if err := first.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='claim-1435'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("journal cardinality=%d err=%v", n, err)
	}
	// A third process reopening the same file must observe the durable barrier.
	third, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer third.Close()
	if err := third.PrepareSignedTransaction(ctx, "claim-1435", signed.Hash(), raw, signed.Nonce(), sender, 31337); err == nil {
		t.Fatal("third connection bypassed committed journal")
	}
}

// Iter1436: a legacy payout written through a separate SQLite handle must
// block preparation for the same claim even if the signed journal is absent.
func TestPrepare1436CrossConnectionHistoricalTransferBarrier(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var seq int
	var name, path string
	if err := first.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	signed := signedReconciliationTestTx(t, key)
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('claim-1436',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := second.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES ('claim-1436','0x1111111111111111111111111111111111111111111111111111111111111111',?,?,'1','failed','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex(), sender.Hex()); err != nil {
		t.Fatal(err)
	}
	err = first.PrepareSignedTransaction(ctx, "claim-1436", signed.Hash(), raw, signed.Nonce(), sender, 31337)
	if err == nil || !strings.Contains(err.Error(), "historical payout transfer") {
		t.Fatalf("separate connection history bypassed: %v", err)
	}
	var n sql.NullInt64
	if err := second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='claim-1436'`).Scan(&n); err != nil || !n.Valid || n.Int64 != 0 {
		t.Fatalf("unexpected journal %v %v", n, err)
	}
}
