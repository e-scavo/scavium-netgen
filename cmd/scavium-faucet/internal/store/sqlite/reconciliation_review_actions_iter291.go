package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ManualReviewAction records an operator decision without changing a payout.
// It is historical evidence, not authorization to retry, resolve or broadcast.
type ManualReviewAction struct {
	ID              int64
	ReviewID        int64
	Action          string
	Actor           string
	Note            string
	RecordedAt      time.Time
	FenceGeneration int64
}

// RecordManualReviewAction appends an audited triage event under a live fence.
// The current review and its observation are checked in the same write transaction.
// It intentionally permits escalation of stale evidence: historical manual review
// must remain actionable even after a payout has independently changed state.
func (s *Store) RecordManualReviewAction(ctx context.Context, reviewID int64, action, actor, note string, token ReconciliationFence) error {
	if reviewID <= 0 || (action != "acknowledged" && action != "escalated") || actor == "" || strings.TrimSpace(actor) != actor || len(actor) > 256 || len(note) > 2048 || token.Generation <= 0 || token.Owner == "" {
		return errors.New("invalid manual review action")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Upgrade to a SQLite writer before validating any mutable evidence.
	res, err := tx.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=generation WHERE id=1 AND generation=? AND owner=?`, token.Generation, token.Owner)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return errors.New("review action fence no longer held")
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return fmt.Errorf("review action fence: %w", err)
	}
	var claimID, hash, decision, obsClaim, obsHash string
	var generation, obsGeneration int64
	var observationID int64
	var reviewType, claimType, hashType, decisionType, generationType, obsType string
	err = tx.QueryRowContext(ctx, `SELECT v.observation_id,v.claim_id,v.tx_hash,v.fence_generation,v.decision,o.claim_id,o.tx_hash,o.fence_generation,typeof(v.observation_id),typeof(v.claim_id),typeof(v.tx_hash),typeof(v.decision),typeof(v.fence_generation),typeof(o.id) FROM reconciliation_reviews v LEFT JOIN reconciliation_observations o ON o.id=v.observation_id WHERE v.id=?`, reviewID).Scan(&observationID, &claimID, &hash, &generation, &decision, &obsClaim, &obsHash, &obsGeneration, &reviewType, &claimType, &hashType, &decisionType, &generationType, &obsType)
	if err != nil {
		return fmt.Errorf("review action evidence: %w", err)
	}
	if token.Generation < generation || observationID <= 0 || claimID == "" || hash == "" || generation <= 0 || decision != "manual_review_required" || claimID != obsClaim || hash != obsHash || generation != obsGeneration || reviewType != "integer" || claimType != "text" || hashType != "text" || decisionType != "text" || generationType != "integer" || obsType != "integer" {
		return errors.New("corrupt manual review action evidence")
	}
	// The same action is idempotent by rejection, not by silently inserting a duplicate.
	var previous int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE review_id=? AND action=?`, reviewID, action).Scan(&previous); err != nil {
		return err
	}
	if previous != 0 {
		return errors.New("manual review action already recorded")
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO reconciliation_review_actions(review_id,action,actor,note,recorded_at,fence_generation) VALUES(?,?,?,?,?,?)`, reviewID, action, actor, note, time.Now().UTC().Format(time.RFC3339Nano), token.Generation)
	if err != nil {
		return fmt.Errorf("insert manual review action: %w", err)
	}
	return tx.Commit()
}

// ListManualReviewActions returns bounded historical triage events for one review.
// No current-state claims are made by this API.
func (s *Store) ListManualReviewActions(ctx context.Context, reviewID, afterID int64, limit int) ([]ManualReviewAction, error) {
	if reviewID <= 0 || afterID < 0 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid review action page")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id,review_id,action,actor,note,recorded_at,fence_generation,typeof(review_id),typeof(action),typeof(actor),typeof(note),typeof(recorded_at),typeof(fence_generation) FROM reconciliation_review_actions WHERE review_id=? AND id>? ORDER BY id LIMIT ?`, reviewID, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ManualReviewAction, 0, limit)
	for rows.Next() {
		var a ManualReviewAction
		var ts string
		var kinds [6]string
		if err = rows.Scan(&a.ID, &a.ReviewID, &a.Action, &a.Actor, &a.Note, &ts, &a.FenceGeneration, &kinds[0], &kinds[1], &kinds[2], &kinds[3], &kinds[4], &kinds[5]); err != nil {
			return nil, err
		}
		a.RecordedAt, err = time.Parse(time.RFC3339Nano, ts)
		if err != nil || a.RecordedAt.After(time.Now().UTC()) || a.ID <= afterID || a.ReviewID != reviewID || a.FenceGeneration <= 0 || (a.Action != "acknowledged" && a.Action != "escalated") || a.Actor == "" || strings.TrimSpace(a.Actor) != a.Actor || len(a.Actor) > 256 || len(a.Note) > 2048 || kinds != [6]string{"integer", "text", "text", "text", "text", "integer"} {
			return nil, errors.New("corrupt review action history")
		}
		out = append(out, a)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	// The page must never silently return actions belonging to a deleted review.
	// Foreign keys may be disabled by external SQLite writers, so check explicitly.
	if len(out) != 0 {
		var reviewCount int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews WHERE id=?`, reviewID).Scan(&reviewCount); err != nil {
			return nil, err
		}
		if reviewCount != 1 {
			return nil, errors.New("orphaned manual review action history")
		}
		// Cross-check the persisted review against its observation. A historical
		// action is not trustworthy if the referenced evidence was replaced.
		var reviewClaim, observationClaim, reviewHash, observationHash string
		var reviewGeneration, observationGeneration int64
		var reviewRecorded string
		if err = tx.QueryRowContext(ctx, `SELECT r.claim_id,o.claim_id,r.tx_hash,o.tx_hash,r.fence_generation,o.fence_generation,r.recorded_at
			FROM reconciliation_reviews r LEFT JOIN reconciliation_observations o ON o.id=r.observation_id WHERE r.id=?`, reviewID).
			Scan(&reviewClaim, &observationClaim, &reviewHash, &observationHash, &reviewGeneration, &observationGeneration, &reviewRecorded); err != nil {
			return nil, fmt.Errorf("review action observation integrity: %w", err)
		}
		if reviewClaim == "" || reviewHash == "" || reviewGeneration <= 0 || reviewClaim != observationClaim || reviewHash != observationHash || reviewGeneration != observationGeneration {
			return nil, errors.New("review action observation mismatch")
		}
		reviewTime, parseErr := time.Parse(time.RFC3339Nano, reviewRecorded)
		if parseErr != nil || reviewTime.After(time.Now().UTC()) {
			return nil, errors.New("invalid review action parent chronology")
		}
		for _, action := range out {
			if action.RecordedAt.Before(reviewTime) || action.FenceGeneration < reviewGeneration {
				return nil, errors.New("review action predates parent evidence")
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}
