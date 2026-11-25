package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2608: renewal by the same fence generation between canonical RPC reads
// preserves ownership; exactly one versioned confirmation must commit and
// subsequent reconciliation after restart must not broadcast or duplicate it.
func TestRecovery2608VersionedRenewalDuringRPC(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234")
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 28, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	const claim = "versioned-renewal-2608"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, claim, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 28, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "owner-2608", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var renewed *ReconciliationFence
	rpc := &handoverRPC937{reconciliationRPC86: recovery913Canonical(signed.Hash().Hex())}
	rpc.onSecond = func() error {
		var e error
		renewed, e = other.RenewReconciliationFence(ctx, *token, time.Minute)
		return e
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err != nil {
		t.Fatal(err)
	}
	if renewed == nil || !renewed.ExpiresAt.After(token.ExpiresAt) || rpc.sends != 0 {
		t.Fatalf("renewal=%v sends=%d", renewed, rpc.sends)
	}
	var proofs, pending int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || pending != 0 {
		t.Fatalf("pre-restart proofs=%d pending=%d", proofs, pending)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := other.Close(); err != nil {
		t.Fatal(err)
	}
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	clean := recovery913Canonical(signed.Hash().Hex())
	if err := successor.InspectRecordAndResolveConfirmedFenced(ctx, clean, claim, 3, *renewed); err == nil {
		t.Fatal("replay after renewal accepted")
	}
	if clean.sends != 0 {
		t.Fatal("recovery broadcast payout")
	}
	if err := successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || pending != 0 {
		t.Fatalf("post-recovery proofs=%d pending=%d", proofs, pending)
	}
}
