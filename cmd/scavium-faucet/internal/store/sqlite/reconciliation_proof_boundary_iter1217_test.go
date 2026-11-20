package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"testing"
	"time"
)

// A committed request status is not a canonical payment confirmation.
// This test explicitly models a hostile SQL writer; the application resolver
// is not permitted to infer payment from that status alone.
func TestRecovery1217CommittedStatusWithoutProofFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='confirmed' WHERE id=? AND status='sending'`, claim); err != nil {
		t.Fatal(err)
	}
	proof, err := s.LoadFencedConfirmationProof(ctx, claim)
	if proof != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("forged status yielded proof=%+v err=%v", proof, err)
	}
	var unresolved int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if unresolved != 1 {
		t.Fatalf("forged status changed signed journal: %d", unresolved)
	}
}

// The proof reader must also reject a validly committed recovery if a later
// independent SQL writer corrupts its request status. This models a corrupted
// database, not a legitimate state transition.
func TestRecovery1218ProofRejectsPostCommitStatusCorruption(t *testing.T) {
	ctx := context.Background()
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	token, err := s.AcquireReconciliationFence(ctx, "proof-boundary-1218", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("proof-1218")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadFencedConfirmationProof(ctx, claim); err != nil {
		t.Fatalf("legitimate proof: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=? AND status='confirmed'`, claim); err != nil {
		t.Fatal(err)
	}
	if proof, err := s.LoadFencedConfirmationProof(ctx, claim); err == nil || proof != nil {
		t.Fatalf("corrupt status accepted: %+v %v", proof, err)
	}
}
