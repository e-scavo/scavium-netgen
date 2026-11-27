package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// 3384: all noncanonical or future-dated observation timestamps must fail
// closed without consuming the durable signed attempt or committing an ACK.
func TestRecovery3384ObservationTimestampVariantsFailClosed(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "owner-3384", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, oid, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *fence)
	if err != nil {
		t.Fatal(err)
	}
	var original string
	if err := s.db.QueryRowContext(ctx, `SELECT observed_at FROM reconciliation_observations WHERE id=?`, oid).Scan(&original); err != nil {
		t.Fatal(err)
	}
	variants := []struct{ name, value string }{
		{"leading-space", " " + original},
		{"trailing-space", original + " "},
		{"timezone-offset", time.Now().UTC().Format("2006-01-02T15:04:05+00:00")},
		{"future", "2999-01-01T00:00:00Z"},
		{"empty", ""},
		{"invalid", "not-a-date"},
	}
	for _, tc := range variants {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET observed_at=? WHERE id=?`, tc.value, oid); err != nil {
				t.Fatal(err)
			}
			if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, oid, *fence, observed.Chain); err == nil {
				t.Fatal("malformed timestamp authorized ACK")
			}
			assertPendingWithoutProof320(t, s, id)
		})
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET observed_at=? WHERE id=?`, original, oid); err != nil {
		t.Fatal(err)
	}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, oid, *fence, observed.Chain); err != nil {
		t.Fatalf("restored evidence: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected rebroadcast")
	}
}

// 3385: even a valid earlier canonical observation is not sufficient once
// another observation of the same claim has been durably recorded.
func TestRecovery3385SupersededObservationCannotACK(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "owner-3385", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	first, firstID, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *fence)
	if err != nil {
		t.Fatal(err)
	}
	second, secondID, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *fence)
	if err != nil {
		t.Fatal(err)
	}
	if secondID <= firstID {
		t.Fatalf("observation order %d %d", firstID, secondID)
	}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, firstID, *fence, first.Chain); err == nil {
		t.Fatal("superseded observation authorized ACK")
	}
	assertPendingWithoutProof320(t, s, id)
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, secondID, *fence, second.Chain); err != nil {
		t.Fatalf("latest canonical observation rejected: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected rebroadcast")
	}
}
