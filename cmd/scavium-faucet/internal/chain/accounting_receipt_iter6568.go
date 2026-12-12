package chain

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// SnapshotAccountingReceipt6568 shares the watcher's complete receipt/log
// validation with read-only accounting maintenance. The returned receipt owns
// its buffers: later RPC calls cannot mutate an already checked observation.
// The digest binds the full receipt, including effective gas price and logs;
// it is evidence identity, never an Ethereum canonical block hash.
func SnapshotAccountingReceipt6568(receipt *types.Receipt) (*types.Receipt, common.Hash, error) {
	if err := validateReceiptEvidence676(receipt, "accounting-reconciliation"); err != nil {
		return nil, common.Hash{}, err
	}
	snapshot := snapshotReceipt685(receipt)
	digest, err := receiptEvidenceDigest739(snapshot)
	if err != nil {
		return nil, common.Hash{}, err
	}
	return snapshot, digest, nil
}
