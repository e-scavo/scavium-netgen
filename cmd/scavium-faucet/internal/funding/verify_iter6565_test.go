package funding

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Synthetic signed transactions exercise real ECDSA recovery. They do not
// purport to be the real transaction for which no raw signature was supplied.
type depositRPC6565 struct {
	*chainEvidenceFixture6562
	owner          common.Address
	distributor    common.Address
	token          common.Address
	asset          string
	published      canonicalrpc.Block
	publishedAfter *canonicalrpc.Block
	receiptAfter   *types.Receipt
	headAfter      *uint64
	fail           string
	err            error
	receiptCalls   int
	canonicalCalls int
	headCalls      int
	headerCalls    int
}

func (f *depositRPC6565) ChainID(ctx context.Context) (*big.Int, error) {
	if f.fail == "chain.id" {
		return nil, f.err
	}
	return f.chainEvidenceFixture6562.ChainID(ctx)
}

func (f *depositRPC6565) TransactionByHash(ctx context.Context, h common.Hash) (*types.Transaction, bool, error) {
	if f.fail == "transaction.read" {
		return nil, false, f.err
	}
	return f.chainEvidenceFixture6562.TransactionByHash(ctx, h)
}

func (f *depositRPC6565) TransactionReceipt(ctx context.Context, h common.Hash) (*types.Receipt, error) {
	f.receiptCalls++
	stage := "receipt.read"
	if f.receiptCalls > 1 {
		stage = "receipt.recheck"
	}
	if f.fail == stage {
		return nil, f.err
	}
	if f.receiptCalls > 1 && f.receiptAfter != nil {
		return f.receiptAfter, nil
	}
	return f.chainEvidenceFixture6562.TransactionReceipt(ctx, h)
}

func (f *depositRPC6565) BlockNumber(context.Context) (uint64, error) {
	f.headCalls++
	stage := "confirmations.read"
	if f.headCalls > 1 {
		stage = "confirmations.recheck"
	}
	if f.fail == stage {
		return 0, f.err
	}
	if f.headCalls > 1 && f.headAfter != nil {
		return *f.headAfter, nil
	}
	return f.height, nil
}

func (f *depositRPC6565) HeaderByNumber(ctx context.Context, n *big.Int) (*types.Header, error) {
	f.headerCalls++
	stage := "header.read"
	if f.headerCalls > 1 {
		stage = "header.recheck"
	}
	if f.fail == stage {
		return nil, f.err
	}
	return f.chainEvidenceFixture6562.HeaderByNumber(ctx, n)
}

func (f *depositRPC6565) CanonicalRPCBlockByNumber6488_18(context.Context, *big.Int) (canonicalrpc.Block, error) {
	f.canonicalCalls++
	stage := "canonical.read"
	if f.canonicalCalls > 1 {
		stage = "canonical.recheck"
	}
	if f.fail == stage {
		return canonicalrpc.Block{}, f.err
	}
	if f.canonicalCalls > 1 && f.publishedAfter != nil {
		return *f.publishedAfter, nil
	}
	return f.published, nil
}

func newDepositRPC6565(t *testing.T, asset string) *depositRPC6565 {
	t.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	distributor := common.HexToAddress("0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4")
	token := common.HexToAddress("0xE8169c2f1285302629a0a99cB852a9f9829047E9")
	header := &types.Header{Number: big.NewInt(9195186), Difficulty: new(big.Int), Time: 1796920000, Extra: []byte("synthetic QBFT regression fields; not real block RLP")}
	published := common.HexToHash("0x7ed73135eadaa2208048b9f46ffd299d377ebf98ef0ed1551c6dd57f515adac8")
	chainID := big.NewInt(1987374788)
	amount := big.NewInt(2000000000000000000)
	data := make([]byte, 68)
	copy(data, []byte{0xa9, 0x05, 0x9c, 0xbb})
	copy(data[16:36], distributor.Bytes())
	copy(data[36:], common.LeftPadBytes(amount.Bytes(), 32))
	txData := &types.LegacyTx{Nonce: 1, To: &token, Gas: 100000, GasPrice: big.NewInt(1000), Value: new(big.Int), Data: data}
	if asset == "scv" {
		txData.To, txData.Value, txData.Data = &distributor, big.NewInt(600000000), nil
	}
	tx, err := types.SignTx(types.NewTx(txData), types.LatestSignerForChainID(chainID), key)
	if err != nil {
		t.Fatal(err)
	}
	receipt := &types.Receipt{TxHash: tx.Hash(), BlockNumber: new(big.Int).Set(header.Number), BlockHash: published, Status: types.ReceiptStatusSuccessful, GasUsed: 51527}
	if asset == "erc20" {
		receipt.Logs = []*types.Log{{Address: token, Topics: []common.Hash{
			erc20TransferSignature, common.BytesToHash(common.LeftPadBytes(owner.Bytes(), 32)), common.BytesToHash(common.LeftPadBytes(distributor.Bytes(), 32)),
		}, Data: common.LeftPadBytes(amount.Bytes(), 32), BlockNumber: 9195186, BlockHash: published, TxHash: tx.Hash()}}
	}
	return &depositRPC6565{
		chainEvidenceFixture6562: &chainEvidenceFixture6562{chainID: chainID, tx: tx, receipt: receipt, header: header, height: 9195186 + 380},
		owner:                    owner, distributor: distributor, token: token, asset: asset,
		published: canonicalrpc.Block{Hash: published, Header: types.CopyHeader(header)},
	}
}

func (f *depositRPC6565) verify(ctx context.Context) (Evidence, error) {
	return VerifyDeposit(ctx, f, f.tx.Hash(), 1987374788, 1, f.owner, f.distributor, f.token, "sctest1-pilot-1", "sctest1", f.asset)
}

func TestIter6565FundingPublishedCanonicalERC20AndSCV(t *testing.T) {
	for _, asset := range []string{"erc20", "scv"} {
		t.Run(asset, func(t *testing.T) {
			f := newDepositRPC6565(t, asset)
			if f.header.Hash() == f.receipt.BlockHash {
				t.Fatal("fixture must reproduce generic/published hash divergence")
			}
			evidence, err := f.verify(context.Background())
			wantAmount := "2000000000000000000"
			if asset == "scv" {
				wantAmount = "600000000"
			}
			if err != nil || evidence.Amount == nil || evidence.Amount.String() != wantAmount || evidence.BlockHash != f.published.Hash || evidence.Owner != f.owner {
				t.Fatalf("published canonical deposit rejected: %+v %v", evidence, err)
			}
			if f.receiptCalls != 2 || f.canonicalCalls != 2 || f.headCalls != 2 {
				t.Fatalf("missing final fence: receipt=%d canonical=%d head=%d", f.receiptCalls, f.canonicalCalls, f.headCalls)
			}
		})
	}
}

func TestIter6565FundingCanonicalNegativeAndReorgs(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*depositRPC6565)
		want   error
		reason string
	}{
		{"wrong-published-hash", func(f *depositRPC6565) { f.published.Hash = common.HexToHash("0x1234") }, ErrInvalidDeposit, "canonical_hash_mismatch"},
		{"missing-published-hash", func(f *depositRPC6565) { f.published.Hash = common.Hash{} }, canonicalrpc.ErrMalformed, "canonical_unavailable"},
		{"generic-hash-is-not-fallback", func(f *depositRPC6565) { f.receipt.BlockHash = f.header.Hash(); f.published.Hash = common.Hash{} }, canonicalrpc.ErrMalformed, "canonical_unavailable"},
		{"different-published-fields", func(f *depositRPC6565) { f.published.Header.Time++ }, canonicalrpc.ErrHeaderMismatch, "canonical_unavailable"},
		{"different-published-height", func(f *depositRPC6565) { f.published.Header.Number.Add(f.published.Header.Number, big.NewInt(1)) }, canonicalrpc.ErrHeaderMismatch, "canonical_unavailable"},
		{"receipt-reorg", func(f *depositRPC6565) {
			r := *f.receipt
			r.BlockHash = common.HexToHash("0x1234")
			f.receiptAfter = &r
		}, ErrInvalidDeposit, "receipt_changed"},
		{"receipt-moved-height", func(f *depositRPC6565) { r := *f.receipt; r.BlockNumber = big.NewInt(9195187); f.receiptAfter = &r }, ErrInvalidDeposit, "receipt_changed"},
		{"stale-receipt-canonical-reorg", func(f *depositRPC6565) { b := f.published; b.Hash = common.HexToHash("0x1234"); f.publishedAfter = &b }, ErrInvalidDeposit, "canonical_hash_mismatch"},
		{"head-regressed-after-read", func(f *depositRPC6565) { n := uint64(9195186); f.headAfter = &n }, ErrNotConfirmed, "insufficient_confirmations"},
		{"inclusion-is-not-one-extra-block", func(f *depositRPC6565) { f.height = 9195186 }, ErrNotConfirmed, "insufficient_confirmations"},
		{"head-before-receipt", func(f *depositRPC6565) { f.height = 9195185 }, ErrNotConfirmed, "insufficient_confirmations"},
		{"wrong-chain", func(f *depositRPC6565) { f.chainID = big.NewInt(1) }, ErrInvalidDeposit, "chain_mismatch"},
		{"wrong-owner", func(f *depositRPC6565) { f.owner = common.HexToAddress("0x9999999999999999999999999999999999999999") }, ErrInvalidDeposit, "sender_mismatch"},
		{"failed-receipt", func(f *depositRPC6565) { f.receipt.Status = 0 }, ErrInvalidDeposit, "receipt_invalid"},
	}
	for _, asset := range []string{"erc20", "scv"} {
		for _, tc := range cases {
			t.Run(asset+"/"+tc.name, func(t *testing.T) {
				f := newDepositRPC6565(t, asset)
				tc.mutate(f)
				evidence, err := f.verify(context.Background())
				if !errors.Is(err, tc.want) || evidence.Amount != nil {
					t.Fatalf("evidence=%+v error=%v want=%v", evidence, err, tc.want)
				}
				_, reason := DepositDiagnostic6565(err)
				if reason != tc.reason {
					t.Fatalf("diagnostic=%s want=%s", reason, tc.reason)
				}
			})
		}
	}
}

func TestIter6565FundingRPCFailuresAndCancellation(t *testing.T) {
	for _, asset := range []string{"erc20", "scv"} {
		for _, stage := range []string{"chain.id", "transaction.read", "receipt.read", "confirmations.read", "header.read", "canonical.read", "receipt.recheck", "header.recheck", "canonical.recheck", "confirmations.recheck"} {
			t.Run(asset+"/"+stage, func(t *testing.T) {
				f := newDepositRPC6565(t, asset)
				f.fail, f.err = stage, errors.New("private RPC URL and provider credential must not escape")
				_, err := f.verify(context.Background())
				operation, _ := DepositDiagnostic6565(err)
				wantStage := strings.Replace(stage, "header.", "canonical.", 1)
				if !errors.Is(err, f.err) || errors.Is(err, ErrInvalidDeposit) || operation != wantStage || strings.Contains(err.Error(), "credential") {
					t.Fatalf("incorrect RPC diagnostic: op=%s error=%v", operation, err)
				}
			})
		}
	}
	f := newDepositRPC6565(t, "erc20")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.verify(ctx); !errors.Is(err, context.Canceled) || f.receiptCalls != 0 {
		t.Fatalf("canceled context did chain work: %v", err)
	}
}

func TestIter6565FundingTransferEvidenceStillRequired(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*depositRPC6565)
		reason string
	}{
		{"wrong-contract", func(f *depositRPC6565) { f.token = common.HexToAddress("0x9999999999999999999999999999999999999999") }, "token_contract_or_value"},
		{"wrong-recipient", func(f *depositRPC6565) {
			f.distributor = common.HexToAddress("0x9999999999999999999999999999999999999999")
		}, "erc20_calldata"},
		{"wrong-log-amount", func(f *depositRPC6565) { f.receipt.Logs[0].Data = common.LeftPadBytes(big.NewInt(1).Bytes(), 32) }, "erc20_log_amount"},
		{"missing-transfer", func(f *depositRPC6565) { f.receipt.Logs = nil }, "erc20_log_count"},
		{"multiple-transfers", func(f *depositRPC6565) { f.receipt.Logs = append(f.receipt.Logs, f.receipt.Logs[0]) }, "erc20_log_count"},
		{"removed-transfer", func(f *depositRPC6565) { f.receipt.Logs[0].Removed = true }, "erc20_log_removed"},
		{"erc20-is-not-scv", func(f *depositRPC6565) { f.asset = "scv" }, "native_target_or_value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newDepositRPC6565(t, "erc20")
			tc.mutate(f)
			_, err := f.verify(context.Background())
			_, reason := DepositDiagnostic6565(err)
			if !errors.Is(err, ErrInvalidDeposit) || reason != tc.reason {
				t.Fatalf("accepted altered transfer: reason=%s error=%v", reason, err)
			}
		})
	}
	// Same block/transaction/status does not excuse a changed event payload.
	f := newDepositRPC6565(t, "erc20")
	r := *f.receipt
	log := *f.receipt.Logs[0]
	log.Data = common.LeftPadBytes(big.NewInt(1).Bytes(), 32)
	r.Logs = []*types.Log{&log}
	f.receiptAfter = &r
	if _, err := f.verify(context.Background()); !errors.Is(err, ErrInvalidDeposit) {
		t.Fatalf("changed receipt transfer accepted: %v", err)
	}
	f = newDepositRPC6565(t, "scv")
	f.distributor = common.HexToAddress("0x9999999999999999999999999999999999999999")
	if _, err := f.verify(context.Background()); !errors.Is(err, ErrInvalidDeposit) {
		t.Fatalf("native deposit to wrong receiver accepted: %v", err)
	}
}

func TestIter6565ObservedSCTEST1EvidenceBoundary(t *testing.T) {
	raw, err := os.ReadFile("testdata/sctest1_deposit_observed_6565.json")
	if err != nil {
		t.Fatal(err)
	}
	var observed struct {
		TxHash      string `json:"tx_hash"`
		ReceiptHash string `json:"receipt_block_hash"`
		Published   string `json:"rpc_published_hash"`
		Generic     string `json:"generic_header_hash"`
		Block       uint64 `json:"block_number"`
		RawHeader   bool   `json:"raw_header_available"`
		RawTx       bool   `json:"raw_signed_transaction_available"`
	}
	if err := json.Unmarshal(raw, &observed); err != nil {
		t.Fatal(err)
	}
	if observed.RawHeader || observed.RawTx || observed.Block != 9195186 || observed.ReceiptHash != observed.Published || observed.Generic == observed.Published {
		t.Fatal("observed evidence was replaced with synthetic or contradictory data")
	}
	f := newDepositRPC6565(t, "erc20")
	if f.tx.Hash().Hex() == observed.TxHash {
		t.Fatal("synthetic signature must never be represented as the real transaction")
	}
	if f.published.Hash.Hex() != observed.Published || f.header.Number.Uint64() != observed.Block {
		t.Fatal("synthetic regression no longer uses the observed published identity and height")
	}
	match, err := canonicalrpc.MatchHeader(context.Background(), f, f.header, f.header.Number, common.HexToHash(observed.ReceiptHash))
	if err != nil || !match {
		t.Fatalf("published identity mismatch: %v", err)
	}
	match, err = canonicalrpc.MatchHeader(context.Background(), f, f.header, f.header.Number, common.HexToHash(observed.Generic))
	if err != nil || match {
		t.Fatalf("generic observed hash incorrectly accepted as canonical: %v", err)
	}
}
