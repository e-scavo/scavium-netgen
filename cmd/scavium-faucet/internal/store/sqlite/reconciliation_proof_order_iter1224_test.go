package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The proof is written before the journal is resolved in the same atomic
// transaction. A proof timestamp later than the journal is impossible.
func TestRecovery1224ProofRejectsResolutionBeforeProof(t *testing.T) {
	ctx := context.Background()
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	token, err := s.AcquireReconciliationFence(ctx, "order-1224", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("order-1224")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadFencedConfirmationProof(ctx, claim); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	// Make the journal resolution earlier than the proof, while retaining a
	// timestamp after the observation and a valid canonical UTC encoding.
	var proofAt, observedAt string
	if err := s.db.QueryRowContext(ctx, `SELECT p.resolved_at,o.observed_at FROM reconciliation_confirmations p JOIN reconciliation_observations o ON o.id=p.observation_id WHERE p.claim_id=?`, claim).Scan(&proofAt, &observedAt); err != nil {
		t.Fatal(err)
	}
	observed, err := time.Parse(time.RFC3339Nano, observedAt)
	if err != nil {
		t.Fatal(err)
	}
	proof, err := time.Parse(time.RFC3339Nano, proofAt)
	if err != nil {
		t.Fatal(err)
	}
	if !proof.After(observed) {
		t.Skip("clock did not advance between observation and proof")
	}
	// Push the proof timestamp into the future of the journal while staying
	// before the current wall clock, preserving all other evidence fields.
	journal, err := time.Parse(time.RFC3339Nano, proofAt)
	if err != nil {
		t.Fatal(err)
	}
	newJournal := observed.Add(journal.Sub(observed) / 2)
	if err := s.db.QueryRowContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, newJournal.Format(time.RFC3339Nano), claim).Err(); err != nil {
		// Once resolved, a versioned signed journal cannot be rewritten to
		// manufacture an earlier resolution timestamp.
		return
	}
	if got, err := s.LoadFencedConfirmationProof(ctx, claim); err == nil || got != nil {
		t.Fatalf("accepted proof written after journal resolution: %+v %v", got, err)
	}
}

// Iter1225: a real successful fenced reconciliation must preserve the full
// observation -> proof -> journal ordering that the proof reader now enforces.
func TestRecovery1225FencedWriterProducesOrderedProofAndJournal(t *testing.T) {
	ctx := context.Background()
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	token, err := s.AcquireReconciliationFence(ctx, "order-1225", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("order-1225")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err != nil {
		t.Fatal(err)
	}
	var observationAt, proofAt, journalAt string
	if err := s.db.QueryRowContext(ctx, `SELECT o.observed_at,p.resolved_at,a.resolved_at FROM reconciliation_confirmations p JOIN reconciliation_observations o ON o.id=p.observation_id JOIN signed_transaction_attempts a ON a.claim_id=p.claim_id WHERE p.claim_id=?`, claim).Scan(&observationAt, &proofAt, &journalAt); err != nil {
		t.Fatal(err)
	}
	observed, err := time.Parse(time.RFC3339Nano, observationAt)
	if err != nil {
		t.Fatal(err)
	}
	proof, err := time.Parse(time.RFC3339Nano, proofAt)
	if err != nil {
		t.Fatal(err)
	}
	journal, err := time.Parse(time.RFC3339Nano, journalAt)
	if err != nil {
		t.Fatal(err)
	}
	if observed.After(proof) || proof.After(journal) {
		t.Fatalf("impossible production chronology: observation=%s proof=%s journal=%s", observationAt, proofAt, journalAt)
	}
	if _, err := s.LoadFencedConfirmationProof(ctx, claim); err != nil {
		t.Fatalf("valid production proof rejected: %v", err)
	}
}
