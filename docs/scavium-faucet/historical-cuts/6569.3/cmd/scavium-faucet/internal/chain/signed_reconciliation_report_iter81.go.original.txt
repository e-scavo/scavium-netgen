package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"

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
	// Iter970: do not allocate or copy signed envelopes for a batch already
	// cancelled. Preserve one diagnostic for every journal record.
	if ctx == nil || ctx.Err() != nil {
		var err error = errors.New("durable inspection requires context")
		if ctx != nil {
			err = ctx.Err()
		}
		reports := make([]SignedAttemptReport, len(attempts))
		for i := range attempts {
			reports[i] = SignedAttemptReport{ClaimID: attempts[i].ClaimID, Err: err}
		}
		return reports
	}
	// Freeze the complete batch before contacting RPC: a client callback must
	// not be able to alter later signed envelopes while earlier ones are read.
	// Oversized payloads are rejected without copying attacker-controlled bytes.
	frozen := make([]DurableSignedAttempt, len(attempts))
	oversized := make([]bool, len(attempts))
	for i, a := range attempts {
		frozen[i] = a
		frozen[i].Signed = nil
	}
	for i, a := range attempts {
		// A cancellation during snapshot construction must not force copies of
		// the remaining potentially large signed payloads. Metadata remains
		// intact so every journal entry still receives its own report.
		if err := ctx.Err(); err != nil {
			break
		}
		if len(a.Signed) > 128*1024 {
			oversized[i] = true
			frozen[i].Signed = nil
		} else {
			frozen[i].Signed = append([]byte(nil), a.Signed...)
		}
	}
	// Duplicate durable claim identities are ambiguous in an operator report.
	// Reject every occurrence, rather than letting a later entry appear to
	// supersede an earlier signed transaction.
	counts := make(map[string]int, len(frozen))
	for _, a := range frozen {
		counts[a.ClaimID]++
	}
	// Validate immutable signed identities for the entire batch before any RPC.
	// This prevents malformed later records from reaching a provider and makes
	// validation independent of RPC callbacks that can mutate caller state.
	preflight := make([]error, len(frozen))
	for i, a := range frozen {
		// Cancellation is authoritative even during CPU-only preflight. Avoid
		// parsing later envelopes after the caller has abandoned recovery.
		if ctx == nil || ctx.Err() != nil {
			break
		}
		if !validJournalClaimID801(a.ClaimID) || counts[a.ClaimID] > 1 || a.Hash == (common.Hash{}) || a.ChainID <= 0 || confirmations == 0 || len(a.Signed) == 0 || oversized[i] {
			continue // Preserve established per-claim diagnostics below.
		}
		var tx types.Transaction
		if err := tx.UnmarshalBinary(a.Signed); err != nil {
			preflight[i] = fmt.Errorf("decode durable signed envelope for claim %q: %w", a.ClaimID, err)
		} else if tx.Hash() != a.Hash || tx.ChainId() == nil || tx.ChainId().Cmp(big.NewInt(a.ChainID)) != 0 || !tx.Protected() {
			preflight[i] = fmt.Errorf("durable signed identity mismatch for claim %q", a.ClaimID)
		} else if _, err := types.Sender(types.LatestSignerForChainID(big.NewInt(a.ChainID)), &tx); err != nil {
			preflight[i] = fmt.Errorf("invalid durable signature for claim %q: %w", a.ClaimID, err)
		}
	}
	reports := make([]SignedAttemptReport, 0, len(frozen))
	for i, a := range frozen {
		report := SignedAttemptReport{ClaimID: a.ClaimID}
		// A canceled batch must never start another RPC inspection. Preserve
		// one report per input so operators cannot mistake omitted attempts
		// for resolved or absent durable journal entries.
		if ctx == nil {
			report.Err = errors.New("durable inspection requires context")
		} else if err := ctx.Err(); err != nil {
			report.Err = err
		} else if !validJournalClaimID801(a.ClaimID) {
			report.Err = fmt.Errorf("invalid claim ID in durable signed attempt")
		} else if counts[a.ClaimID] > 1 {
			report.Err = fmt.Errorf("duplicate durable claim ID %q in inspection batch", a.ClaimID)
		} else if a.Hash == (common.Hash{}) || a.ChainID <= 0 {
			report.Err = fmt.Errorf("invalid durable signed attempt identity for claim %q", a.ClaimID)
		} else if confirmations == 0 {
			report.Err = fmt.Errorf("durable inspection requires positive confirmation threshold for claim %q", a.ClaimID)
		} else if oversized[i] {
			report.Err = fmt.Errorf("signed attempt envelope too large for claim %q", a.ClaimID)
		} else if len(a.Signed) == 0 {
			report.Err = fmt.Errorf("missing durable signed envelope for claim %q", a.ClaimID)
		} else if preflight[i] != nil {
			report.Err = preflight[i]
		} else {
			report.Inspection, report.Err = InspectSignedAttempt(ctx, client, a.ChainID, a.Hash, a.Signed, confirmations)
			// A canceled RPC cannot yield an authoritative inspection result.
			if err := ctx.Err(); err != nil {
				report.Inspection = SignedAttemptInspection{}
				report.Err = err
			}
		}
		reports = append(reports, report)
	}
	return reports
}
