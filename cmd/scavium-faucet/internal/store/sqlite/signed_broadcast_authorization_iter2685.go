package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"math/big"

	"github.com/ethereum/go-ethereum/core/types"

	"github.com/ethereum/go-ethereum/common"
)

// AuthorizeSignedBroadcast checks the exact durable signed attempt and the
// reconciliation fence under one SQLite writer transaction. This is a
// pre-broadcast fail-closed check, NOT a lease held across the external RPC.
// In particular, reconciliation can acquire its fence after this COMMIT;
// closing that remaining window requires a separate in-flight protocol.
func (s *Store) AuthorizeSignedBroadcast(ctx context.Context, claimID string, hash common.Hash) error {
	if s == nil || s.db == nil || ctx == nil || claimID == "" || strings.TrimSpace(claimID) != claimID || hash == (common.Hash{}) {
		return errors.New("signed broadcast authorization requires store, context, claim and hash")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := authorizeSignedBroadcastTx2723(ctx, tx, claimID, hash); err != nil {
		return err
	}
	return tx.Commit()
}

// authorizeSignedBroadcastTx2723 is shared by the public preflight and the
// durable BeginSignedBroadcast transition. Validation and marker insertion
// must share one SQLite writer epoch: otherwise journal metadata could change
// after the public preflight but before the marker is committed.
func authorizeSignedBroadcastTx2723(ctx context.Context, tx *sql.Tx, claimID string, hash common.Hash) error {
	if err := validateSignedBroadcastJournalTx6572(ctx, tx, claimID, hash); err != nil {
		return err
	}
	return requireLifecycleClaimGate6572(ctx, tx, claimID)
}

// A returning RPC must be allowed to release its own exact durable window
// even if a hold/revocation was committed AFTER BeginSignedBroadcast. This
// validates the same historical journal, fence, bytes and sending ownership;
// it never authorizes a new network call. All begin/preflight paths use the
// wrapper above, under the same writer reservation.
func validateSignedBroadcastJournalTx6572(ctx context.Context, tx *sql.Tx, claimID string, hash common.Hash) error {
	// Acquire the writer reservation before reading the fence and journal.
	if _, err := tx.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=generation WHERE id=1`); err != nil {
		return err
	}
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return fmt.Errorf("reconciliation fence active: %w", err)
	}
	// Iter2687: authorization must bind the actual signed bytes and the
	// reservation lifecycle, not merely a mutable text hash. A corrupt or
	// terminal journal row must never become a network broadcast authority.
	rows, err := tx.QueryContext(ctx, `SELECT a.signed_tx, r.status, a.nonce, a.sender_address, a.chain_id, a.tx_hash, a.claim_id, typeof(a.signed_tx), typeof(a.nonce), typeof(a.sender_address), typeof(a.chain_id), typeof(a.tx_hash), typeof(a.claim_id), typeof(a.resolved_at), typeof(r.status)
		FROM signed_transaction_attempts a JOIN requests r ON r.id=a.claim_id
		WHERE a.claim_id=? AND lower(a.tx_hash)=lower(?) AND a.resolved_at IS NULL`, claimID, hash.Hex())
	if err != nil {
		return err
	}
	var raw []byte
	var status, senderAddress, storedHash, storedClaim string
	var nonce, chainID int64
	var storageTypes [8]string
	count := 0
	for rows.Next() {
		count++
		if count > 1 {
			break
		}
		if err := rows.Scan(&raw, &status, &nonce, &senderAddress, &chainID, &storedHash, &storedClaim, &storageTypes[0], &storageTypes[1], &storageTypes[2], &storageTypes[3], &storageTypes[4], &storageTypes[5], &storageTypes[6], &storageTypes[7]); err != nil {
			rows.Close()
			return err
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	// Iter2694: the case-insensitive SQL lookup is only a candidate search.
	// Authoritative journal identity must match the canonical bytes exactly;
	// case-folded hashes and altered claim identities must fail closed.
	// Iter2693: SQLite affinity can coerce malformed journal identities into
	// apparently valid values during Scan or case-insensitive comparisons.
	// Require the persisted storage classes, not only decoded Go values.
	if count != 1 || storageTypes != [8]string{"blob", "integer", "text", "integer", "text", "text", "null", "text"} || status != "sending" || storedHash != hash.Hex() || storedClaim != claimID {
		return errors.New("signed broadcast authorization lost unresolved sending ownership")
	}
	var signed types.Transaction
	if err := signed.UnmarshalBinary(raw); err != nil || signed.Hash() != hash {
		return errors.New("signed broadcast authorization journal payload/hash mismatch")
	}
	// Iter2690-2692: bind the persisted nonce, chain and recovered EVM
	// signer to the exact transaction. Hash integrity alone cannot detect
	// tampering with the separate journal identity columns.
	if nonce < 0 || chainID <= 0 || signed.Nonce() != uint64(nonce) || signed.ChainId().Cmp(big.NewInt(chainID)) != 0 {
		return errors.New("signed broadcast authorization nonce/chain identity mismatch")
	}
	recovered, err := types.Sender(types.LatestSignerForChainID(big.NewInt(chainID)), &signed)
	if err != nil || recovered.Hex() != senderAddress {
		return errors.New("signed broadcast authorization signer identity mismatch")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}
