package sqlite

import (
	"context"
	"errors"
	"io"
	"math/big"
	"strconv"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// recovery913Fixture creates one durable signed payout, then closes its writer.
// Every subsequent actor (including the helper) opens the same on-disk DB.
func recovery913Fixture(t *testing.T) (string, string, string) {
	t.Helper()
	ctx := context.Background()
	seed, claim := setupSendingRPC235(t)
	var path, hash string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := seed.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := seed.Close(); err != nil {
		t.Fatal(err)
	}
	return path, claim, hash
}

func recovery913Canonical(hash string) *reconciliationRPC86 {
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("process-canonical-913")}
	return &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
}

func recovery913Run(t *testing.T, s *Store, rpc *reconciliationRPC86, owner string) error {
	t.Helper()
	return s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: owner, LeaseTTL: 15 * time.Second, MaxClaims: 1})(context.Background())
}

func recovery913Counts(t *testing.T, s *Store, claim string, wantProof, wantUnresolved int) {
	t.Helper()
	var proofs, unresolved int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if proofs != wantProof || unresolved != wantUnresolved {
		t.Fatalf("proofs=%d unresolved=%d; want %d/%d", proofs, unresolved, wantProof, wantUnresolved)
	}
}

// A second OS process holds the fence while the canonical receipt is already
// visible. Canonical evidence alone must not bypass database ownership.
func TestRecovery913CrossProcessFenceBlocksCanonicalConfirmation(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	child, input, output := startFence795Child(t, path, "release")
	generationText := readFence795Marker(t, output, "FENCE795_READY:")
	generation, err := strconv.ParseInt(generationText, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rpc := recovery913Canonical(hash)
	if err := recovery913Run(t, s, rpc, "blocked-913"); err == nil {
		t.Fatal("canonical receipt bypassed child process lease")
	}
	recovery913Counts(t, s, claim, 0, 1)
	if rpc.sends != 0 {
		t.Fatalf("unsafe rebroadcasts: %d", rpc.sends)
	}
	if _, err := io.WriteString(input, "release\n"); err != nil {
		t.Fatal(err)
	}
	readFence795Marker(t, output, "FENCE795_RELEASED")
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	if err := recovery913Run(t, s, rpc, "successor-913"); err != nil {
		t.Fatalf("canonical resolution after process handoff: %v", err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if err := recovery913Run(t, s, rpc, "repeat-913"); err != nil {
		t.Fatalf("idempotent repeat: %v", err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if rpc.sends != 0 {
		t.Fatalf("unsafe rebroadcasts: %d", rpc.sends)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "generation-check-913", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if token.Generation <= generation {
		t.Fatalf("generation failed to advance across process boundary: %d <= %d", token.Generation, generation)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

// Process death leaves the signed attempt pending. Before lease expiry neither
// an RPC outage nor a valid receipt may reconcile it. After expiry, the same
// signed hash can be resolved once, without a new send.
func TestRecovery913CrashedOwnerRequiresExpiryBeforeCanonicalResolution(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	child, _, output := startFence795Child(t, path, "crash-long-914")
	generationText := readFence795Marker(t, output, "FENCE795_READY:")
	generation, err := strconv.ParseInt(generationText, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	canonical := recovery913Canonical(hash)
	if err := recovery913Run(t, s, canonical, "early-913"); err == nil {
		t.Fatal("crashed owner lease was stolen before expiry")
	}
	recovery913Counts(t, s, claim, 0, 1)
	if canonical.sends != 0 {
		t.Fatal("recovery rebroadcast while crashed lease live")
	}
	// Poll the actual durable lease, rather than assuming a fixed sleep is enough.
	deadline := time.Now().Add(20 * time.Second)
	var token *ReconciliationFence
	for {
		token, err = s.AcquireReconciliationFence(context.Background(), "post-crash-913", time.Second)
		if err == nil {
			break
		}
		if err.Error() != "reconciliation fence already held" {
			t.Fatalf("unexpected takeover error: %v", err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("crashed lease never expired: %v", err)
		}
		time.Sleep(25 * time.Millisecond)
	}
	if token.Generation <= generation {
		t.Fatalf("takeover generation %d <= crashed %d", token.Generation, generation)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
	unavailable := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: errors.New("provider unavailable")}
	if err := recovery913Run(t, s, unavailable, "outage-913"); err == nil {
		t.Fatal("RPC outage accepted as confirmation")
	}
	recovery913Counts(t, s, claim, 0, 1)
	if unavailable.sends != 0 {
		t.Fatal("RPC outage caused rebroadcast")
	}
	if err := recovery913Run(t, s, canonical, "canonical-913"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if err := recovery913Run(t, s, canonical, "repeat-913"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if canonical.sends != 0 {
		t.Fatal("canonical recovery caused rebroadcast")
	}
}

// A failed RPC inspection must never convert an unresolved journal entry into
// a proof, even across independent physical reopenings and later retry.
func TestRecovery913RestartedRPCUncertaintyThenCanonical(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	scenarios := []struct {
		name string
		rpc  *reconciliationRPC86
	}{
		{"not-found", &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}},
		{"outage", &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: errors.New("RPC timeout")}},
	}
	for _, scenario := range scenarios {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := recovery913Run(t, s, scenario.rpc, "uncertain-913-"+scenario.name); err == nil {
			s.Close()
			t.Fatalf("%s accepted", scenario.name)
		}
		recovery913Counts(t, s, claim, 0, 1)
		if scenario.rpc.sends != 0 {
			s.Close()
			t.Fatalf("%s rebroadcast", scenario.name)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rpc := recovery913Canonical(hash)
	if err := recovery913Run(t, s, rpc, "final-913"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if rpc.sends != 0 {
		t.Fatal("canonical recovery rebroadcast")
	}
}

// An unrelated process holding a SQLite write lock must not cause a
// confirmation after a bounded/cancelled recovery attempt. The same durable
// signed attempt remains recoverable once contention disappears.
func TestRecovery913CrossProcessWriterLockPreservesPendingJournal(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	child, input, output := startFence795Child(t, path, "lock")
	readFence795Marker(t, output, "FENCE795_LOCKED")
	rpc := recovery913Canonical(hash)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	run := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "locked-913", LeaseTTL: time.Second, MaxClaims: 1})
	result := make(chan error, 1)
	go func() { result <- run(ctx) }()
	<-ctx.Done()
	if _, err := io.WriteString(input, "unlock\n"); err != nil {
		t.Fatal(err)
	}
	readFence795Marker(t, output, "FENCE795_UNLOCKED")
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("cancelled recovery acknowledged confirmation")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancelled recovery did not return")
	}
	recovery913Counts(t, s, claim, 0, 1)
	if rpc.sends != 0 {
		t.Fatal("contended recovery rebroadcast")
	}
	if err := recovery913Run(t, s, rpc, "unlocked-913"); err != nil {
		t.Fatalf("recovery after contention: %v", err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if rpc.sends != 0 {
		t.Fatal("recovery after contention rebroadcast")
	}
}
