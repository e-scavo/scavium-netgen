package chain

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// SignedAttemptSource is implemented by durable journals. It deliberately
// exposes no mutation methods to the inspection pipeline.
type SignedAttemptSource interface {
	ListUnresolvedSignedAttempts(context.Context) ([]DurableAttemptRecord, error)
}

// DurableAttemptRecord contains both the signed transaction and its journal
// metadata. Inspection validates all metadata before trusting chain evidence.
type DurableAttemptRecord struct {
	ClaimID string
	Hash    common.Hash
	Signed  []byte
	Nonce   uint64
	Sender  common.Address
	ChainID int64
}

// InspectJournal reads and validates durable evidence, then inspects each
// transaction. It never acknowledges, retries, or rebroadcasts a payout.
func InspectJournal(ctx context.Context, source SignedAttemptSource, client ChainClient, confirmations uint64) ([]SignedAttemptReport, error) {
	if source == nil {
		return nil, fmt.Errorf("missing durable attempt source")
	}
	records, err := source.ListUnresolvedSignedAttempts(ctx)
	if err != nil {
		return nil, fmt.Errorf("read durable signed attempts: %w", err)
	}
	reports := make([]SignedAttemptReport, 0, len(records))
	for _, a := range records {
		report := SignedAttemptReport{ClaimID: a.ClaimID}
		if a.ClaimID == "" || a.Sender == (common.Address{}) || a.Hash == (common.Hash{}) || len(a.Signed) == 0 || a.ChainID <= 0 {
			report.Err = fmt.Errorf("invalid durable attempt metadata for claim %q", a.ClaimID)
		} else {
			report.Err = validateSignedAttemptMetadata(a)
			if report.Err == nil {
				report.Inspection, report.Err = InspectSignedAttempt(ctx, client, a.ChainID, a.Hash, a.Signed, confirmations)
			}
		}
		reports = append(reports, report)
	}
	return reports, nil
}

func validateSignedAttemptMetadata(a DurableAttemptRecord) error {
	var tx types.Transaction
	if err := tx.UnmarshalBinary(a.Signed); err != nil {
		return fmt.Errorf("decode signed attempt metadata: %w", err)
	}
	if tx.Nonce() != a.Nonce {
		return fmt.Errorf("nonce mismatch for claim %q", a.ClaimID)
	}
	signer := types.LatestSignerForChainID(big.NewInt(a.ChainID))
	sender, err := types.Sender(signer, &tx)
	if err != nil {
		return fmt.Errorf("recover signed attempt sender: %w", err)
	}
	if sender != a.Sender {
		return fmt.Errorf("sender mismatch for claim %q", a.ClaimID)
	}
	return nil
}
