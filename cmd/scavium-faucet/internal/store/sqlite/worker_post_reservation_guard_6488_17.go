package sqlite

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// ValidatePostReservationForPayout6488_17 is a *different* operation from
// startup reconciliation. A worker has just atomically changed exactly one
// queued claim to sending. Startup recovery must treat an unsigned sending
// reservation as ambiguous, but doing the same after this worker's own
// reservation would always strand every live payout before signing it.
//
// This narrowly-scoped gate allows ONLY the caller's unchanged, freshly
// reserved claim without any signed history. It keeps the reconciliation
// fence, the historical journal integrity checks and the broadcast barrier.
// It never releases, requeues, signs or broadcasts any claim.
func (s *Store) ValidatePostReservationForPayout6488_17(ctx context.Context, claim domain.Claim, owner string, ttl time.Duration) (err error) {
	if s == nil || s.db == nil || ctx == nil {
		return errors.New("post-reservation gate requires store and context")
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	// A snapshot from a previous run can never be passed off as the new
	// reservation from this worker poll, even if a buggy adapter replays it.
	if lag := time.Since(claim.UpdatedAt); lag > 2*time.Minute || lag < -5*time.Second {
		return errors.New("post-reservation gate requires a fresh dequeue timestamp")
	}
	if strings.TrimSpace(claim.ID) == "" || claim.ID != strings.TrimSpace(claim.ID) ||
		claim.Status != domain.ClaimStatusSending || claim.UpdatedAt.IsZero() ||
		claim.AmountWei == nil || claim.AmountWei.Sign() <= 0 {
		return errors.New("post-reservation gate requires an identified sending claim")
	}
	token, e := s.acquireReconciliationFenceBounded6488_15(ctx, owner, ttl)
	if e != nil {
		return fmt.Errorf("post-reservation reconciliation fence: %w", e)
	}
	// Even on an inspection error, the exact generation must be released.
	// A failed cleanup is fatal and must never authorize the sender.
	defer func() {
		if releaseErr := s.releaseReconciliationFenceBounded6488_14(*token); releaseErr != nil {
			err = errors.Join(err, fmt.Errorf("post-reservation fence release: %w", releaseErr))
		}
	}()

	checkBarrier := func() error {
		barrier, barrierErr := s.HasDurableBroadcastBarrier2770(ctx)
		if barrierErr != nil {
			return fmt.Errorf("post-reservation broadcast barrier: %w", barrierErr)
		}
		if barrier {
			return errors.New("post-reservation blocked by durable RPC broadcast barrier")
		}
		return nil
	}
	if e := checkBarrier(); e != nil {
		return e
	}

	var unresolved int
	evidence, e := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &unresolved)
	if e != nil {
		return fmt.Errorf("post-reservation signed inventory: %w", e)
	}
	if unresolved != 0 || len(evidence) != 1 {
		return fmt.Errorf("post-reservation unexpected inventory: %d sending reservations and %d unresolved signed attempts", len(evidence), unresolved)
	}
	item := evidence[0]
	if item.ClaimID != claim.ID || !item.UpdatedAt.Equal(claim.UpdatedAt) ||
		item.Classification != SendingNoJournal || item.SignedAttemptCount != 0 ||
		item.UnresolvedSignedAttemptCount != 0 || item.UnresolvedAttempt != nil {
		return fmt.Errorf("post-reservation identity or journal mismatch for claim %q; reconciliation required", claim.ID)
	}
	persisted, e := s.GetClaim(ctx, claim.ID)
	if e != nil {
		return fmt.Errorf("post-reservation claim readback: %w", e)
	}
	if persisted.ID != claim.ID || persisted.Status != domain.ClaimStatusSending ||
		!persisted.UpdatedAt.Equal(claim.UpdatedAt) || persisted.Address != claim.Address ||
		persisted.TokenID != claim.TokenID || persisted.TokenType != claim.TokenType ||
		persisted.TokenSymbol != claim.TokenSymbol ||
		persisted.TokenAddress != claim.TokenAddress || persisted.TokenDecimals != claim.TokenDecimals ||
		persisted.RetryCount != claim.RetryCount || persisted.CampaignID != claim.CampaignID ||
		persisted.InvitationCode != claim.InvitationCode || !persisted.CreatedAt.Equal(claim.CreatedAt) ||
		persisted.AmountWei == nil || persisted.AmountWei.Cmp(claim.AmountWei) != 0 ||
		persisted.Transaction != nil {
		return fmt.Errorf("post-reservation claim %q changed since dequeue; reconciliation required", claim.ID)
	}
	if e := s.validateReconciliationFenceRead321(ctx, *token); e != nil {
		return fmt.Errorf("post-reservation fence authority: %w", e)
	}
	if e := checkBarrier(); e != nil {
		return e
	}
	return ctx.Err()
}
