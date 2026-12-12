package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	evmtypes "github.com/ethereum/go-ethereum/core/types"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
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
	return s.LoadFencedConfirmationProofAtDepth1385(ctx, claimID, 1)
}

// LoadFencedConfirmationProofAtDepth1385 is a historical audit reader with an
// explicit finality floor. A durable proof is never a live chain guarantee;
// operators must still use canonical RPC when making current finality claims.
func (s *Store) LoadFencedConfirmationProofAtDepth1385(ctx context.Context, claimID string, minConfirmations uint64) (*FencedConfirmationProof, error) {
	if minConfirmations == 0 || minConfirmations > math.MaxInt64 {
		return nil, errors.New("invalid confirmation depth")
	}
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
	var transactionCreated, transactionUpdated string
	var types [28]string
	err = tx.QueryRowContext(ctx, `SELECT p.claim_id,p.observation_id,p.tx_hash,p.block_hash,p.block_number,p.gas_used,p.confirmations,p.fence_generation,p.fence_owner,p.resolved_at,
 o.claim_id,o.tx_hash,o.fence_generation,o.fence_owner,o.receipt_found,o.confirmed,o.reverted,o.observed_at,
 a.tx_hash,a.resolved_at,r.status,t.tx_hash,t.status,t.block_number,t.gas_used,t.created_at,t.updated_at,
 typeof(p.claim_id),typeof(p.observation_id),typeof(p.tx_hash),typeof(p.block_hash),typeof(p.block_number),typeof(p.gas_used),typeof(p.confirmations),typeof(p.fence_generation),typeof(p.fence_owner),typeof(p.resolved_at),
 typeof(o.claim_id),typeof(o.tx_hash),typeof(o.fence_generation),typeof(o.fence_owner),typeof(o.receipt_found),typeof(o.confirmed),typeof(o.reverted),typeof(o.observed_at),
 typeof(a.tx_hash),typeof(a.resolved_at),typeof(r.status),typeof(t.tx_hash),typeof(t.status),typeof(t.block_number),typeof(t.gas_used),typeof(o.id),typeof(t.created_at),typeof(t.updated_at)
 FROM reconciliation_confirmations p
 LEFT JOIN reconciliation_observations o ON o.id=p.observation_id
 LEFT JOIN signed_transaction_attempts a ON a.claim_id=p.claim_id
 LEFT JOIN requests r ON r.id=p.claim_id
 LEFT JOIN transactions t ON t.request_id=p.claim_id
 WHERE CAST(p.claim_id AS TEXT)=?`, claimID).Scan(
		&proof.ClaimID, &proof.ObservationID, &proof.TxHash, &proof.BlockHash, &proof.BlockNumber, &proof.GasUsed, &proof.Confirmations, &proof.FenceGeneration, &proof.FenceOwner, &resolved,
		&observationClaim, &observationHash, &observationGeneration, &observationOwner, &receiptFound, &confirmed, &reverted, &observationAt,
		&journalHash, &journalResolved, &requestStatus, &transactionHash, &transactionStatus, &transactionBlock, &transactionGas, &transactionCreated, &transactionUpdated,
		&types[0], &types[1], &types[2], &types[3], &types[4], &types[5], &types[6], &types[7], &types[8], &types[9],
		&types[10], &types[11], &types[12], &types[13], &types[14], &types[15], &types[16], &types[17], &types[18], &types[19], &types[20], &types[21], &types[22], &types[23], &types[24], &types[25], &types[26], &types[27])
	if err != nil {
		return nil, err
	}
	expected := [28]string{"text", "integer", "text", "text", "integer", "integer", "integer", "integer", "text", "text", "text", "text", "integer", "text", "integer", "integer", "integer", "text", "text", "text", "text", "text", "text", "integer", "integer", "integer", "text", "text"}
	now1390 := time.Now().UTC()
	at, timeErr := time.Parse(time.RFC3339Nano, resolved)
	observedTime, observedErr := time.Parse(time.RFC3339Nano, observationAt)
	journalTime, journalErr := time.Parse(time.RFC3339Nano, journalResolved)
	createdTime, createdErr := time.Parse(time.RFC3339Nano, transactionCreated)
	updatedTime, updatedErr := time.Parse(time.RFC3339Nano, transactionUpdated)
	if types != expected || createdErr != nil || updatedErr != nil || createdTime.IsZero() || updatedTime.IsZero() || updatedTime.Before(createdTime) || createdTime.After(now1390) || updatedTime.After(now1390) || !validFenceInput(proof.FenceOwner, time.Second) || timeErr != nil || observedErr != nil || journalErr != nil || at.IsZero() || observedTime.IsZero() || journalTime.IsZero() || observedTime.After(at) || journalTime.Before(observedTime) || journalTime.Before(at) || journalTime.After(now1390) || at.After(now1390) || observedTime.After(now1390) || proof.ClaimID != claimID || proof.ObservationID <= 0 || proof.FenceGeneration <= 0 || proof.Confirmations < int64(minConfirmations) || proof.BlockNumber <= 0 || proof.GasUsed < 21000 || proof.FenceOwner == "" ||
		common.HexToHash(proof.TxHash) == (common.Hash{}) || common.HexToHash(proof.BlockHash) == (common.Hash{}) ||
		proof.TxHash != common.HexToHash(proof.TxHash).Hex() || proof.BlockHash != common.HexToHash(proof.BlockHash).Hex() ||
		len(proof.TxHash) != 66 || len(proof.BlockHash) != 66 ||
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
	// Iter1386-1388: historical proof must remain bound to the actual signed
	// EVM transaction, not merely to a mutable journal hash string. Verify
	// the original binary payload, nonce, chain ID, sender and preparation
	// chronology in the same SQLite snapshot as the terminal proof.
	var rawSigned []byte
	var journalNonce, journalChainID int64
	var journalSender, preparedAt string
	var signedKinds [5]string
	if err := tx.QueryRowContext(ctx, `SELECT signed_tx,nonce,chain_id,sender_address,prepared_at,
		typeof(signed_tx),typeof(nonce),typeof(chain_id),typeof(sender_address),typeof(prepared_at)
		FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(
		&rawSigned, &journalNonce, &journalChainID, &journalSender, &preparedAt,
		&signedKinds[0], &signedKinds[1], &signedKinds[2], &signedKinds[3], &signedKinds[4]); err != nil {
		return nil, err
	}
	preparedTime, preparedErr := time.Parse(time.RFC3339Nano, preparedAt)
	if signedKinds != [5]string{"blob", "integer", "integer", "text", "text"} ||
		journalNonce < 0 || journalChainID <= 0 || preparedErr != nil || preparedTime.IsZero() ||
		preparedTime.After(observedTime) || preparedTime.After(at) || preparedTime.After(now1390) ||
		!common.IsHexAddress(journalSender) {
		return nil, errors.New("invalid fenced confirmation signed journal metadata")
	}
	var signedTx evmtypes.Transaction
	if err := signedTx.UnmarshalBinary(rawSigned); err != nil {
		return nil, fmt.Errorf("invalid fenced confirmation signed payload: %w", err)
	}
	// Iter1391: a mined EVM receipt cannot consume more gas than the
	// signed transaction authorized. The persisted receipt and terminal row
	// agree with each other, but both could be corrupted in the same way.
	if uint64(proof.GasUsed) > signedTx.Gas() {
		return nil, errors.New("fenced confirmation gas exceeds signed transaction limit")
	}
	if signedTx.Hash().Hex() != proof.TxHash || signedTx.Nonce() != uint64(journalNonce) ||
		!signedTx.Protected() || signedTx.ChainId().Cmp(big.NewInt(journalChainID)) != 0 {
		return nil, errors.New("fenced confirmation signed transaction identity mismatch")
	}
	signer := evmtypes.LatestSignerForChainID(signedTx.ChainId())
	sender, err := evmtypes.Sender(signer, &signedTx)
	if err != nil || sender != common.HexToAddress(journalSender) {
		return nil, errors.New("fenced confirmation signed transaction sender mismatch")
	}
	// Iter1394: the terminal transaction must describe the actual signed EVM
	// transfer. A matching hash and gas record cannot justify a payout when
	// its from/to/value columns have been independently corrupted.
	var terminalFrom, terminalTo, terminalValue string
	var terminalKinds [3]string
	if err := tx.QueryRowContext(ctx, `SELECT from_address,to_address,value_wei,
		typeof(from_address),typeof(to_address),typeof(value_wei)
		FROM transactions WHERE request_id=?`, claimID).Scan(
		&terminalFrom, &terminalTo, &terminalValue,
		&terminalKinds[0], &terminalKinds[1], &terminalKinds[2]); err != nil {
		return nil, err
	}
	// Iter6568: economic ERC20 metadata must be checked against the reserved
	// asset and canonical transfer calldata, not envelope To/value. Native
	// historical proof readers retain their original raw-transfer contract.
	to := signedTx.To()
	value, valueOK := new(big.Int).SetString(terminalValue, 10)
	if terminalKinds != [3]string{"text", "text", "text"} || to == nil ||
		!common.IsHexAddress(terminalFrom) || !common.IsHexAddress(terminalTo) ||
		common.HexToAddress(terminalFrom) != sender || !valueOK || value.Sign() < 0 ||
		value.BitLen() > 256 || value.String() != terminalValue {
		return nil, errors.New("fenced confirmation terminal transfer differs from signed EVM transaction")
	}
	var tokenType, tokenStorage string
	if err := tx.QueryRowContext(ctx, `SELECT token_type,typeof(token_type) FROM requests WHERE id=?`, claimID).Scan(&tokenType, &tokenStorage); err != nil {
		return nil, err
	}
	if tokenStorage != "text" {
		return nil, errors.New("fenced confirmation reservation asset has invalid storage")
	}
	if tokenType == string(domain.TokenTypeERC20) {
		payment := domain.Transaction{From: sender, To: common.HexToAddress(terminalTo), ValueWei: value}
		if err := validateERC20AckPayout6568(ctx, tx, claimID, &signedTx, payment); err != nil {
			return nil, fmt.Errorf("fenced confirmation ERC20 payout: %w", err)
		}
		var matching int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions t JOIN requests r ON r.id=t.request_id WHERE r.id=?
          AND t.token_id=r.token_id AND t.token_symbol=r.token_symbol AND t.token_type=r.token_type
          AND lower(t.token_address)=lower(r.token_address) AND t.token_decimals=r.token_decimals
          AND typeof(t.token_id)='text' AND typeof(t.token_symbol)='text' AND typeof(t.token_type)='text'
          AND typeof(t.token_address)='text' AND typeof(t.token_decimals)='integer'`, claimID).Scan(&matching); err != nil || matching != 1 {
			return nil, errors.New("fenced confirmation terminal asset differs from reserved ERC20")
		}
	} else if common.HexToAddress(terminalTo) != *to || terminalValue != signedTx.Value().String() {
		return nil, errors.New("fenced confirmation terminal transfer differs from signed EVM transaction")
	}

	proof.ResolvedAt = at
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	// Iter2412: the read transaction may finish while its caller is cancelled.
	// Historical evidence must not be returned as an authorized successful read
	// when the caller no longer owns a live request. This is not a live chain
	// finality check; canonicality still requires a fresh RPC inspection.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &proof, nil
}
