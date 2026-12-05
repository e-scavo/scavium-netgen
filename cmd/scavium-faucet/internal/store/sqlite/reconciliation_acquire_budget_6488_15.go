package sqlite

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// acquireReconciliationFenceBounded6488_15 only extends the SQLite BUSY
// acquisition window used by renewing recovery preflights. The generic fence
// API keeps its historical retry budget. No lease exists before an acquisition
// succeeds; the TTL is computed fresh inside each transaction attempt.
//
// A live owner, durable broadcast barrier, malformed fence, invalid input or
// cancellation terminates immediately. An attempt can succeed only when the
// checked ownership and RPC barriers are committed atomically in SQLite.
func (s *Store) acquireReconciliationFenceBounded6488_15(ctx context.Context, owner string, ttl time.Duration) (*ReconciliationFence, error) {
	if s == nil || s.db == nil || ctx == nil {
		return nil, errors.New("reconciliation acquisition requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validFenceInput(owner, ttl) {
		return nil, errors.New("invalid reconciliation fence owner or TTL")
	}

	// Never wait indefinitely when an operator supplies context.Background.
	// The caller's earlier deadline/cancellation remains authoritative.
	attemptCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	start := time.Now()
	var lastErr error
	for attempt := 0; attempt < 250; attempt++ {
		if err := attemptCtx.Err(); err != nil {
			return nil, fmt.Errorf("acquisition elapsed=%s: %w", time.Since(start).Truncate(time.Millisecond), err)
		}
		token, err := s.acquireReconciliationFenceOnce1851(attemptCtx, owner, ttl)
		// If acquisition committed just as cancellation reached the caller,
		// retain the token so cleanup can target exactly that generation.
		// This branch does not authorize an operator pass after cancellation.
		if err == nil {
			if attemptCtx.Err() != nil {
				cleanupErr := s.releaseReconciliationFenceBounded6488_14(*token)
				return nil, errors.Join(attemptCtx.Err(), cleanupErr)
			}
			return token, nil
		}
		lastErr = err
		if !isSQLiteBusyReservation(err) {
			return nil, fmt.Errorf("acquisition elapsed=%s: %w", time.Since(start).Truncate(time.Millisecond), err)
		}
		// Do not retry an unrelated authority error or a canceled operation.
		// A fresh transaction on the next attempt rereads all persisted guards.
		if err := attemptCtx.Err(); err != nil {
			return nil, fmt.Errorf("acquisition elapsed=%s: %w", time.Since(start).Truncate(time.Millisecond), err)
		}
		pause := time.NewTimer(60 * time.Millisecond)
		select {
		case <-attemptCtx.Done():
			pause.Stop()
			return nil, fmt.Errorf("acquisition elapsed=%s: %w", time.Since(start).Truncate(time.Millisecond), attemptCtx.Err())
		case <-pause.C:
		}
	}
	return nil, fmt.Errorf("acquisition retry budget exhausted after %s: %w", time.Since(start).Truncate(time.Millisecond), lastErr)
}
