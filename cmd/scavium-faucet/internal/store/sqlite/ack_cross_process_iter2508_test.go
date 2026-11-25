package sqlite

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2508: independent successor connections must not be able to attach an
// already-owned EVM hash to a second claim, even under simultaneous attempts.
// SQLITE_BUSY is an acceptable fail-closed outcome; a successful Ack is not.
func TestAck2508EightIndependentSuccessorsRejectExistingHash(t *testing.T) {
	s := openTempStore(t)
	makeSentClaim624(t, s, "owner-2508")
	var hash, dbPath string
	if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, "owner-2508").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow(`PRAGMA database_list`).Scan(new(int), new(string), &dbPath); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := s.CreateClaim(ctx, testClaim("candidate-2508")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueBatch(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	const n = 8
	var wg sync.WaitGroup
	failures := make(chan error, n)
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			successor, err := Open(dbPath)
			if err != nil {
				failures <- err
				return
			}
			defer successor.Close()
			<-start
			attemptCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			err = successor.Ack(attemptCtx, "candidate-2508", domain.Transaction{Hash: common.HexToHash(hash)})
			failures <- err
		}()
	}
	close(start)
	wg.Wait()
	close(failures)
	for err := range failures {
		if err == nil {
			t.Fatal("a successor acknowledged another claim's payment")
		}
	}
	verify, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer verify.Close()
	var status string
	if err := verify.db.QueryRow(`SELECT status FROM requests WHERE id=?`, "candidate-2508").Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("rejected concurrent ACK changed claim status: %s", status)
	}
	var count int
	if err := verify.db.QueryRow(`SELECT COUNT(*) FROM transactions WHERE request_id=?`, "candidate-2508").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("concurrent ACK inserted %d rows", count)
	}
}
