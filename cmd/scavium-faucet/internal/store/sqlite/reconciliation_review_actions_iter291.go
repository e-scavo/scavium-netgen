package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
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

// validReviewActor920 keeps the audit actor unambiguous across input,
// persistence and historical reads. No normalization is applied to identities.
func validReviewActor920(actor string) bool {
	if actor == "" || !utf8.ValidString(actor) || len(actor) > 256 || strings.TrimSpace(actor) != actor {
		return false
	}
	for _, r := range actor {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// checkReviewActionPhysicalIntegrity921 rejects rows that SQLite equality could
// silently hide when an external writer changes the storage class of an indexed
// identity. This is an audit integrity check, not an attempt to repair history.
func checkReviewActionPhysicalIntegrity921(ctx context.Context, tx *sql.Tx, reviewID int64) error {
	var corrupt int64
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions
  WHERE CAST(review_id AS TEXT)=CAST(? AS TEXT)
    AND (typeof(review_id)!='integer' OR typeof(id)!='integer'
      OR id<=0 OR typeof(action)!='text' OR action NOT IN ('acknowledged','escalated')
      OR typeof(actor)!='text' OR typeof(note)!='text' OR typeof(recorded_at)!='text'
      OR typeof(fence_generation)!='integer' OR fence_generation<=0)`, reviewID).Scan(&corrupt)
	if err != nil {
		return fmt.Errorf("review action integrity inspection: %w", err)
	}
	if corrupt != 0 {
		return errors.New("corrupt review action physical identity")
	}
	return nil
}

// checkReviewActionTimeline922 validates the *entire* history for a review, not
// only the requested page. Otherwise an invalid older action can disappear
// behind afterID while a later page appears trustworthy. It never repairs data.
func checkReviewActionTimeline922(ctx context.Context, tx *sql.Tx, reviewID int64, parentAt time.Time, parentGeneration int64) error {
	rows, err := tx.QueryContext(ctx, `SELECT id,action,actor,note,recorded_at,fence_generation
   FROM reconciliation_review_actions WHERE review_id=? ORDER BY id`, reviewID)
	if err != nil {
		return fmt.Errorf("review action timeline query: %w", err)
	}
	defer rows.Close()
	seen := make(map[string]bool, 2)
	var previousID int64
	var previousGeneration int64
	var previousAt time.Time
	for rows.Next() {
		var id, generation int64
		var action, actor, note, timestamp string
		if err := rows.Scan(&id, &action, &actor, &note, &timestamp, &generation); err != nil {
			return fmt.Errorf("review action timeline scan: %w", err)
		}
		at, parseErr := time.Parse(time.RFC3339Nano, timestamp)
		if parseErr != nil || at.Format(time.RFC3339Nano) != timestamp || at.Location() != time.UTC || at.After(time.Now().UTC()) || at.Before(parentAt) || (!previousAt.IsZero() && at.Before(previousAt)) || id <= previousID || generation < parentGeneration || generation < previousGeneration || !validReviewActor920(actor) || len(note) > 2048 || (action != "acknowledged" && action != "escalated") || seen[action] {
			return errors.New("corrupt review action timeline")
		}
		seen[action] = true
		previousID, previousAt, previousGeneration = id, at, generation
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("review action timeline rows: %w", err)
	}
	return nil
}

// checkReviewActionParentEvidence923 verifies the review and its observation
// in the same snapshot as the history, including empty pages and high cursors.
// No mutation or implicit repair is performed.
func checkReviewActionParentEvidence923(ctx context.Context, tx *sql.Tx, reviewID int64, parentAt time.Time, generation int64) error {
	var reviewClaim, observationClaim, reviewHash, observationHash, reviewRecorded, observationRecorded, decision string
	var reviewGeneration, observationGeneration, observationID int64
	var kinds [11]string
	err := tx.QueryRowContext(ctx, `SELECT r.claim_id,o.claim_id,r.tx_hash,o.tx_hash,r.fence_generation,o.fence_generation,r.recorded_at,o.observed_at,r.decision,r.observation_id,
 typeof(r.claim_id),typeof(o.claim_id),typeof(r.tx_hash),typeof(o.tx_hash),typeof(r.fence_generation),typeof(o.fence_generation),typeof(r.recorded_at),typeof(o.observed_at),typeof(r.decision),typeof(r.observation_id),typeof(o.id)
 FROM reconciliation_reviews r LEFT JOIN reconciliation_observations o ON o.id=r.observation_id WHERE r.id=?`, reviewID).
		Scan(&reviewClaim, &observationClaim, &reviewHash, &observationHash, &reviewGeneration, &observationGeneration, &reviewRecorded, &observationRecorded, &decision, &observationID,
			&kinds[0], &kinds[1], &kinds[2], &kinds[3], &kinds[4], &kinds[5], &kinds[6], &kinds[7], &kinds[8], &kinds[9], &kinds[10])
	if err != nil {
		return fmt.Errorf("review action parent evidence: %w", err)
	}
	if kinds != [11]string{"text", "text", "text", "text", "integer", "integer", "text", "text", "text", "integer", "integer"} ||
		reviewClaim == "" || reviewHash == "" || observationID <= 0 || reviewGeneration <= 0 || reviewGeneration != generation ||
		reviewClaim != observationClaim || reviewHash != observationHash || reviewGeneration != observationGeneration || decision != "manual_review_required" {
		return errors.New("corrupt review action parent evidence")
	}
	reviewTime, re := time.Parse(time.RFC3339Nano, reviewRecorded)
	observationTime, oe := time.Parse(time.RFC3339Nano, observationRecorded)
	if re != nil || oe != nil || reviewTime.Format(time.RFC3339Nano) != reviewRecorded || observationTime.Format(time.RFC3339Nano) != observationRecorded ||
		reviewTime.Location() != time.UTC || observationTime.Location() != time.UTC || !reviewTime.Equal(parentAt) || observationTime.After(reviewTime) || reviewTime.After(time.Now().UTC()) {
		return errors.New("corrupt review action parent chronology")
	}
	return nil
}

// reviewActionHistorySnapshot2221 captures prior operator audit evidence.
// A trigger can mutate an older note or actor without changing row counts,
// action uniqueness or timeline ordering; that must roll back the new action.
func reviewActionHistorySnapshot2221(ctx context.Context, tx *sql.Tx, reviewID int64) ([][7]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT CAST(id AS TEXT), CAST(review_id AS TEXT),
  quote(action),quote(actor),quote(note),quote(recorded_at),quote(fence_generation)
  FROM reconciliation_review_actions WHERE review_id=? ORDER BY id`, reviewID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([][7]string, 0)
	for rows.Next() {
		var record [7]string
		if err := rows.Scan(&record[0], &record[1], &record[2], &record[3], &record[4], &record[5], &record[6]); err != nil {
			return nil, err
		}
		result = append(result, record)
	}
	return result, rows.Err()
}

// RecordManualReviewAction appends an audited triage event under a live fence.
// The current review and its observation are checked in the same write transaction.
// It intentionally permits escalation of stale evidence: historical manual review
// must remain actionable even after a payout has independently changed state.
func (s *Store) RecordManualReviewAction(ctx context.Context, reviewID int64, action, actor, note string, token ReconciliationFence) error {
	// Iter2213: operator audit writes must not panic on a missing store/context.
	if s == nil || s.db == nil || ctx == nil {
		return errors.New("manual review action requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if reviewID <= 0 || (action != "acknowledged" && action != "escalated") || !validReviewActor920(actor) || len(note) > 2048 || token.Generation <= 0 || token.Owner == "" {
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
	var reviewType, claimType, hashType, decisionType, generationType, obsType, obsClaimType, obsHashType, obsGenerationType string
	err = tx.QueryRowContext(ctx, `SELECT v.observation_id,v.claim_id,v.tx_hash,v.fence_generation,v.decision,o.claim_id,o.tx_hash,o.fence_generation,typeof(v.observation_id),typeof(v.claim_id),typeof(v.tx_hash),typeof(v.decision),typeof(v.fence_generation),typeof(o.id),typeof(o.claim_id),typeof(o.tx_hash),typeof(o.fence_generation) FROM reconciliation_reviews v LEFT JOIN reconciliation_observations o ON o.id=v.observation_id WHERE v.id=?`, reviewID).Scan(&observationID, &claimID, &hash, &generation, &decision, &obsClaim, &obsHash, &obsGeneration, &reviewType, &claimType, &hashType, &decisionType, &generationType, &obsType, &obsClaimType, &obsHashType, &obsGenerationType)
	if err != nil {
		return fmt.Errorf("review action evidence: %w", err)
	}
	if token.Generation < generation || observationID <= 0 || claimID == "" || hash == "" || generation <= 0 || decision != "manual_review_required" || claimID != obsClaim || hash != obsHash || generation != obsGeneration || reviewType != "integer" || claimType != "text" || hashType != "text" || decisionType != "text" || generationType != "integer" || obsType != "integer" || obsClaimType != "text" || obsHashType != "text" || obsGenerationType != "integer" {
		return errors.New("corrupt manual review action evidence")
	}
	if err := checkReviewActionPhysicalIntegrity921(ctx, tx, reviewID); err != nil {
		return err
	}
	// Do not append an action to an already corrupt historical timeline.
	var observationAt, reviewAt string
	var observedType, recordedType string
	if err := tx.QueryRowContext(ctx, `SELECT o.observed_at,v.recorded_at,typeof(o.observed_at),typeof(v.recorded_at)
      FROM reconciliation_reviews v JOIN reconciliation_observations o ON o.id=v.observation_id
      WHERE v.id=?`, reviewID).Scan(&observationAt, &reviewAt, &observedType, &recordedType); err != nil {
		return fmt.Errorf("review action chronology: %w", err)
	}
	observedTime, observedErr := time.Parse(time.RFC3339Nano, observationAt)
	reviewedTime, reviewedErr := time.Parse(time.RFC3339Nano, reviewAt)
	if observedType != "text" || recordedType != "text" || observedErr != nil || reviewedErr != nil ||
		observedTime.Format(time.RFC3339Nano) != observationAt || reviewedTime.Format(time.RFC3339Nano) != reviewAt ||
		observedTime.After(reviewedTime) || reviewedTime.After(time.Now().UTC()) {
		return errors.New("invalid review action parent chronology")
	}
	if err := checkReviewActionParentEvidence923(ctx, tx, reviewID, reviewedTime, generation); err != nil {
		return err
	}
	if err := checkReviewActionTimeline922(ctx, tx, reviewID, reviewedTime, generation); err != nil {
		return err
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
	// Iter2221: preserve every byte of the existing operator audit rows.
	historyBefore, err := reviewActionHistorySnapshot2221(ctx, tx, reviewID)
	if err != nil {
		return fmt.Errorf("review action history before insert: %w", err)
	}
	// Iter2216: record the total number of actions before the insertion.
	// Post-insert timeline validity alone cannot detect an extra valid-looking
	// action injected by an AFTER INSERT trigger.
	var actionsBefore int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE review_id=?`, reviewID).Scan(&actionsBefore); err != nil {
		return err
	}
	// Iter2214: a successful INSERT or RowsAffected=1 is not durable evidence:
	// BEFORE IGNORE and AFTER UPDATE/DELETE triggers can silently omit or mutate
	// the operator audit row. Verify its exact identity and payload in this
	// writer transaction before committing; never change payout state here.
	recordedAt := time.Now().UTC().Format(time.RFC3339Nano)
	inserted, err := tx.ExecContext(ctx, `INSERT INTO reconciliation_review_actions(review_id,action,actor,note,recorded_at,fence_generation) VALUES(?,?,?,?,?,?)`, reviewID, action, actor, note, recordedAt, token.Generation)
	if err != nil {
		return fmt.Errorf("insert manual review action: %w", err)
	}
	count, err := inserted.RowsAffected()
	if err != nil || count != 1 {
		return errors.New("manual review action insertion was not applied")
	}
	var persisted int64
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE review_id=? AND action=? AND actor=? AND note=? AND recorded_at=? AND fence_generation=? AND typeof(review_id)='integer' AND typeof(action)='text' AND typeof(actor)='text' AND typeof(note)='text' AND typeof(recorded_at)='text' AND typeof(fence_generation)='integer'`, reviewID, action, actor, note, recordedAt, token.Generation).Scan(&persisted)
	if err != nil || persisted != 1 {
		return errors.New("manual review action proof was not persisted")
	}
	var actionsAfter int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE review_id=?`, reviewID).Scan(&actionsAfter); err != nil {
		return err
	}
	if actionsAfter != actionsBefore+1 {
		return errors.New("manual review action inserted unexpected audit events")
	}
	// Iter2216: an AFTER INSERT trigger can insert a second, unauthorized
	// operator action while preserving the requested row exactly. A matching
	// payload count alone cannot prove that only one audit event was added.
	// Verify the full action timeline and physical identities before commit.
	if err := checkReviewActionPhysicalIntegrity921(ctx, tx, reviewID); err != nil {
		return err
	}
	if err := checkReviewActionTimeline922(ctx, tx, reviewID, reviewedTime, generation); err != nil {
		return err
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return err
	}
	historyAfter, err := reviewActionHistorySnapshot2221(ctx, tx, reviewID)
	if err != nil {
		return fmt.Errorf("review action history after insert: %w", err)
	}
	if len(historyAfter) != len(historyBefore)+1 || !reflect.DeepEqual(historyBefore, historyAfter[:len(historyBefore)]) {
		return errors.New("prior operator action evidence changed during insertion")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// ListManualReviewActions returns bounded historical triage events for one review.
// No current-state claims are made by this API.
func (s *Store) ListManualReviewActions(ctx context.Context, reviewID, afterID int64, limit int) ([]ManualReviewAction, error) {
	// Iter2215: operator audit reads must fail closed on absent inputs.
	if s == nil || s.db == nil || ctx == nil {
		return nil, errors.New("manual review history requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if reviewID <= 0 || afterID < 0 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid review action page")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := checkReviewActionPhysicalIntegrity921(ctx, tx, reviewID); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,review_id,action,actor,note,recorded_at,fence_generation,typeof(id),typeof(review_id),typeof(action),typeof(actor),typeof(note),typeof(recorded_at),typeof(fence_generation) FROM reconciliation_review_actions WHERE review_id=? AND id>? ORDER BY id LIMIT ?`, reviewID, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ManualReviewAction, 0, limit)
	for rows.Next() {
		var a ManualReviewAction
		var ts string
		var kinds [7]string
		if err = rows.Scan(&a.ID, &a.ReviewID, &a.Action, &a.Actor, &a.Note, &ts, &a.FenceGeneration, &kinds[0], &kinds[1], &kinds[2], &kinds[3], &kinds[4], &kinds[5], &kinds[6]); err != nil {
			return nil, err
		}
		a.RecordedAt, err = time.Parse(time.RFC3339Nano, ts)
		if err != nil || a.RecordedAt.Format(time.RFC3339Nano) != ts || a.RecordedAt.After(time.Now().UTC()) || a.ID <= afterID || a.ReviewID != reviewID || a.FenceGeneration <= 0 || (a.Action != "acknowledged" && a.Action != "escalated") || !validReviewActor920(a.Actor) || len(a.Note) > 2048 || kinds != [7]string{"integer", "integer", "text", "text", "text", "text", "integer"} {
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
	// Inspect the complete timeline even for an empty page or a high cursor.
	// This prevents an invalid older action from being hidden by pagination.
	var parentAtText string
	var parentGeneration int64
	var parentAtType, parentGenerationType string
	if err := tx.QueryRowContext(ctx, `SELECT recorded_at,fence_generation,typeof(recorded_at),typeof(fence_generation) FROM reconciliation_reviews WHERE id=?`, reviewID).
		Scan(&parentAtText, &parentGeneration, &parentAtType, &parentGenerationType); err != nil {
		if err == sql.ErrNoRows && len(out) == 0 {
			var orphaned int64
			if countErr := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE CAST(review_id AS TEXT)=CAST(? AS TEXT)`, reviewID).Scan(&orphaned); countErr != nil {
				return nil, countErr
			}
			if orphaned != 0 {
				return nil, errors.New("orphaned review action history")
			}
			return out, tx.Commit()
		}
		return nil, fmt.Errorf("review action parent: %w", err)
	}
	parentAt, parseParentErr := time.Parse(time.RFC3339Nano, parentAtText)
	if parseParentErr != nil || parentAt.Format(time.RFC3339Nano) != parentAtText || parentAt.Location() != time.UTC || parentAt.After(time.Now().UTC()) || parentAtType != "text" || parentGenerationType != "integer" || parentGeneration <= 0 {
		return nil, errors.New("corrupt review action parent")
	}
	if err := checkReviewActionTimeline922(ctx, tx, reviewID, parentAt, parentGeneration); err != nil {
		return nil, err
	}
	// Validate the parent evidence regardless of the requested cursor and
	// regardless of whether any action has been recorded. An empty page must
	// not conceal a replaced observation or a corrupt review.
	if err := checkReviewActionParentEvidence923(ctx, tx, reviewID, parentAt, parentGeneration); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}
