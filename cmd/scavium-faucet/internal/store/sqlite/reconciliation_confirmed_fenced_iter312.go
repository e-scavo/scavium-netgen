package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math"

	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// ResolveConfirmedSignedAttemptFenced performs the confirmed payout transition
// under the same SQLite write transaction as fence, journal and RPC observation
// validation. The caller must obtain fresh, canonical on-chain evidence first;
// historical observations alone are NEVER authority to finalize a payout.
// No rebroadcast, retry or nonce release is performed here.
func (s *Store) ResolveConfirmedSignedAttemptFenced(ctx context.Context, claimID string, observationID int64, token ReconciliationFence, evidence chain.SignedAttemptInspection) error {
	// Iter769: operator-facing fenced resolution must not dereference an absent
	// store or context; reject before touching the database or proof journal.
	if s == nil || s.db == nil {
		return errors.New("fenced confirmation requires sqlite store")
	}
	if ctx == nil {
		return errors.New("fenced confirmation requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !validReconciliationClaimIdentity3386(claimID) || observationID <= 0 || token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) || !evidence.ReceiptFound || !evidence.Confirmed || evidence.Reverted || evidence.Confirmations == 0 || evidence.Confirmations > math.MaxInt64 || evidence.Hash == (common.Hash{}) || evidence.BlockHash == (common.Hash{}) || evidence.BlockNumber == 0 || evidence.BlockNumber > math.MaxInt64 || (evidence.GasUsed < 21000 || evidence.GasUsed > math.MaxInt64) || evidence.ReceiptStatus != 1 || evidence.ReceiptEvidenceHash == (common.Hash{}) {
		return errors.New("invalid fenced confirmation input")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Acquire a SQLite write reservation before reading any evidence.
	lock, err := tx.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=generation WHERE id=1 AND generation=? AND owner=?`, token.Generation, token.Owner)
	if err != nil {
		return err
	}
	affected, err := lock.RowsAffected()
	if err != nil || affected != 1 {
		return errors.New("fenced confirmation lost writer lease")
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return err
	}
	// Examine all matching identities, including BLOB values that SQLite would
	// otherwise silently exclude from a TEXT equality comparison. Never allow
	// malformed evidence to be hidden by a later valid observation.
	var latestID int64
	var malformed int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(id),0), COALESCE(SUM(CASE WHEN typeof(claim_id)!='text' THEN 1 ELSE 0 END),0)
		FROM reconciliation_observations WHERE CAST(claim_id AS TEXT)=?`, claimID).Scan(&latestID, &malformed); err != nil {
		return err
	}
	if malformed != 0 {
		return errors.New("fenced confirmation has non-text observation identity")
	}
	if latestID != observationID {
		return errors.New("fenced confirmation observation superseded or missing")
	}
	var observedClaim, observedHash, owner, observedAt string
	var generation, found, confirmed, reverted int64
	var kinds [9]string
	err = tx.QueryRowContext(ctx, `SELECT claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at,
        typeof(claim_id),typeof(tx_hash),typeof(fence_generation),typeof(fence_owner),typeof(receipt_found),typeof(confirmed),typeof(reverted),typeof(observed_at),typeof(id)
        FROM reconciliation_observations WHERE id=?`, observationID).Scan(&observedClaim, &observedHash, &generation, &owner, &found, &confirmed, &reverted, &observedAt,
		&kinds[0], &kinds[1], &kinds[2], &kinds[3], &kinds[4], &kinds[5], &kinds[6], &kinds[7], &kinds[8])
	if err != nil {
		return fmt.Errorf("fenced confirmation observation: %w", err)
	}
	at, err := time.Parse(time.RFC3339Nano, observedAt)
	if err != nil || at.IsZero() || at.Location() != time.UTC || at.Format(time.RFC3339Nano) != observedAt || at.After(time.Now().UTC()) || kinds != [9]string{"text", "text", "integer", "text", "integer", "integer", "integer", "text", "integer"} || observedClaim != claimID || observedHash != evidence.Hash.Hex() || generation != token.Generation || owner != token.Owner || found != 1 || confirmed != 1 || reverted != 0 {
		return errors.New("fenced confirmation evidence mismatch")
	}
	// Preserve the exact canonical receipt used for the transition. This row is
	// committed atomically with the request, transaction and signed journal.
	// A unique claim/observation prevents two distinct proofs for one resolution.
	if evidence.Confirmations > math.MaxInt64 {
		return errors.New("confirmation count exceeds SQLite integer range")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO reconciliation_confirmations
		(claim_id,observation_id,tx_hash,block_hash,block_number,gas_used,confirmations,fence_generation,fence_owner,resolved_at)
		VALUES(?,?,?,?,?,?,?,?,?,?)`, claimID, observationID, evidence.Hash.Hex(), evidence.BlockHash.Hex(),
		int64(evidence.BlockNumber), int64(evidence.GasUsed), int64(evidence.Confirmations), token.Generation, token.Owner, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("persist fenced confirmation proof: %w", err)
	}
	if err := resolveConfirmedSignedAttemptTx(ctx, tx, claimID, evidence); err != nil {
		return err
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return err
	}
	// Iter995: preserve the fence-validated transaction on cancellation;
	// do not attempt a terminal commit after cancellation is observed.
	if err := ctx.Err(); err != nil {
		return err
	}
	// Iter2609: deterministic, inert-by-default crash-boundary instrumentation.
	// This is invoked after all transactional writes and fence checks, before
	// the only commit that can make the proof and terminal state durable.
	reconciliationCommitCheckpoint2609(ctx, "precommit")
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	reconciliationCommitCheckpoint2609(ctx, "postcommit")
	return nil
}

// A context-local hook permits process-kill tests without global state or
// affecting production callers. Never attach this key outside test code.
type reconciliationCommitCheckpointKey2609 struct{}

func reconciliationCommitCheckpoint2609(ctx context.Context, stage string) {
	if hook, ok := ctx.Value(reconciliationCommitCheckpointKey2609{}).(func(string)); ok && hook != nil {
		hook(stage)
	}
}
