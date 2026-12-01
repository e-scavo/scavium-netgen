package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter5161: independent recovery operators may compete for the same durable
// journal after restart. Exactly one successful canonical resolution is allowed;
// the loser must never rebroadcast or duplicate the observation.
func TestRecovery5161CompetingOperatorChild(t *testing.T) {
	if os.Getenv("SCAVIUM_5161_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_5161_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := os.Getenv("SCAVIUM_5161_CLAIM")
	var hash string
	if err := s.db.QueryRowContext(context.Background(), `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	chainID := int64(31337)
	if os.Getenv("SCAVIUM_5161_BAD_CHAIN") == "1" {
		chainID = 1
	}
	rpc := &reconciliationRPC86{chainID: chainID, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	summary, err := s.ReconcileConfirmedSignedTransactionsOnce345(context.Background(), rpc, 3, "competing-"+os.Getenv("SCAVIUM_5161_ID"), time.Minute, 1)
	// The other operator may own the fence. Both outcomes are safe; durable
	// postconditions are checked by the parent after all processes exit.
	if os.Getenv("SCAVIUM_5161_BAD_CHAIN") == "1" && summary.Resolved != 0 {
		t.Fatal("wrong-network operator unexpectedly resolved a claim")
	}
	if rpc.sends != 0 {
		t.Fatalf("unexpected broadcast: %d", rpc.sends)
	}
	if err != nil {
		t.Logf("operator deferred to competing lease: %v", err)
	}
}

func TestRecovery5162CompetingOperatorsSingleDurableResolution(t *testing.T) {
	s, id := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	const workers = 4
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery5161CompetingOperatorChild$")
			cmd.Env = append(os.Environ(), "SCAVIUM_5161_CHILD=1", "SCAVIUM_5161_DB="+path, "SCAVIUM_5161_CLAIM="+id, fmt.Sprintf("SCAVIUM_5161_ID=%d", n))
			if out, err := cmd.CombinedOutput(); err != nil {
				errs <- fmt.Errorf("operator %d: %w: %s", n, err, out)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if t.Failed() {
		return
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var status string
	if err := reopened.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" {
		t.Fatalf("expected confirmed, got %q", status)
	}
	var unresolved, observations int
	if err := reopened.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRow(`SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observations); err != nil {
		t.Fatal(err)
	}
	if unresolved != 0 || observations != 1 {
		t.Fatalf("duplicate or incomplete resolution: unresolved=%d observations=%d", unresolved, observations)
	}
}

// Iter5165: a misconfigured operator must not poison a healthy concurrent
// recovery. Each process owns its own RPC identity and SQLite connection;
// the shared durable fence prevents two successful resolutions.
func TestRecovery5165MixedNetworkOperatorsSingleResolution(t *testing.T) {
	s, id := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	const workers = 4
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery5161CompetingOperatorChild$")
			env := append(os.Environ(), "SCAVIUM_5161_CHILD=1", "SCAVIUM_5161_DB="+path, "SCAVIUM_5161_CLAIM="+id, fmt.Sprintf("SCAVIUM_5161_ID=%d", n))
			if n == 0 {
				env = append(env, "SCAVIUM_5161_BAD_CHAIN=1")
			} else {
				env = append(env, "SCAVIUM_5161_BAD_CHAIN=0")
			}
			cmd.Env = env
			if out, err := cmd.CombinedOutput(); err != nil {
				errs <- fmt.Errorf("operator %d: %w: %s", n, err, out)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if t.Failed() {
		return
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var status string
	if err := reopened.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	var unresolved, observations int
	if err := reopened.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRow(`SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observations); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || unresolved != 0 || observations != 1 {
		t.Fatalf("mixed-network recovery: status=%q unresolved=%d observations=%d", status, unresolved, observations)
	}
}
