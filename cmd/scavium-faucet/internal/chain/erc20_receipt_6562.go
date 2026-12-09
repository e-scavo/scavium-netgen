package chain

import (
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var transferTopic6562 = crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)"))

// VerifiedERC20Transfer6562 prevents a successful EVM receipt from silently
// being counted as an ERC20 payout when transfer() returned false. Only the
// exact contract/recipient/value Transfer event qualifies; unknown contracts
// and missing/multiple contradictory logs fail closed.
func VerifiedERC20Transfer6562(claim domain.Claim, receipt *types.Receipt, distributor common.Address) bool {
	if distributor == (common.Address{}) || claim.TokenType != domain.TokenTypeERC20 || receipt == nil || receipt.Status != types.ReceiptStatusSuccessful || claim.TokenAddress == (common.Address{}) || claim.AmountWei == nil || claim.AmountWei.Sign() <= 0 {
		return false
	}
	count := 0
	for _, log := range receipt.Logs {
		if log == nil || log.Address != claim.TokenAddress || len(log.Topics) != 3 || log.Topics[0] != transferTopic6562 || len(log.Data) != 32 {
			continue
		}
		if log.Topics[2] != common.BytesToHash(common.LeftPadBytes(claim.Address.Bytes(), 32)) {
			continue
		}
		if log.Topics[1] != common.BytesToHash(common.LeftPadBytes(distributor.Bytes(), 32)) {
			return false
		}
		value := new(big.Int).SetBytes(log.Data)
		if value.Cmp(claim.AmountWei) != 0 {
			return false
		}
		count++
	}
	return count == 1
}
