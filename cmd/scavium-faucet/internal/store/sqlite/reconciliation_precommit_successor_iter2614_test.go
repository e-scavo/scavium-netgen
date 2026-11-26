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

// Iter2614: a canceled precommit rolls back and a successor can
// finish the same journal after reopening SQLite with a new fence generation.
func TestVersionedReconciliation2614PrecommitRollbackAndSuccessorRecovery(t *testing.T) {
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
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES('claim-2614',?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "claim-2614", signed.Hash(), raw, 30, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "owner-2614", time.Minute)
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
	if err = s.InspectRecordAndResolveConfirmedFenced(hooked, rpc, "claim-2614", 3, *token); err == nil || !reached {
		t.Fatalf("canceled=%v reached=%v", err, reached)
	}
	var proofs, pending int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id='claim-2614'`).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='claim-2614' AND resolved_at IS NULL`).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if proofs != 0 || pending != 1 {
		t.Fatalf("partial commit: proofs=%d pending=%d", proofs, pending)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	// A different connection and fence generation must recover exactly once.
	if err := reopened.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	successor, err := reopened.AcquireReconciliationFence(ctx, "successor-2614", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation <= token.Generation {
		t.Fatal("generation not advanced")
	}
	stale := recovery913Canonical(signed.Hash().Hex())
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, stale, "claim-2614", 3, *token); err == nil {
		t.Fatal("stale owner accepted")
	}
	if stale.sends != 0 {
		t.Fatal("stale owner rebroadcast")
	}
	// The new owner must finish the pending journal once without broadcast.
	finish := recovery913Canonical(signed.Hash().Hex())
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, finish, "claim-2614", 3, *successor); err != nil {
		t.Fatal(err)
	}
	if finish.sends != 0 {
		t.Fatal("successor rebroadcast")
	}
	// A subsequent retry cannot confirm a second time.
	replay := recovery913Canonical(signed.Hash().Hex())
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, replay, "claim-2614", 3, *successor); err == nil {
		t.Fatal("successor replay accepted")
	}
	if replay.sends != 0 {
		t.Fatal("successor rebroadcast")
	}

	var status string
	var version, proofCount, pendingCount int
	if err := reopened.db.QueryRowContext(ctx, `SELECT status,signed_payout_reservation_version FROM requests WHERE id='claim-2614'`).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id='claim-2614'`).Scan(&proofCount); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='claim-2614' AND resolved_at IS NULL`).Scan(&pendingCount); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || version != 1 || proofCount != 1 || pendingCount != 0 {
		t.Fatalf("status=%s version=%d proofs=%d pending=%d", status, version, proofCount, pendingCount)
	}
}
