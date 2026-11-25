package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2606: a versioned reservation must not be confirmed by a stale fence
// owner when another connection takes over during the second canonical RPC
// receipt read. The durable observation and journal remain recoverable.
func TestRecovery2606VersionedFenceHandover(t *testing.T) {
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
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 26, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	const claim = "versioned-handover-2606"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, claim, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 26, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "first-2606", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	// Distinct SQLite connection models another process taking ownership.
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var successor *ReconciliationFence
	rpc := &handoverRPC937{reconciliationRPC86: recovery913Canonical(signed.Hash().Hex())}
	rpc.onSecond = func() error {
		if err := other.ReleaseReconciliationFence(ctx, *token); err != nil {
			return err
		}
		next, err := other.AcquireReconciliationFence(ctx, "successor-2606", time.Minute)
		if err != nil {
			return err
		}
		successor = next
		if next.Generation <= token.Generation {
			return errors.New("fence generation did not advance")
		}
		return nil
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err == nil {
		t.Fatal("stale owner confirmed payout")
	}
	if rpc.receiptReads < 2 || successor == nil || rpc.sends != 0 {
		t.Fatalf("reads=%d successor=%v sends=%d", rpc.receiptReads, successor, rpc.sends)
	}
	var proofs, pending, version int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if proofs != 0 || pending != 1 {
		t.Fatalf("stale owner persisted proofs=%d pending=%d", proofs, pending)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := other.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	clean := recovery913Canonical(signed.Hash().Hex())
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, clean, claim, 3, *successor); err != nil {
		t.Fatalf("successor recovery: %v", err)
	}
	if clean.sends != 0 {
		t.Fatal("successor rebroadcast payout")
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id=?`, claim).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || pending != 0 || version != 1 {
		t.Fatalf("proofs=%d pending=%d version=%d", proofs, pending, version)
	}
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, clean, claim, 3, *token); err == nil {
		t.Fatal("stale owner replay accepted")
	}
}

// Iter2607: a failed second RPC read leaves the versioned journal recoverable.
func TestRecovery2607VersionedSecondRPCFailure(t *testing.T) {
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
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 26, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	const claim = "versioned-rpc-failure-2607"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, claim, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 26, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "first-2607", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	// Distinct SQLite connection models another process taking ownership.
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var successor *ReconciliationFence
	rpc := &handoverRPC937{reconciliationRPC86: recovery913Canonical(signed.Hash().Hex())}
	rpc.secondErr = errors.New("second canonical receipt read unavailable")
	// No ownership transfer: the same fence remains authoritative after
	// the transient RPC fault, but the failed read must not commit an ACK.
	successor = token

	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err == nil {
		t.Fatal("uncertain second RPC read confirmed payout")
	}
	if rpc.receiptReads < 2 || rpc.sends != 0 {
		t.Fatalf("reads=%d successor=%v sends=%d", rpc.receiptReads, successor, rpc.sends)
	}
	var proofs, pending, version int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if proofs != 0 || pending != 1 {
		t.Fatalf("uncertain RPC read persisted proofs=%d pending=%d", proofs, pending)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := other.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	clean := recovery913Canonical(signed.Hash().Hex())
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, clean, claim, 3, *successor); err != nil {
		t.Fatalf("successor recovery: %v", err)
	}
	if clean.sends != 0 {
		t.Fatal("successor rebroadcast payout")
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id=?`, claim).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || pending != 0 || version != 1 {
		t.Fatalf("proofs=%d pending=%d version=%d", proofs, pending, version)
	}
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, clean, claim, 3, *token); err == nil {
		t.Fatal("duplicate recovery accepted")
	}
}
