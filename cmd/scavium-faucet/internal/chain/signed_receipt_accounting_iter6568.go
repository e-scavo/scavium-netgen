package chain

import (
	"errors"

	"github.com/ethereum/go-ethereum/core/types"
)

// VerifiedReceipt6568 returns an owned copy of the exact receipt accepted by
// InspectSignedAttempt. The private snapshot prevents an aggregate report with
// fabricated fee/log fields from authorizing funded settlement. Legacy native
// callers may still use the historical inspection fields without this method.
func (e SignedAttemptInspection) VerifiedReceipt6568() (*types.Receipt, error) {
	r := snapshotReceipt685(e.receipt6568)
	if r == nil || !e.ReceiptFound || r.BlockNumber == nil || !r.BlockNumber.IsUint64() ||
		r.TxHash != e.Hash || r.BlockHash != e.BlockHash || r.BlockNumber.Uint64() != e.BlockNumber ||
		r.GasUsed != e.GasUsed || r.Status != e.ReceiptStatus || e.EffectiveGasPrice == nil ||
		r.EffectiveGasPrice == nil || r.EffectiveGasPrice.Cmp(e.EffectiveGasPrice) != 0 {
		return nil, errors.New("funded recovery requires the inspected canonical receipt")
	}
	digest, err := receiptEvidenceDigest739(r)
	if err != nil || digest != e.ReceiptEvidenceHash {
		return nil, errors.New("funded recovery receipt evidence differs from inspection")
	}
	return r, nil
}
