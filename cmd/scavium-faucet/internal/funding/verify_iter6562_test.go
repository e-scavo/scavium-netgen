package funding

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type chainEvidenceFixture6562 struct {
	chainID *big.Int
	tx      *types.Transaction
	receipt *types.Receipt
	header  *types.Header
	height  uint64
}

func (f *chainEvidenceFixture6562) ChainID(context.Context) (*big.Int, error) {
	return new(big.Int).Set(f.chainID), nil
}
func (f *chainEvidenceFixture6562) TransactionByHash(_ context.Context, h common.Hash) (*types.Transaction, bool, error) {
	if f.tx != nil && f.tx.Hash() == h {
		return f.tx, false, nil
	}
	return nil, false, errors.New("missing")
}
func (f *chainEvidenceFixture6562) TransactionReceipt(_ context.Context, h common.Hash) (*types.Receipt, error) {
	if f.receipt != nil && f.receipt.TxHash == h {
		return f.receipt, nil
	}
	return nil, errors.New("receipt missing")
}
func (f *chainEvidenceFixture6562) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	return f.header, nil
}
func (f *chainEvidenceFixture6562) BlockNumber(context.Context) (uint64, error) { return f.height, nil }

func TestIter6562VerifiedDepositsRejectForgedChainOrAmount(t *testing.T) {
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	distributor := common.HexToAddress("0x5555555555555555555555555555555555555555")
	token := common.HexToAddress("0xE8169c2f1285302629a0a99cB852a9f9829047E9")
	chain := big.NewInt(1987374788)
	header := &types.Header{Number: big.NewInt(100), Time: 1234}
	data := make([]byte, 68)
	copy(data[:4], []byte{0xa9, 0x05, 0x9c, 0xbb})
	copy(data[16:36], distributor.Bytes())
	copy(data[36:68], common.LeftPadBytes(big.NewInt(2000000000000000000).Bytes(), 32))
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{To: &token, Gas: 100000, GasPrice: big.NewInt(1000), Value: big.NewInt(0), Data: data}), types.LatestSignerForChainID(chain), key)
	if err != nil {
		t.Fatal(err)
	}
	log := &types.Log{Address: token, Topics: []common.Hash{erc20TransferSignature, common.BytesToHash(common.LeftPadBytes(owner.Bytes(), 32)), common.BytesToHash(common.LeftPadBytes(distributor.Bytes(), 32))}, Data: common.LeftPadBytes(big.NewInt(2000000000000000000).Bytes(), 32)}
	fixture := &chainEvidenceFixture6562{chainID: chain, tx: signed, receipt: &types.Receipt{TxHash: signed.Hash(), Status: types.ReceiptStatusSuccessful, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Logs: []*types.Log{log}}, header: header, height: 112}
	check := func(asset string) (Evidence, error) {
		return VerifyDeposit(ctx, fixture, signed.Hash(), chain.Int64(), 10, owner, distributor, token, "sctest1-pilot-1", "sctest1", asset)
	}
	evidence, err := check("erc20")
	if err != nil || evidence.Amount.Cmp(big.NewInt(2000000000000000000)) != 0 {
		t.Fatalf("valid ERC20 deposit not accepted: %+v %v", evidence, err)
	}
	// Same signed ERC20 transfer cannot be credited as native SCV.
	if _, err = check("scv"); !errors.Is(err, ErrInvalidDeposit) {
		t.Fatalf("ERC20 masqueraded as SCV: %v", err)
	}
	fixture.height = 108
	if _, err = check("erc20"); !errors.Is(err, ErrNotConfirmed) {
		t.Fatalf("immature credit: %v", err)
	}
	fixture.height = 112
	log.Data = common.LeftPadBytes(big.NewInt(1).Bytes(), 32)
	if _, err = check("erc20"); !errors.Is(err, ErrInvalidDeposit) {
		t.Fatalf("false amount credit: %v", err)
	}
	log.Data = common.LeftPadBytes(big.NewInt(2000000000000000000).Bytes(), 32)
	fixture.receipt.Logs = nil
	if _, err = check("erc20"); !errors.Is(err, ErrInvalidDeposit) {
		t.Fatalf("missing Transfer log: %v", err)
	}
	fixture.receipt.Logs = []*types.Log{log}
	fixture.header = &types.Header{Number: big.NewInt(100), Time: 5678}
	if _, err = check("erc20"); !errors.Is(err, ErrInvalidDeposit) {
		t.Fatalf("reorged receipt accepted: %v", err)
	}
	fixture.header = header
	fixture.receipt.Status = types.ReceiptStatusFailed
	if _, err = check("erc20"); !errors.Is(err, ErrInvalidDeposit) {
		t.Fatalf("reverted transfer credited: %v", err)
	}
	fixture.receipt.Status = types.ReceiptStatusSuccessful
	fixture.chainID = big.NewInt(1)
	if _, err = check("erc20"); !errors.Is(err, ErrInvalidDeposit) {
		t.Fatalf("wrong network credited: %v", err)
	}
	// Native SCV uses a signed direct value transfer from the owner.
	fixture.chainID = chain
	native, err := types.SignTx(types.NewTx(&types.LegacyTx{To: &distributor, Gas: 21000, GasPrice: big.NewInt(1000), Value: big.NewInt(123456)}), types.LatestSignerForChainID(chain), key)
	if err != nil {
		t.Fatal(err)
	}
	fixture.tx = native
	fixture.receipt = &types.Receipt{TxHash: native.Hash(), Status: types.ReceiptStatusSuccessful, BlockNumber: big.NewInt(100), BlockHash: header.Hash()}
	credit, err := VerifyDeposit(ctx, fixture, native.Hash(), chain.Int64(), 10, owner, distributor, token, "sctest1-pilot-1", "sctest1", "scv")
	if err != nil || credit.Amount.String() != "123456" {
		t.Fatalf("native deposit failed: %+v %v", credit, err)
	}
}
