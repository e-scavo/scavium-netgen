package sqlite

import (
	"context"
	"fmt"
	"sort"
	"time"
)

// StrandedReservation is an operator-only diagnostic. Absence of a signed
// journal row is NOT proof that a transaction was never broadcast (older
// senders or external processes may have sent one).
type StrandedReservation struct {
	ClaimID          string
	UpdatedAt        time.Time
	HasSignedHistory bool
}

// ListStrandedSendingReservations lists all claims still in sending state,
// including those with resolved or unresolved signed history. It never
// changes claim state, clears a journal, or authorizes rebroadcast.
// A malformed timestamp or inaccessible journal fails the entire operation.
func (s *Store) ListStrandedSendingReservations(ctx context.Context) ([]StrandedReservation, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("sending reservations require initialized sqlite store")
	}
	if ctx == nil {
		return nil, fmt.Errorf("sending reservations require context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
 SELECT r.id, r.updated_at,
        EXISTS(SELECT 1 FROM signed_transaction_attempts a WHERE a.claim_id = r.id)
 FROM requests r WHERE r.status = 'sending' ORDER BY r.id ASC`)
	if err != nil {
		return nil, fmt.Errorf("inspect sending reservations: %w", err)
	}
	defer rows.Close()
	result := make([]StrandedReservation, 0)
	for rows.Next() {
		var item StrandedReservation
		var timestamp string
		var history int
		if err := rows.Scan(&item.ClaimID, &timestamp, &history); err != nil {
			return nil, fmt.Errorf("scan sending reservation: %w", err)
		}
		if item.ClaimID == "" || (history != 0 && history != 1) {
			return nil, fmt.Errorf("invalid sending reservation metadata")
		}
		item.UpdatedAt, err = time.Parse(time.RFC3339Nano, timestamp)
		if err != nil {
			return nil, fmt.Errorf("invalid sending timestamp for claim %s: %w", item.ClaimID, err)
		}
		item.HasSignedHistory = history == 1
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sending reservations: %w", err)
	}
	// Iter1833: sort only after validating the complete inventory. SQLite date
	// arithmetic rounds fractional seconds and cannot be authoritative for
	// recovery chronology. The stable claim-ID tie break is intentional.
	sort.Slice(result, func(i, j int) bool {
		if result[i].UpdatedAt.Equal(result[j].UpdatedAt) {
			return result[i].ClaimID < result[j].ClaimID
		}
		return result[i].UpdatedAt.Before(result[j].UpdatedAt)
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
