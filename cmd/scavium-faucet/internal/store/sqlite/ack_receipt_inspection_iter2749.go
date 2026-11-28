package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// InspectDurableAck2749 performs a read-only, single-snapshot check of the
// persisted submission acknowledgement after a caller loses its response.
// True means the exact hash is durably owned by a sent claim, with one
// transaction row and (when present) a resolved matching signed journal.
// False means no terminal ACK is present; it does NOT authorize rebroadcast.
// Contradictory evidence fails closed rather than guessing an outcome.
// This is not a blockchain receipt or finality proof.
func (s *Store) InspectDurableAck2749(ctx context.Context, claimID string, hash common.Hash) (bool, error) {
	if s == nil || s.db == nil || ctx == nil || claimID == "" || hash == (common.Hash{}) {
		return false, errors.New("durable ack inspection requires store, context, claim and hash")
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return false, fmt.Errorf("begin durable ack inspection: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck
	var status, statusType string
	err = tx.QueryRowContext(ctx, `SELECT status,typeof(status) FROM requests WHERE id=?`, claimID).Scan(&status, &statusType)
	if errors.Is(err, sql.ErrNoRows) {
		// Iter2756: an absent claim is not a known uncommitted ACK.
		// The caller may have the wrong database or a deleted claim.
		return false, errors.New("durable ACK inspection claim does not exist")
	}
	if err != nil {
		return false, err
	}
	if statusType != "text" {
		return false, errors.New("durable ack claim status has invalid SQLite type")
	}
	// Iter2752: only protocol states with defined ACK semantics are readable.
	// A malformed terminal state must never be interpreted as a missing ACK.
	if status != "sending" && status != "sent" {
		return false, fmt.Errorf("durable ACK inspection cannot interpret claim status %q", status)
	}
	var txCount, matchCount, invalidType int
	err = tx.QueryRowContext(ctx, `SELECT count(*),
  coalesce(sum(CASE WHEN typeof(tx_hash)='text' AND lower(tx_hash)=lower(?) THEN 1 ELSE 0 END),0),
  coalesce(sum(CASE WHEN typeof(tx_hash)<>'text' THEN 1 ELSE 0 END),0)
  FROM transactions WHERE request_id=?`, hash.Hex(), claimID).Scan(&txCount, &matchCount, &invalidType)
	if err != nil {
		return false, err
	}
	var journalCount, journalMatch, journalHashMatch, journalInvalidResolution int
	err = tx.QueryRowContext(ctx, `SELECT count(*),
  coalesce(sum(CASE WHEN typeof(tx_hash)='text' AND lower(tx_hash)=lower(?) AND typeof(resolved_at)='text' AND length(trim(resolved_at))>0 THEN 1 ELSE 0 END),0),
  coalesce(sum(CASE WHEN typeof(tx_hash)='text' AND lower(tx_hash)=lower(?) THEN 1 ELSE 0 END),0),
  coalesce(sum(CASE WHEN resolved_at IS NOT NULL AND (typeof(resolved_at)<>'text' OR length(trim(resolved_at))=0) THEN 1 ELSE 0 END),0)
  FROM signed_transaction_attempts WHERE claim_id=?`, hash.Hex(), hash.Hex(), claimID).Scan(&journalCount, &journalMatch, &journalHashMatch, &journalInvalidResolution)
	if err != nil {
		return false, err
	}
	// Iter2764: an empty or whitespace-only resolved_at is not durable resolution.
	if journalInvalidResolution != 0 || txCount > 1 || journalCount > 1 || (journalCount == 1 && journalHashMatch != 1) || invalidType > 0 || (txCount == 1 && matchCount != 1) || (journalCount == 1 && journalMatch != 1 && status == "sent") {
		return false, errors.New("durable ack evidence contradicts requested hash or journal")
	}
	// Impl26/3197: a matching hash alone is not a durable ACK when the
	// transaction row has a contradictory lifecycle. A legacy/corrupt row
	// marked failed or confirmed while the request is still sent cannot
	// authorize an ACK inspection. Legacy hash-only senders persist an empty
	// transaction status, so retain that compatibility. Read the status in
	// this same snapshot.
	if txCount == 1 {
		var txStatus, txStatusType string
		if err = tx.QueryRowContext(ctx, `SELECT status,typeof(status) FROM transactions WHERE request_id=?`, claimID).Scan(&txStatus, &txStatusType); err != nil {
			return false, fmt.Errorf("read durable ACK transaction status: %w", err)
		}
		if txStatusType != "text" || (txStatus != "sent" && txStatus != "") {
			return false, fmt.Errorf("durable ACK transaction has contradictory status %q", txStatus)
		}
	}
	// Iter2766: the signed journal resolution timestamp is a protocol value,
	// not an arbitrary non-empty TEXT field. Reject malformed historical rows
	// instead of reporting a durable commit from ambiguous evidence.
	if journalCount == 1 && journalMatch == 1 {
		var prepared, resolved string
		if err = tx.QueryRowContext(ctx, `SELECT prepared_at,resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&prepared, &resolved); err != nil {
			return false, fmt.Errorf("read durable ACK resolution timestamp: %w", err)
		}
		preparedTime, parseErr := time.Parse(time.RFC3339Nano, prepared)
		if parseErr != nil {
			return false, fmt.Errorf("invalid durable ACK preparation timestamp: %w", parseErr)
		}
		resolvedTime, parseErr := time.Parse(time.RFC3339Nano, resolved)
		if parseErr != nil {
			return false, fmt.Errorf("invalid durable ACK resolution timestamp: %w", parseErr)
		}
		if resolvedTime.Before(preparedTime) {
			return false, errors.New("durable ACK resolution predates signed preparation")
		}
		// Impl26/3203: a terminal ACK cannot be certified from a journal
		// whose resolution has not happened yet. A forged or corrupted future
		// timestamp must not turn a lost ACK response into proof of commit.
		// Use one clock sample for both timestamps and compare instants, not
		// lexical RFC3339 representations with different offsets.
		now := time.Now()
		if preparedTime.After(now) || resolvedTime.After(now) {
			return false, errors.New("durable ACK journal timestamps are in the future")
		}
	}
	// Iter2751: a terminal ACK cannot coexist with an unresolved broadcast
	// barrier, and a sending claim cannot have an already resolved journal.
	var barrierCount, barrierHashMatch int
	// Iter2758: an unresolved RPC barrier for this claim must carry the
	// exact hash being inspected. A mismatched or non-text marker is
	// contradictory crash evidence, not a missing acknowledgement.
	if err = tx.QueryRowContext(ctx, `SELECT count(*),
  coalesce(sum(CASE WHEN typeof(tx_hash)='text' AND lower(tx_hash)=lower(?) THEN 1 ELSE 0 END),0)
  FROM broadcast_inflight WHERE claim_id=?`, hash.Hex(), claimID).Scan(&barrierCount, &barrierHashMatch); err != nil {
		return false, err
	}
	if barrierCount != barrierHashMatch {
		return false, errors.New("durable ACK conflicts with RPC barrier hash")
	}
	if barrierCount != 0 && status == "sent" {
		return false, errors.New("durable ACK conflicts with unresolved RPC broadcast barrier")
	}
	if status == "sending" && journalCount == 1 && journalMatch == 1 {
		return false, errors.New("sending claim has resolved signed journal without ACK")
	}
	// Iter2755: transaction-hash ownership is global even while this claim is
	// still sending. A competing durable ACK makes a lost-response outcome
	// contradictory, not merely "not yet acknowledged". Read under the same
	// snapshot to prevent mixing evidence from different commits.
	var foreignOwners int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id<>? AND lower(CAST(tx_hash AS TEXT))=lower(?)`, claimID, hash.Hex()).Scan(&foreignOwners); err != nil {
		return false, err
	}
	if foreignOwners != 0 {
		return false, errors.New("durable ack hash belongs to another claim")
	}
	// Iter2757: signed journals also own a hash before an ACK exists.
	// A competing journal is contradictory even without a transaction row.
	var foreignSignedOwners int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id<>? AND lower(CAST(tx_hash AS TEXT))=lower(?)`, claimID, hash.Hex()).Scan(&foreignSignedOwners); err != nil {
		return false, err
	}
	if foreignSignedOwners != 0 {
		return false, errors.New("durable ack hash belongs to another signed journal")
	}
	// Iter3856: the writer rejects ACK while *any* broadcast window is
	// unresolved. Readback must not certify a new terminal boundary while
	// another process has an active/abandoned RPC broadcast window either.
	// This is a conservative operational fence, not a claim that a previously
	// committed ACK was rolled back.
	var globalRPCWindows int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&globalRPCWindows); err != nil {
		return false, fmt.Errorf("inspect global RPC windows before durable ACK: %w", err)
	}
	if globalRPCWindows != 0 && status == "sent" {
		return false, errors.New("durable ACK inspection blocked by unresolved global RPC broadcast window")
	}
	if status == "sent" {
		if txCount != 1 || matchCount != 1 || (journalCount == 1 && journalMatch != 1) {
			return false, errors.New("sent claim lacks matching durable ack evidence")
		}
		return true, nil
	}
	if status == "sending" && txCount == 0 && (journalCount == 0 || journalMatch == 0) {
		// A non-terminal response is inconclusive, not proof that an RPC
		// broadcast never happened. In particular, it never permits retry.
		return false, nil
	}
	if txCount != 0 {
		return false, errors.New("non-sent claim contains acknowledged transaction")
	}
	return false, nil
}
