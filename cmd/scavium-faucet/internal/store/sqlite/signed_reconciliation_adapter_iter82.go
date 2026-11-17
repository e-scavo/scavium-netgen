package sqlite

import (
	"context"
	"errors"
	"math"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

type journalInspectionAdapter struct{ store *Store }

func (a journalInspectionAdapter) ListUnresolvedSignedAttempts(ctx context.Context) ([]chain.DurableAttemptRecord, error) {
	records, err := a.store.ListUnresolvedSignedAttempts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]chain.DurableAttemptRecord, 0, len(records))
	for _, r := range records {
		out = append(out, chain.DurableAttemptRecord{ClaimID: r.ClaimID, Hash: r.Hash, Signed: r.Signed, Nonce: r.Nonce, Sender: r.Sender, ChainID: r.ChainID})
	}
	return out, nil
}

// InspectUnresolvedSignedTransactions is read-only. In particular, a missing
// receipt never releases a claim or permits rebroadcasting its transaction.
func (s *Store) InspectUnresolvedSignedTransactions(ctx context.Context, client chain.ChainClient, confirmations uint64) ([]chain.SignedAttemptReport, error) {
	if s == nil || s.db == nil || ctx == nil || nilChainClient328(client) || confirmations == 0 || confirmations > math.MaxInt64 {
		return nil, errors.New("invalid signed journal inspection configuration")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return chain.InspectJournal(ctx, journalInspectionAdapter{store: s}, client, confirmations)
}
