package main

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type recoveryRPC6417 struct {
	receipt    *types.Receipt
	head       uint64
	header     *types.Header
	receiptErr error
	genesis    *types.Header
	chainID    int64
}

func (r recoveryRPC6417) ChainID(context.Context) (*big.Int, error) {
	return big.NewInt(r.chainID), nil
}
func (r recoveryRPC6417) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	return r.receipt, r.receiptErr
}
func (r recoveryRPC6417) HeaderByNumber(_ context.Context, n *big.Int) (*types.Header, error) {
	if n != nil && n.Sign() == 0 && r.genesis != nil {
		return r.genesis, nil
	}
	return r.header, nil
}
func (r recoveryRPC6417) BlockNumber(context.Context) (uint64, error) { return r.head, nil }

func signedRecoveryFixture6417(t *testing.T) (string, common.Hash) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "signed-recovery.db")
	writer, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = writer.Close() })
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	to := common.HexToAddress("0x3333333333333333333333333333333333333333")
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "claim-6417", sender.Hex()); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if err = writer.PrepareSignedTransaction(context.Background(), "claim-6417", signed.Hash(), raw, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = writer.BeginSignedBroadcast(context.Background(), "claim-6417", signed.Hash()); err != nil {
		t.Fatal(err)
	}
	return path, signed.Hash()
}

func TestRecoveryOnChain6417CanonicalObservationNeverAuthorizes(t *testing.T) {
	path, hash := signedRecoveryFixture6417(t)
	base, err := inspect6410(context.Background(), path, 31337)
	if !errors.Is(err, ErrManualReview6410) || base.Status != "verified_pending_barrier" {
		t.Fatalf("initial: %+v %v", base, err)
	}
	header := &types.Header{Number: big.NewInt(10)}
	rpc := recoveryRPC6417{chainID: 31337, head: 25, header: header, receipt: &types.Receipt{TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(10), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	report, err := observeRecoveryRPC6417(context.Background(), path, base, rpc, 12)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatalf("onchain confirmation authorized payout: %v", err)
	}
	if report.RPC == nil || report.RPC.Status != "canonical_receipt_observed" || !report.RPC.Canonical || !report.RPC.MeetsConfirmations || report.RPC.Confirmations != 16 {
		t.Fatalf("report: %+v", report)
	}
	if report.Status != "verified_pending_barrier" {
		t.Fatalf("changed durable status: %s", report.Status)
	}
}
func TestRecoveryOnChain6418MissingAndDivergentRemainManual(t *testing.T) {
	path, hash := signedRecoveryFixture6417(t)
	base, err := inspect6410(context.Background(), path, 31337)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatal(err)
	}
	goodHeader := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockHash: goodHeader.Hash(), BlockNumber: big.NewInt(10), Status: types.ReceiptStatusSuccessful}
	cases := []struct {
		name   string
		rpc    recoveryRPC6417
		status string
	}{
		{"not-found", recoveryRPC6417{chainID: 31337, receiptErr: ethereum.NotFound}, "receipt_not_found"},
		{"wrong-chain", recoveryRPC6417{chainID: 1, head: 25, header: goodHeader, receipt: receipt}, "rpc_unverified"},
		{"fork", recoveryRPC6417{chainID: 31337, head: 25, header: &types.Header{Number: big.NewInt(10), Extra: []byte("fork")}, receipt: receipt}, "noncanonical_receipt"},
		{"immature", recoveryRPC6417{chainID: 31337, head: 15, header: goodHeader, receipt: receipt}, "canonical_receipt_observed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := observeRecoveryRPC6417(context.Background(), path, base, tc.rpc, 12)
			if !errors.Is(err, ErrManualReview6410) {
				t.Fatalf("authorized: %v", err)
			}
			if got.RPC == nil || got.RPC.Status != tc.status {
				t.Fatalf("unexpected: %+v", got)
			}
			if tc.name == "immature" && got.RPC.MeetsConfirmations {
				t.Fatal("low confirmations accepted")
			}
		})
	}
}

func TestRecoveryOnChain6419TwoRPCsMustCorroborate(t *testing.T) {
	path, hash := signedRecoveryFixture6417(t)
	base, err := inspect6410(context.Background(), path, 31337)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatal(err)
	}
	genesis := &types.Header{Number: big.NewInt(0), Extra: []byte("genesis-A")}
	header := &types.Header{Number: big.NewInt(10), Extra: []byte("canonical-A")}
	receipt := &types.Receipt{TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(10), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	good := recoveryRPC6417{chainID: 31337, head: 25, genesis: genesis, header: header, receipt: receipt}
	got, err := corroborateRecoveryRPC6419(context.Background(), path, base, good, good, 12)
	if !errors.Is(err, ErrManualReview6410) || got.RPC == nil || !got.RPC.Corroborated || got.RPC.Status != "canonical_receipt_observed" {
		t.Fatalf("valid corroboration: %+v %v", got, err)
	}
	invalidGenesis := good
	invalidGenesis.genesis = &types.Header{Number: big.NewInt(0), Extra: []byte("other-genesis")}
	invalidReceipt := good
	invalidReceipt.receipt = &types.Receipt{TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(10), Status: types.ReceiptStatusFailed}
	missing := good
	missing.receipt = nil
	missing.receiptErr = ethereum.NotFound
	scenarios := []struct {
		name      string
		secondary recoveryRPC6417
		status    string
	}{
		{"genesis", invalidGenesis, "rpc_disagreement"},
		{"receipt", invalidReceipt, "rpc_disagreement"},
		{"missing", missing, "rpc_disagreement"},
	}
	for _, tc := range scenarios {
		t.Run(tc.name, func(t *testing.T) {
			report, e := corroborateRecoveryRPC6419(context.Background(), path, base, good, tc.secondary, 12)
			if !errors.Is(e, ErrManualReview6410) || report.RPC == nil || report.RPC.Corroborated || report.RPC.Status != tc.status {
				t.Fatalf("cross-RPC disagreement accepted: %+v %v", report, e)
			}
		})
	}
}
