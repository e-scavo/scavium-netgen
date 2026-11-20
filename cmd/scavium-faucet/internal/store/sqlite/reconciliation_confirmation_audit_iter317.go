package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// FencedConfirmationProof is a durable record of a fenced confirmed recovery.
// It is historical audit evidence, NOT current on-chain finality or permission
// to rebroadcast a transaction.
type FencedConfirmationProof struct {
	ClaimID         string
	ObservationID   int64
	TxHash          string
	BlockHash       string
	BlockNumber     int64
	GasUsed         int64
	Confirmations   int64
	FenceGeneration int64
	FenceOwner      string
	ResolvedAt      time.Time
}

// LoadFencedConfirmationProof reads and cross-checks a completed recovery against
// its original observation, signed journal, request and transaction. It uses a
// single SQLite snapshot and fails closed if any linked row is missing or
// inconsistent. A missing proof is reported as sql.ErrNoRows.
func (s *Store) LoadFencedConfirmationProof(ctx context.Context, claimID string) (*FencedConfirmationProof, error) {
	// Iter1047: malformed recovery readers must fail closed before opening SQLite.
	if s == nil || s.db == nil {
		return nil, errors.New("confirmation proof requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("recovery evidence requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if claimID == "" {
		return nil, errors.New("empty confirmation claim identity")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var proof FencedConfirmationProof
	var resolved, observationClaim, observationHash, observationOwner, observationAt, journalHash, requestStatus, journalResolved, transactionHash, transactionStatus string
	var observationGeneration, receiptFound, confirmed, reverted, transactionBlock, transactionGas int64
	var types [26]string
	err = tx.QueryRowContext(ctx, `SELECT p.claim_id,p.observation_id,p.tx_hash,p.block_hash,p.block_number,p.gas_used,p.confirmations,p.fence_generation,p.fence_owner,p.resolved_at,
 o.claim_id,o.tx_hash,o.fence_generation,o.fence_owner,o.receipt_found,o.confirmed,o.reverted,o.observed_at,
 a.tx_hash,a.resolved_at,r.status,t.tx_hash,t.status,t.block_number,t.gas_used,
 typeof(p.claim_id),typeof(p.observation_id),typeof(p.tx_hash),typeof(p.block_hash),typeof(p.block_number),typeof(p.gas_used),typeof(p.confirmations),typeof(p.fence_generation),typeof(p.fence_owner),typeof(p.resolved_at),
 typeof(o.claim_id),typeof(o.tx_hash),typeof(o.fence_generation),typeof(o.fence_owner),typeof(o.receipt_found),typeof(o.confirmed),typeof(o.reverted),typeof(o.observed_at),
 typeof(a.tx_hash),typeof(a.resolved_at),typeof(r.status),typeof(t.tx_hash),typeof(t.status),typeof(t.block_number),typeof(t.gas_used),typeof(o.id)
 FROM reconciliation_confirmations p
 LEFT JOIN reconciliation_observations o ON o.id=p.observation_id
 LEFT JOIN signed_transaction_attempts a ON a.claim_id=p.claim_id
 LEFT JOIN requests r ON r.id=p.claim_id
 LEFT JOIN transactions t ON t.request_id=p.claim_id
 WHERE CAST(p.claim_id AS TEXT)=?`, claimID).Scan(
		&proof.ClaimID, &proof.ObservationID, &proof.TxHash, &proof.BlockHash, &proof.BlockNumber, &proof.GasUsed, &proof.Confirmations, &proof.FenceGeneration, &proof.FenceOwner, &resolved,
		&observationClaim, &observationHash, &observationGeneration, &observationOwner, &receiptFound, &confirmed, &reverted, &observationAt,
		&journalHash, &journalResolved, &requestStatus, &transactionHash, &transactionStatus, &transactionBlock, &transactionGas,
		&types[0], &types[1], &types[2], &types[3], &types[4], &types[5], &types[6], &types[7], &types[8], &types[9],
		&types[10], &types[11], &types[12], &types[13], &types[14], &types[15], &types[16], &types[17], &types[18], &types[19], &types[20], &types[21], &types[22], &types[23], &types[24], &types[25])
	if err != nil {
		return nil, err
	}
	expected := [26]string{"text", "integer", "text", "text", "integer", "integer", "integer", "integer", "text", "text", "text", "text", "integer", "text", "integer", "integer", "integer", "text", "text", "text", "text", "text", "text", "integer", "integer", "integer"}
	at, timeErr := time.Parse(time.RFC3339Nano, resolved)
	observedTime, observedErr := time.Parse(time.RFC3339Nano, observationAt)
	journalTime, journalErr := time.Parse(time.RFC3339Nano, journalResolved)
	if types != expected || !validFenceInput(proof.FenceOwner, time.Second) || timeErr != nil || observedErr != nil || journalErr != nil || at.IsZero() || observedTime.IsZero() || journalTime.IsZero() || observedTime.After(at) || journalTime.Before(observedTime) || journalTime.Before(at) || journalTime.After(time.Now().UTC()) || at.After(time.Now().UTC()) || proof.ClaimID != claimID || proof.ObservationID <= 0 || proof.FenceGeneration <= 0 || proof.Confirmations <= 0 || proof.BlockNumber < 0 || proof.GasUsed < 0 || proof.FenceOwner == "" ||
		common.HexToHash(proof.TxHash) == (common.Hash{}) || common.HexToHash(proof.BlockHash) == (common.Hash{}) ||
		proof.TxHash != common.HexToHash(proof.TxHash).Hex() || proof.BlockHash != common.HexToHash(proof.BlockHash).Hex() ||
		observationClaim != claimID || observationHash != proof.TxHash || observationGeneration != proof.FenceGeneration || observationOwner != proof.FenceOwner || receiptFound != 1 || confirmed != 1 || reverted != 0 ||
		journalHash != proof.TxHash || journalResolved == "" || requestStatus != "confirmed" || transactionHash != proof.TxHash || transactionStatus != "confirmed" || transactionBlock != proof.BlockNumber || transactionGas != proof.GasUsed {
		return nil, fmt.Errorf("corrupt or inconsistent fenced confirmation proof for %q", claimID)
	}
	// A join must not silently multiply a proof because of duplicate historical
	// transactions or attempts. These counts share the same read snapshot.
	var journalCount, transactionCount, observationCount, proofCount int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE CAST(claim_id AS TEXT)=?`, claimID).Scan(&journalCount); err != nil {
		return nil, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE CAST(request_id AS TEXT)=?`, claimID).Scan(&transactionCount); err != nil {
		return nil, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE id=?`, proof.ObservationID).Scan(&observationCount); err != nil {
		return nil, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE CAST(claim_id AS TEXT)=?`, claimID).Scan(&proofCount); err != nil {
		return nil, err
	}
	if journalCount != 1 || transactionCount != 1 || observationCount != 1 || proofCount != 1 {
		return nil, errors.New("ambiguous fenced confirmation linked inventory")
	}
	// Verify the physical identity types of *every* linked row. SQLite may
	// coerce BLOB identities into TEXT for CAST-based joins and counts; a
	// matching value is not sufficient evidence of a canonical identity.
	for _, check := range []struct {
		query string
		want  int64
	}{
		{`SELECT COUNT(*) FROM requests WHERE CAST(id AS TEXT)=? AND typeof(id)='text'`, 1},
		{`SELECT COUNT(*) FROM signed_transaction_attempts WHERE CAST(claim_id AS TEXT)=? AND typeof(claim_id)='text'`, 1},
		{`SELECT COUNT(*) FROM transactions WHERE CAST(request_id AS TEXT)=? AND typeof(request_id)='text'`, 1},
		{`SELECT COUNT(*) FROM reconciliation_observations WHERE id=? AND typeof(id)='integer'`, 1},
	} {
		var count int64
		arg := any(claimID)
		if check.query == `SELECT COUNT(*) FROM reconciliation_observations WHERE id=? AND typeof(id)='integer'` {
			arg = proof.ObservationID
		}
		if err := tx.QueryRowContext(ctx, check.query, arg).Scan(&count); err != nil {
			return nil, err
		}
		if count != check.want {
			return nil, errors.New("non-canonical fenced confirmation linked identity")
		}
	}
	proof.ResolvedAt = at
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &proof, nil
}
