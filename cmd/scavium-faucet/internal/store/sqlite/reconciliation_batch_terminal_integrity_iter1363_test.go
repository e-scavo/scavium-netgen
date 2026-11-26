package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A completed request alone cannot certify a payout if the signed journal or
// terminal transaction has been corrupted after the atomic confirmation.
func TestBatchTerminalIntegrity1363RejectsTamperedJournalAndTransaction(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "terminal-integrity-1363", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || summary.Resolved != 1 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	var id int64
	if err := s.db.QueryRowContext(ctx, `SELECT observation_id FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&id); err != nil {
		t.Fatal(err)
	}
	proofs := map[string]int64{claim: id}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proofs); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, table, col string
		bad              any
	}{
		{"signed hash", "signed_transaction_attempts", "tx_hash", common.HexToHash("0x1234").Hex()},
		{"signed resolution", "signed_transaction_attempts", "resolved_at", nil},
		{"terminal hash", "transactions", "tx_hash", common.HexToHash("0x5678").Hex()},
		{"terminal state", "transactions", "status", "pending"},
		{"terminal block", "transactions", "block_number", int64(99)},
		{"terminal gas", "transactions", "gas_used", int64(22000)},
		{"observation timestamp", "reconciliation_observations", "observed_at", "  "},
		{"proof timestamp", "reconciliation_confirmations", "resolved_at", "  "},
		// Iter1369: even a matching proof and observation must use canonical
		// full-width transaction identities, not arbitrary textual identifiers.
		{"proof malformed block hash", "reconciliation_confirmations", "block_hash", "0x1234"},
		// Iter1371: preserve the expected 66-character width but inject a
		// non-hexadecimal nibble. A length-only guard would accept it.
		{"proof nonhex block hash", "reconciliation_confirmations", "block_hash", "0x" + string(makeNonHex1371())},
		// Iter1370: terminal and journal audit timestamps must remain present.
		{"terminal creation timestamp", "transactions", "created_at", "  "},
		{"terminal update timestamp", "transactions", "updated_at", "  "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			where := "claim_id=?"
			if tc.table == "transactions" {
				where = "request_id=?"
			}
			if tc.table == "reconciliation_observations" {
				where = "claim_id=?"
			}
			var original any
			if err := s.db.QueryRowContext(ctx, "SELECT "+tc.col+" FROM "+tc.table+" WHERE "+where, claim).Scan(&original); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE "+tc.table+" SET "+tc.col+"=? WHERE "+where, tc.bad, claim); err != nil {
				// Modern signed-journal triggers reject corruption at the write
				// boundary. A rejected mutation must leave the terminal proof valid.
				if tc.table != "signed_transaction_attempts" {
					t.Fatal(err)
				}
				if err := s.validateResolvedBatchProofs1354(ctx, *fence, proofs); err != nil {
					t.Fatalf("rejected mutation damaged proof: %v", err)
				}
				return
			}
			if err := s.validateResolvedBatchProofs1354(ctx, *fence, proofs); err == nil {
				t.Fatal("accepted tampered terminal evidence")
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE "+tc.table+" SET "+tc.col+"=? WHERE "+where, original, claim); err != nil {
				t.Fatal(err)
			}
			if err := s.validateResolvedBatchProofs1354(ctx, *fence, proofs); err != nil {
				t.Fatalf("valid proof rejected after restoration: %v", err)
			}
		})
	}
	// Iter1366: a valid confirmed transaction cannot mask a second
	// conflicting transaction for the same request. The schema permits
	// multiple transaction hashes per request; only one payout is safe.
	_, err = s.db.ExecContext(ctx, `INSERT INTO transactions
		(request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at)
		SELECT request_id,?,from_address,to_address,value_wei,'pending',0,0,created_at,updated_at
		FROM transactions WHERE request_id=?`, common.HexToHash("0x1366").Hex(), claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proofs); err == nil {
		t.Fatal("accepted ambiguous payout inventory with a second pending transaction")
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM transactions WHERE request_id=? AND tx_hash=?`, claim, common.HexToHash("0x1366").Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proofs); err != nil {
		t.Fatalf("valid proof rejected after duplicate removal: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

// makeNonHex1371 preserves the hash width while invalidating one nibble.
func makeNonHex1371() []byte {
	b := []byte("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	b[17] = 'z'
	return b
}
