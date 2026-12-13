package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"path/filepath"
	"testing"
)

type mutatingRecoveryReader2706 struct {
	chainReader2703
	mutate func() error
}

func (r mutatingRecoveryReader2706) BlockNumber(ctx context.Context) (uint64, error) {
	if err := r.mutate(); err != nil {
		return 0, err
	}
	return r.chainReader2703.BlockNumber(ctx)
}
func TestBroadcast2706RecoveryRejectsJournalMutationDuringChainLookup(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "mutated.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 45)
	id := "release-2706"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 45, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	reader := mutatingRecoveryReader2706{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, mutate: func() error {
		_, e := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET nonce=nonce+1 WHERE claim_id=?`, id)
		return e
	}}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err == nil {
		t.Fatal("mutated journal released recovery barrier")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=?`, id).Scan(&n); err != nil || n != 1 {
		t.Fatalf("barrier not retained: count=%d err=%v", n, err)
	}
}

var _ common.Hash
