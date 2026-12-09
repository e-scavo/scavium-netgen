package chain

import (
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestIter6562ERC20ReceiptTransferRequired(t *testing.T) {
	token := common.HexToAddress("0x1111111111111111111111111111111111111111")
	from := common.HexToAddress("0x2222222222222222222222222222222222222222")
	to := common.HexToAddress("0x3333333333333333333333333333333333333333")
	claim := domain.Claim{TokenType: domain.TokenTypeERC20, TokenAddress: token, Address: to, AmountWei: big.NewInt(21)}
	log := &types.Log{Address: token, Topics: []common.Hash{transferTopic6562, common.BytesToHash(common.LeftPadBytes(from.Bytes(), 32)), common.BytesToHash(common.LeftPadBytes(to.Bytes(), 32))}, Data: common.LeftPadBytes(big.NewInt(21).Bytes(), 32)}
	r := &types.Receipt{Status: types.ReceiptStatusSuccessful, Logs: []*types.Log{log}}
	if !VerifiedERC20Transfer6562(claim, r, from) {
		t.Fatal("valid transfer unrecognized")
	}
	r.Status = types.ReceiptStatusFailed
	if VerifiedERC20Transfer6562(claim, r, from) {
		t.Fatal("reverted transfer accepted")
	}
	r.Status = types.ReceiptStatusSuccessful
	log.Data = common.LeftPadBytes(big.NewInt(22).Bytes(), 32)
	if VerifiedERC20Transfer6562(claim, r, from) {
		t.Fatal("wrong amount accepted")
	}
	log.Data = common.LeftPadBytes(big.NewInt(21).Bytes(), 32)
	r.Logs = append(r.Logs, log)
	if VerifiedERC20Transfer6562(claim, r, from) {
		t.Fatal("duplicate logs accepted")
	}
	r.Logs = []*types.Log{log}
	wrongSender := common.HexToAddress("0x4444444444444444444444444444444444444444")
	if VerifiedERC20Transfer6562(claim, r, wrongSender) {
		t.Fatal("wrong source credited")
	}
	r.Logs = nil
	if VerifiedERC20Transfer6562(claim, r, from) {
		t.Fatal("missing transfer log accepted")
	}
}
