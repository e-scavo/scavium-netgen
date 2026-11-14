package chain

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
)

// DurableSignedAttempt is the minimal journal projection needed for read-only
// reconciliation. No state transition or retransmission is performed here.
type DurableSignedAttempt struct {
	ClaimID string
	Hash    common.Hash
	Signed  []byte
	ChainID int64
}

type SignedAttemptReport struct {
	ClaimID    string
	Inspection SignedAttemptInspection
	Err        error
}

// InspectDurableAttempts inspects every attempt, including when one RPC call
// fails. Callers must treat any error, missing receipt, or insufficient
// confirmations as unresolved; no result grants permission to retry a payout.
func InspectDurableAttempts(ctx context.Context, client ChainClient, attempts []DurableSignedAttempt, confirmations uint64) []SignedAttemptReport {
	reports := make([]SignedAttemptReport, 0, len(attempts))
	for _, a := range attempts {
		report := SignedAttemptReport{ClaimID: a.ClaimID}
		if a.ClaimID == "" {
			report.Err = fmt.Errorf("missing claim ID in durable signed attempt")
		} else {
			report.Inspection, report.Err = InspectSignedAttempt(ctx, client, a.ChainID, a.Hash, a.Signed, confirmations)
		}
		reports = append(reports, report)
	}
	return reports
}
