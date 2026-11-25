package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"testing"
	"time"
)

// Iter2611: cancellation exactly after transactional proof/journal updates but
// before COMMIT must roll everything back; a successor can resolve safely.
func TestVersionedReconciliation2611CanceledAtPrecommit(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234")
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 30, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES('claim-2611',?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "claim-2611", signed.Hash(), raw, 30, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "owner-2611", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	defer cancel()
	reached := false
	hooked := context.WithValue(canceled, reconciliationCommitCheckpointKey2609{}, func(stage string) {
		if stage == "precommit" {
			reached = true
			cancel()
		}
	})
	rpc := recovery913Canonical(signed.Hash().Hex())
	if err = s.InspectRecordAndResolveConfirmedFenced(hooked, rpc, "claim-2611", 3, *token); err == nil || !reached {
		t.Fatalf("canceled=%v reached=%v", err, reached)
	}
	var proofs, pending int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id='claim-2611'`).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='claim-2611' AND resolved_at IS NULL`).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if proofs != 0 || pending != 1 {
		t.Fatalf("partial commit: proofs=%d pending=%d", proofs, pending)
	}
	clean := recovery913Canonical(signed.Hash().Hex())
	if err = s.InspectRecordAndResolveConfirmedFenced(ctx, clean, "claim-2611", 3, *token); err != nil {
		t.Fatal(err)
	}
	if clean.sends != 0 {
		t.Fatal("retransmission")
	}
}
