package sqlite

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// validRecheckedTerminalEvidence5184 is the last fail-closed boundary before
// the legacy durable resolver. Do not rely on the first batch preflight: RPC
// evidence can change while another claim is being processed.
func validRecheckedTerminalEvidence5184(original, current chain.SignedAttemptInspection, minimum uint64) bool {
	return current.Hash == original.Hash && current.ReceiptFound && current.Confirmed && !current.Reverted &&
		current.ReceiptStatus == types.ReceiptStatusSuccessful && current.ReceiptStatus == original.ReceiptStatus &&
		current.BlockNumber != 0 && current.BlockNumber <= math.MaxInt64 && current.BlockNumber == original.BlockNumber &&
		current.BlockHash != (common.Hash{}) && current.BlockHash == original.BlockHash &&
		current.GasUsed >= 21000 && current.GasUsed <= math.MaxInt64 && current.GasUsed == original.GasUsed &&
		current.ReceiptEvidenceHash != (common.Hash{}) && current.ReceiptEvidenceHash == original.ReceiptEvidenceHash &&
		current.Confirmations >= minimum && current.Confirmations <= math.MaxInt64
}
