package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2222: an operator may record an uncertain receipt for manual review,
// terminate the process, and later recover the *same* signed transaction after
// canonical finality. Review evidence must remain historical, never become
// rebroadcast permission, and never prevent exactly-once journal resolution.
func TestRecovery2222ManualReviewThenCanonicalAcrossRestarts(t *testing.T) {
	ctx := context.Background()
	seed, id := setupSendingRPC235(t)
	var path, hash string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := seed.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := seed.Close(); err != nil {
		t.Fatal(err)
	}
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	fence, err := first.AcquireReconciliationFence(ctx, "review-2222", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpcUnknown := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	if _, err = first.InspectAndRecordSendingObservation(ctx, rpcUnknown, id, 3, *fence); err != nil {
		t.Fatal(err)
	}
	var observationID int64
	if err = first.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observationID); err != nil {
		t.Fatal(err)
	}
	if err = first.MarkSendingForManualReview(ctx, observationID, *fence); err != nil {
		t.Fatal(err)
	}
	// Iter2224: operator acknowledgement is evidence, not a payment instruction.
	var reviewID int64
	if err = first.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_reviews WHERE claim_id=?`, id).Scan(&reviewID); err != nil {
		t.Fatal(err)
	}
	if err = first.RecordManualReviewAction(ctx, reviewID, "acknowledged", "operator-2224", "receipt still unknown", *fence); err != nil {
		t.Fatal(err)
	}
	if err = first.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if err = first.Close(); err != nil {
		t.Fatal(err)
	}

	// A second process handle still cannot turn an unknown receipt into a retry.
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	preflight := second.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpcUnknown, MinConfirmations: 3, Owner: "unknown-2222", LeaseTTL: 15 * time.Second, MaxClaims: 1})
	if err = preflight(ctx); err == nil {
		t.Fatal("unknown receipt accepted")
	}
	var status string
	if err = second.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("unknown status=%q err=%v", status, err)
	}
	if err = second.Close(); err != nil {
		t.Fatal(err)
	}

	// Iter2223: a receipt with a noncanonical block hash is still uncertain
	// after another physical restart, despite the durable review and action.
	orphan := &types.Header{Number: big.NewInt(100), Extra: []byte("orphan-2223")}
	canonicalHeader := &types.Header{Number: big.NewInt(100), Extra: []byte("canonical-2222")}
	orphanRPC := &reconciliationRPC86{chainID: 31337, height: 105, header: canonicalHeader, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: orphan.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	third, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	orphanRun := third.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: orphanRPC, MinConfirmations: 3, Owner: "orphan-2223", LeaseTTL: 15 * time.Second, MaxClaims: 1})
	if err = orphanRun(ctx); err == nil {
		t.Fatal("orphaned receipt accepted")
	}
	var orphanProofs int
	if err = third.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&orphanProofs); err != nil || orphanProofs != 0 {
		t.Fatalf("orphan proofs=%d err=%v", orphanProofs, err)
	}
	if err = third.Close(); err != nil {
		t.Fatal(err)
	}

	canonical := canonicalHeader
	rpcConfirmed := &reconciliationRPC86{chainID: 31337, height: 105, header: canonical, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: canonical.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	for i := 0; i < 2; i++ {
		handle, e := Open(path)
		if e != nil {
			t.Fatal(e)
		}
		run := handle.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpcConfirmed, MinConfirmations: 3, Owner: "canonical-2222-" + string(rune('a'+i)), LeaseTTL: 15 * time.Second, MaxClaims: 1})
		e = run(ctx)
		if e != nil {
			handle.Close()
			t.Fatalf("canonical restart %d: %v", i, e)
		}
		var proofs, reviews, actions, unresolved int
		e = handle.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofs)
		if e != nil {
			t.Fatal(e)
		}
		e = handle.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews WHERE claim_id=?`, id).Scan(&reviews)
		if e != nil {
			t.Fatal(e)
		}
		e = handle.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE review_id=?`, reviewID).Scan(&actions)
		if e != nil {
			t.Fatal(e)
		}
		e = handle.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved)
		if e != nil {
			t.Fatal(e)
		}
		e = handle.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status)
		if e != nil {
			t.Fatal(e)
		}
		if proofs != 1 || reviews != 1 || actions != 1 || unresolved != 0 || status != "confirmed" {
			t.Fatalf("restart %d: proofs=%d reviews=%d actions=%d unresolved=%d status=%s", i, proofs, reviews, actions, unresolved, status)
		}
		if e = handle.Close(); e != nil {
			t.Fatal(e)
		}
	}
	if rpcUnknown.sends != 0 || orphanRPC.sends != 0 || rpcConfirmed.sends != 0 {
		t.Fatalf("recovery rebroadcast unknown=%d canonical=%d", rpcUnknown.sends, rpcConfirmed.sends)
	}
}
