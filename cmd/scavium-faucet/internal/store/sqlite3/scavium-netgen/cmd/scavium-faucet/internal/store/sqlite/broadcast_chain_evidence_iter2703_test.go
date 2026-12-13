package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type chainReader2703 struct {
	receipt *types.Receipt
	header  *types.Header
	head    uint64
	err     error
}

func (r chainReader2703) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	return r.receipt, r.err
}
func (r chainReader2703) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	return r.header, r.err
}
func (r chainReader2703) BlockNumber(context.Context) (uint64, error) { return r.head, r.err }
func TestBroadcast2703ChainInspectionNeverReleasesBarrier(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "chain.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 31)
	id := "chain-2703"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 31, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	cases := []struct {
		name                    string
		rpc                     chainReader2703
		min                     uint64
		found, canonical, final bool
		wantErr                 bool
	}{
		{"unmined", chainReader2703{head: 12}, 3, false, false, false, false},
		{"confirmed", chainReader2703{receipt: receipt, header: header, head: 12}, 3, true, true, true, false},
		{"insufficient", chainReader2703{receipt: receipt, header: header, head: 11}, 3, true, true, false, false},
		{"reorg", chainReader2703{receipt: receipt, header: &types.Header{Number: big.NewInt(10), Extra: []byte("reorg")}, head: 12}, 3, true, false, false, false},
		{"rpc-error", chainReader2703{err: errors.New("unavailable")}, 3, false, false, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := s.InspectBroadcastChainEvidence2703(ctx, tc.rpc, tc.min)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v", err)
			}
			if !tc.wantErr && (out.ReceiptFound != tc.found || out.Canonical != tc.canonical || out.FinalitySatisfied != tc.final) {
				t.Fatalf("unexpected evidence: %+v", out)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
				t.Fatalf("barrier changed: %d %v", n, err)
			}
		})
	}
}

func TestBroadcast2704ChainInspectionRejectsCorruptJournal(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "corrupt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 32)
	id := "chain-2704"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 32, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=x'00' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectBroadcastChainEvidence2703(ctx, chainReader2703{}, 3); err == nil {
		t.Fatal("corrupt signed journal authorized chain recovery")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("lost barrier: %d %v", n, err)
	}
}
