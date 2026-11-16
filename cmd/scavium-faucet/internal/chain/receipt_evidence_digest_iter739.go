package chain

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// receiptEvidenceDigest739 hashes an isolated receipt snapshot. All independent
// observations must use the same encoding to detect cross-pass RPC drift.
func receiptEvidenceDigest739(receipt *types.Receipt) (common.Hash, error) {
	if receipt == nil {
		return common.Hash{}, fmt.Errorf("missing receipt evidence")
	}
	encoded, err := json.Marshal(snapshotReceipt685(receipt))
	if err != nil {
		return common.Hash{}, fmt.Errorf("encode receipt evidence: %w", err)
	}
	digest := sha256.Sum256(encoded)
	return common.BytesToHash(digest[:]), nil
}
