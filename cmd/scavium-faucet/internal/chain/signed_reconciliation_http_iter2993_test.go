package chain

import (
	"context"
	"errors"
	"math/big"

	"net/http/httptest"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

// A controlled Ethereum JSON-RPC service. All calls cross the HTTP wire using
// the production go-ethereum client, rather than a ChainClient test double.
type signedRecoveryRPC2993 struct {
	receipt     *types.Receipt
	header      *types.Header
	missing     bool
	outage      bool
	height      string
	headerCalls int
	flipAt      int
	replacement *types.Header
}

func (s *signedRecoveryRPC2993) ChainId(context.Context) (string, error)     { return "0x7a69", nil }
func (s *signedRecoveryRPC2993) BlockNumber(context.Context) (string, error) { return s.height, nil }
func (s *signedRecoveryRPC2993) GetTransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	if s.outage {
		return nil, errors.New("controlled receipt outage")
	}
	if s.missing {
		return nil, nil
	}
	return s.receipt, nil
}
func (s *signedRecoveryRPC2993) GetBlockByNumber(context.Context, string, bool) (*types.Header, error) {
	s.headerCalls++
	if s.flipAt > 0 && s.headerCalls >= s.flipAt {
		return s.replacement, nil
	}
	return s.header, nil
}
func signedRecoveryHTTP2993(t *testing.T) (*Client, *signedRecoveryRPC2993, func(), []byte, common.Hash) {
	t.Helper()
	raw, hash := inspectionSigned(t)
	header := &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(0), GasLimit: 30000000}
	svc := &signedRecoveryRPC2993{height: "0x65", header: header, receipt: &types.Receipt{Type: types.LegacyTxType, Status: types.ReceiptStatusSuccessful, TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(100), GasUsed: 21000, CumulativeGasUsed: 21000, Logs: []*types.Log{}}}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", svc); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	ec, err := ethclient.Dial(httpServer.URL)
	if err != nil {
		httpServer.Close()
		t.Fatal(err)
	}
	return &Client{ec: ec}, svc, func() { ec.Close(); httpServer.Close() }, raw, hash
}
func TestSignedRecovery2993HTTPFinalityAndPending(t *testing.T) {
	client, svc, closeFn, raw, hash := signedRecoveryHTTP2993(t)
	defer closeFn()
	got, err := InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err != nil || !got.Confirmed || got.Confirmations != 2 {
		t.Fatalf("finality=%+v err=%v", got, err)
	}
	svc.height = "0x64"
	got, err = InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err != nil || got.Confirmed || got.Confirmations != 1 || !got.ReceiptFound {
		t.Fatalf("pending=%+v err=%v", got, err)
	}
}
func TestSignedRecovery2994HTTPReorgRejectsFinality(t *testing.T) {
	client, svc, closeFn, raw, hash := signedRecoveryHTTP2993(t)
	defer closeFn()
	svc.header = &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(1), GasLimit: 30000000}
	got, err := InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err == nil || got.Confirmed || got.Reverted {
		t.Fatalf("reorg incorrectly finalized: %+v err=%v", got, err)
	}
	svc.header = &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(0), GasLimit: 30000000}
	got, err = InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err != nil || !got.Confirmed {
		t.Fatalf("canonical recovery=%+v err=%v", got, err)
	}
}
func TestSignedRecovery2995HTTPOutageAndMissingNeverFinalize(t *testing.T) {
	client, svc, closeFn, raw, hash := signedRecoveryHTTP2993(t)
	defer closeFn()
	svc.outage = true
	got, err := InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err == nil || got.Confirmed || got.ReceiptFound {
		t.Fatalf("outage=%+v err=%v", got, err)
	}
	svc.outage = false
	svc.missing = true
	got, err = InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err != nil || got.Confirmed || got.ReceiptFound {
		t.Fatalf("missing=%+v err=%v", got, err)
	}
	svc.missing = false
	got, err = InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err != nil || !got.Confirmed {
		t.Fatalf("recovery=%+v err=%v", got, err)
	}
}

// Iter2996: inspect the actual durable journal identity through HTTP RPC,
// not only the lower-level signed-attempt inspection.
func TestPersistedRecovery2996HTTPJournalIdentity(t *testing.T) {
	client, svc, closeFn, raw, hash := signedRecoveryHTTP2993(t)
	defer closeFn()
	var tx types.Transaction
	if err := tx.UnmarshalBinary(raw); err != nil {
		t.Fatal(err)
	}
	sender, err := types.Sender(types.LatestSignerForChainID(big.NewInt(31337)), &tx)
	if err != nil {
		t.Fatal(err)
	}
	identity := PersistedPayoutIdentity{TxHash: hash.Hex(), SenderAddress: sender.Hex(), Nonce: int64(tx.Nonce()), ChainID: 31337}
	got, err := InspectPersistedPayout(context.Background(), client, identity, raw, 2)
	if err != nil || !got.Confirmed || got.Confirmations != 2 {
		t.Fatalf("journal finality=%+v err=%v", got, err)
	}
	svc.height = "0x64"
	got, err = InspectPersistedPayout(context.Background(), client, identity, raw, 2)
	if err != nil || got.Confirmed || got.Confirmations != 1 {
		t.Fatalf("journal pending=%+v err=%v", got, err)
	}
	identity.Nonce++
	if _, err = InspectPersistedPayout(context.Background(), client, identity, raw, 2); err == nil {
		t.Fatal("mismatched durable nonce accepted")
	}
}

// Iter2997: an HTTP receipt outage and a missing receipt must not turn a
// signed journal into a final payout or grant automatic resend permission.
func TestPersistedRecovery2997HTTPMissingAndOutage(t *testing.T) {
	client, svc, closeFn, raw, hash := signedRecoveryHTTP2993(t)
	defer closeFn()
	var tx types.Transaction
	if err := tx.UnmarshalBinary(raw); err != nil {
		t.Fatal(err)
	}
	sender, err := types.Sender(types.LatestSignerForChainID(big.NewInt(31337)), &tx)
	if err != nil {
		t.Fatal(err)
	}
	identity := PersistedPayoutIdentity{TxHash: hash.Hex(), SenderAddress: sender.Hex(), Nonce: int64(tx.Nonce()), ChainID: 31337}
	svc.outage = true
	got, err := InspectPersistedPayout(context.Background(), client, identity, raw, 2)
	if err == nil || got.Confirmed {
		t.Fatalf("outage=%+v err=%v", got, err)
	}
	svc.outage = false
	svc.missing = true
	got, err = InspectPersistedPayout(context.Background(), client, identity, raw, 2)
	if err != nil || got.ReceiptFound || got.Confirmed {
		t.Fatalf("missing=%+v err=%v", got, err)
	}
	svc.missing = false
	got, err = InspectPersistedPayout(context.Background(), client, identity, raw, 2)
	if err != nil || !got.Confirmed {
		t.Fatalf("restored=%+v err=%v", got, err)
	}
}

// Iter2998: the header changes only after initial inspection, while the
// persisted payout verifier is performing its additional canonical checks.
func TestPersistedRecovery2998HTTPLateReorg(t *testing.T) {
	client, svc, closeFn, raw, hash := signedRecoveryHTTP2993(t)
	defer closeFn()
	var tx types.Transaction
	if err := tx.UnmarshalBinary(raw); err != nil {
		t.Fatal(err)
	}
	sender, err := types.Sender(types.LatestSignerForChainID(big.NewInt(31337)), &tx)
	if err != nil {
		t.Fatal(err)
	}
	identity := PersistedPayoutIdentity{TxHash: hash.Hex(), SenderAddress: sender.Hex(), Nonce: int64(tx.Nonce()), ChainID: 31337}
	// InspectSignedAttempt performs three header reads; the fourth belongs to
	// InspectPersistedPayout. Change the canonical hash at that boundary.
	svc.flipAt = 4
	svc.replacement = &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(1), GasLimit: 30000000}
	got, err := InspectPersistedPayout(context.Background(), client, identity, raw, 2)
	if err == nil || got.Confirmed {
		t.Fatalf("late reorg finalized payout=%+v err=%v", got, err)
	}
	svc.flipAt = 0
	got, err = InspectPersistedPayout(context.Background(), client, identity, raw, 2)
	if err != nil || !got.Confirmed {
		t.Fatalf("recovered=%+v err=%v", got, err)
	}
}
