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

// Iter2613: a committed confirmation survives connection restart and fence
// handover, including a canceled response after commit. Neither old nor new
// owner may reinterpret the durable payment as an unresolved payout.
func TestVersionedReconciliation2613PostcommitReopenAndFenceHandover(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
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
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES('claim-2613',?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "claim-2613", signed.Hash(), raw, 30, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "owner-2613", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	defer cancel()
	reached := false
	hooked := context.WithValue(canceled, reconciliationCommitCheckpointKey2609{}, func(stage string) {
		if stage == "postcommit" {
			reached = true
			cancel()
		}
	})
	rpc := recovery913Canonical(signed.Hash().Hex())
	if err = s.InspectRecordAndResolveConfirmedFenced(hooked, rpc, "claim-2613", 3, *token); err != nil || !reached {
		t.Fatalf("canceled=%v reached=%v", err, reached)
	}
	var proofs, pending int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id='claim-2613'`).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='claim-2613' AND resolved_at IS NULL`).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || pending != 0 {
		t.Fatalf("partial commit: proofs=%d pending=%d", proofs, pending)
	}
	clean := recovery913Canonical(signed.Hash().Hex())
	if err = s.InspectRecordAndResolveConfirmedFenced(ctx, clean, "claim-2613", 3, *token); err == nil {
		t.Fatal(err)
	}
	if clean.sends != 0 {
		t.Fatal("retransmission")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	// Release of the former owner and a new generation must not reopen a
	// terminal journal, even if the original caller never received success.
	if err := reopened.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	successor, err := reopened.AcquireReconciliationFence(ctx, "successor-2613", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation <= token.Generation {
		t.Fatal("generation not advanced")
	}
	for _, fence := range []ReconciliationFence{*token, *successor} {
		rpc := recovery913Canonical(signed.Hash().Hex())
		if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, rpc, "claim-2613", 3, fence); err == nil {
			t.Fatalf("replay accepted by %s", fence.Owner)
		}
		if rpc.sends != 0 {
			t.Fatal("rebroadcast after restart")
		}
	}
	var status string
	var version, proofCount, pendingCount int
	if err := reopened.db.QueryRowContext(ctx, `SELECT status,signed_payout_reservation_version FROM requests WHERE id='claim-2613'`).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id='claim-2613'`).Scan(&proofCount); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='claim-2613' AND resolved_at IS NULL`).Scan(&pendingCount); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || version != 1 || proofCount != 1 || pendingCount != 0 {
		t.Fatalf("status=%s version=%d proofs=%d pending=%d", status, version, proofCount, pendingCount)
	}
}
