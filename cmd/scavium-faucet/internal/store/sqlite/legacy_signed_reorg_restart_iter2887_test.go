package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2887-2889: a legacy v0 signed reservation survives successive physical
// database reopenings and contradictory RPC observations. Only a canonical
// finalized receipt may resolve it, and replay must not duplicate the proof.
func TestLegacy2887SignedV0ReorgRestartAndFinality(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy-reorg.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234567890123456789012345678901234567890")
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 2887, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(7)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	const claim = "legacy-reorg-2887"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?,'100','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, claim, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 2887, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	hash := signed.Hash().Hex()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	canonical := &types.Header{Number: big.NewInt(100)}
	receipt := func() *types.Receipt {
		return &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: canonical.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	}
	stages := []struct {
		name      string
		rpc       *reconciliationRPC86
		resolved  int
		wantError bool
	}{
		{"2887-not-found", &reconciliationRPC86{chainID: 31337, height: 110, receiptErr: ethereum.NotFound}, 0, false},
		{"2887-rpc-error", &reconciliationRPC86{chainID: 31337, height: 110, receiptErr: errors.New("transient")}, 0, true},
		{"2888-orphan", &reconciliationRPC86{chainID: 31337, height: 110, header: &types.Header{Number: big.NewInt(100), Extra: []byte("reorg")}, receipt: receipt()}, 0, true},
		// Iter2899: a mined but reverted receipt must not be mistaken for
		// successful canonical finality, even with sufficient confirmations.
		{"2899-reverted", &reconciliationRPC86{chainID: 31337, height: 110, header: canonical, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: canonical.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusFailed, GasUsed: 21000}}, 0, false},
		// Iter2900: a provider on the wrong network must never resolve the
		// original signed journal, regardless of its apparently valid receipt.
		{"2900-chain-mismatch", &reconciliationRPC86{chainID: 1, height: 110, header: canonical, receipt: receipt()}, 0, true},
		// Iter2901: an RPC receipt belonging to a different transaction cannot
		// resolve the claim even when its block is otherwise canonical.
		{"2901-receipt-hash-mismatch", &reconciliationRPC86{chainID: 31337, height: 110, header: canonical, receipt: &types.Receipt{TxHash: common.HexToHash("0x1234"), BlockHash: canonical.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}, 0, true},
		{"2888-shallow", &reconciliationRPC86{chainID: 31337, height: 100, header: canonical, receipt: receipt()}, 0, false},
		{"2889-canonical", &reconciliationRPC86{chainID: 31337, height: 110, header: canonical, receipt: receipt()}, 1, false},
		{"2889-replay", &reconciliationRPC86{chainID: 31337, height: 110, header: canonical, receipt: receipt()}, 0, false},
	}
	for _, stage := range stages {
		t.Run(stage.name, func(t *testing.T) {
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			fence, err := reopened.AcquireReconciliationFence(ctx, stage.name, 20*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			// Iter2898: while the reconciliation lease owns chain finality,
			// an independent external ACK must not bypass its canonical decision.
			if err := reopened.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
				t.Fatal("external ACK bypassed active reconciliation fence")
			}
			result, err := reopened.ReconcileConfirmedSignedTransactionsFenced(ctx, stage.rpc, 3, *fence, 1)
			if stage.wantError && err == nil {
				t.Fatalf("bad RPC accepted: %+v", result)
			}
			if !stage.wantError && (err != nil || result.Resolved != stage.resolved) {
				t.Fatalf("unexpected reconciliation: %+v %v", result, err)
			}
			if stage.rpc.sends != 0 {
				t.Fatalf("rebroadcast: %d", stage.rpc.sends)
			}
			var status string
			var version, pending, proofs int
			if err := reopened.db.QueryRowContext(ctx, `SELECT status,signed_payout_reservation_version FROM requests WHERE id=?`, claim).Scan(&status, &version); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if version != 0 {
				t.Fatalf("legacy contract migrated: %d", version)
			}
			if stage.name == "2889-canonical" || stage.name == "2889-replay" {
				if status != "confirmed" || pending != 0 || proofs != 1 {
					t.Fatalf("non-idempotent canonical state: %s %d %d", status, pending, proofs)
				}
			} else if status != "sending" || pending != 1 || proofs != 0 {
				t.Fatalf("uncertain chain changed state: %s %d %d", status, pending, proofs)
			}
			// Iter2897: a committed canonical recovery is the durable ACK.
			// An ordinary delayed external acknowledgement must not duplicate it.
			if stage.name == "2889-canonical" || stage.name == "2889-replay" {
				if err := reopened.ReleaseReconciliationFence(ctx, *fence); err != nil {
					t.Fatal(err)
				}
				if err := reopened.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
					t.Fatal("late ordinary ACK accepted after canonical recovery")
				}
				var txCount, proofCount int
				if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&txCount); err != nil {
					t.Fatal(err)
				}
				if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofCount); err != nil {
					t.Fatal(err)
				}
				if txCount != 1 || proofCount != 1 {
					t.Fatalf("late ACK changed durable recovery: transactions=%d proofs=%d", txCount, proofCount)
				}
				return
			}
			if err := reopened.ReleaseReconciliationFence(ctx, *fence); err != nil {
				t.Fatal(err)
			}
		})
	}
}
