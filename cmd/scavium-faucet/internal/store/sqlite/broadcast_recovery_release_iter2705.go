package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"

	"github.com/ethereum/go-ethereum/common"
)

// ReleaseVerifiedBroadcastBarrier2705 transfers a stranded RPC marker back to
// normal fenced reconciliation ONLY after the caller has independently obtained
// canonical successful receipt evidence with the required confirmations.
// It does not resolve the journal, ACK a claim or authorize another broadcast.
// The chain evidence is obtained internally, not trusted from caller flags.
// The journal identity is checked again against the persisted identity in one writer epoch.
// Chain finality is an external assumption; callers must refresh evidence
// immediately before invoking this method and tolerate subsequent reorgs.
func (s *Store) ReleaseVerifiedBroadcastBarrier2705(ctx context.Context, rpc BroadcastRecoveryChainReader, minConfirmations uint64) error {
	if s == nil || s.db == nil || ctx == nil || rpc == nil || minConfirmations == 0 {
		return errors.New("invalid broadcast recovery release")
	}
	// Never transfer ownership while the original RPC process still holds its
	// OS lock. A crash releases this lock while preserving the SQLite marker.
	lock, lockErr := s.broadcastLockFile(ctx)
	if lockErr != nil {
		return fmt.Errorf("RPC recovery requires stopped broadcaster: %w", lockErr)
	}
	defer unlockBroadcastFile(lock)
	evidence, inspectErr := s.InspectBroadcastChainEvidence2703(ctx, rpc, minConfirmations)
	if inspectErr != nil {
		return inspectErr
	}
	if !evidence.ReceiptFound || !evidence.Canonical || !evidence.Successful || !evidence.FinalitySatisfied || evidence.Confirmations == 0 || !evidence.JournalPending || !evidence.ClaimSending || !evidence.JournalVerified || evidence.ClaimID == "" || evidence.Hash == (common.Hash{}) {
		return errors.New("insufficient canonical evidence to release RPC barrier")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Serialize against concurrent reconciliation, ACK and marker mutations.
	if _, err = tx.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=generation WHERE id=1`); err != nil {
		return err
	}
	if err = rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return err
	}
	var pending int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts a JOIN requests r ON r.id=a.claim_id WHERE a.claim_id=? AND a.tx_hash=? AND a.resolved_at IS NULL AND r.status='sending'`, evidence.ClaimID, evidence.Hash.Hex()).Scan(&pending); err != nil {
		return err
	}
	if pending != 1 {
		return errors.New("broadcast journal no longer pending")
	}
	// Iter2706: chain evidence was gathered outside the writer epoch. Revalidate
	// the signed bytes and every identity column under the same transaction
	// that deletes the marker. A concurrent journal mutation must fail closed.
	var raw []byte
	var nonce, chainID int64
	var sender, storedHash, storedClaim string
	var classes [6]string
	err = tx.QueryRowContext(ctx, `SELECT signed_tx,nonce,chain_id,sender_address,tx_hash,claim_id,typeof(signed_tx),typeof(nonce),typeof(chain_id),typeof(sender_address),typeof(tx_hash),typeof(claim_id) FROM signed_transaction_attempts WHERE claim_id=? AND tx_hash=? AND resolved_at IS NULL`, evidence.ClaimID, evidence.Hash.Hex()).Scan(&raw, &nonce, &chainID, &sender, &storedHash, &storedClaim, &classes[0], &classes[1], &classes[2], &classes[3], &classes[4], &classes[5])
	if err != nil {
		return fmt.Errorf("recheck signed recovery journal: %w", err)
	}
	if classes != [6]string{"blob", "integer", "integer", "text", "text", "text"} || nonce < 0 || chainID <= 0 || storedHash != evidence.Hash.Hex() || storedClaim != evidence.ClaimID {
		return errors.New("signed recovery journal identity changed")
	}
	var signed types.Transaction
	if err := signed.UnmarshalBinary(raw); err != nil || signed.Hash() != evidence.Hash || signed.Nonce() != uint64(nonce) || signed.ChainId().Cmp(big.NewInt(chainID)) != 0 {
		return errors.New("signed recovery journal payload changed")
	}
	recovered, recoverErr := types.Sender(types.LatestSignerForChainID(big.NewInt(chainID)), &signed)
	if recoverErr != nil || recovered.Hex() != sender {
		return errors.New("signed recovery journal signer changed")
	}
	// Iter2716: the marker itself is part of the recovery proof. A concurrent
	// writer may replace or corrupt it during the external chain inspection.
	// Compare both its exact values and SQLite storage classes in the same
	// writer epoch that performs the delete; SQLite coercion is not authority.
	var markerClaim, markerHash string
	var markerKinds [3]string
	if err = tx.QueryRowContext(ctx, `SELECT claim_id,tx_hash,typeof(id),typeof(claim_id),typeof(tx_hash) FROM broadcast_inflight WHERE id=1`).Scan(&markerClaim, &markerHash, &markerKinds[0], &markerKinds[1], &markerKinds[2]); err != nil {
		return fmt.Errorf("recheck RPC recovery marker: %w", err)
	}
	if markerKinds != [3]string{"integer", "text", "text"} || markerClaim != evidence.ClaimID || markerHash != evidence.Hash.Hex() {
		return errors.New("RPC recovery marker identity changed")
	}
	// Iter2742: a live RPC adapter may expose ChainID. A node failover
	// between receipt reads must not authorize releasing a journal prepared
	// for a different network, even if the returned receipt looks canonical.
	// The legacy minimal read-only interface is retained for offline fixtures;
	// production callers should supply ChainID to enable this additional gate.
	identityRPC, hasChainIdentity := rpc.(interface {
		ChainID(context.Context) (*big.Int, error)
	})
	if hasChainIdentity {
		observedChain, identityErr := identityRPC.ChainID(ctx)
		if identityErr != nil || observedChain == nil || observedChain.Cmp(big.NewInt(chainID)) != 0 {
			return errors.New("broadcast recovery RPC chain identity changed before release")
		}
	}
	// Iter2736: the initial receipt/header/head inspection runs outside the
	// SQLite writer epoch. Recheck canonical evidence immediately before the
	// irreversible marker deletion, after all durable journal identity checks.
	// This narrows the reorg window; it is NOT a chain-finality guarantee.
	currentReceipt, err := rpc.TransactionReceipt(ctx, evidence.Hash)
	if err != nil || currentReceipt == nil || currentReceipt.TxHash != evidence.Hash || currentReceipt.Status != types.ReceiptStatusSuccessful || currentReceipt.BlockNumber == nil || currentReceipt.BlockNumber.Sign() <= 0 || !currentReceipt.BlockNumber.IsUint64() || currentReceipt.BlockHash == (common.Hash{}) || currentReceipt.BlockHash != evidence.ReceiptBlockHash || currentReceipt.BlockNumber.Uint64() != evidence.ReceiptBlockNumber || currentReceipt.GasUsed != evidence.ReceiptGasUsed || currentReceipt.TransactionIndex != evidence.ReceiptTxIndex {
		return errors.New("broadcast recovery receipt changed before release")
	}
	currentHead, err := rpc.BlockNumber(ctx)
	if err != nil || currentReceipt.BlockNumber.Uint64() > currentHead || currentHead-currentReceipt.BlockNumber.Uint64() < minConfirmations-1 {
		return errors.New("broadcast recovery confirmations changed before release")
	}
	currentHeader, err := rpc.HeaderByNumber(ctx, currentReceipt.BlockNumber)
	if err != nil || currentHeader == nil || currentHeader.Number == nil || currentHeader.Number.Cmp(currentReceipt.BlockNumber) != 0 || currentHeader.Hash() != currentReceipt.BlockHash {
		return errors.New("broadcast recovery canonical block changed before release")
	}
	// Iter2743: a provider can switch networks during the second receipt,
	// head or header call. Check the live network again after those reads,
	// before the durable deletion commits.
	if hasChainIdentity {
		observedChain, identityErr := identityRPC.ChainID(ctx)
		if identityErr != nil || observedChain == nil || observedChain.Cmp(big.NewInt(chainID)) != 0 {
			return errors.New("broadcast recovery RPC chain identity changed during final inspection")
		}
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM broadcast_inflight WHERE id=1 AND claim_id=? AND tx_hash=?`, evidence.ClaimID, evidence.Hash.Hex())
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("broadcast barrier changed during recovery: %d", affected)
	}
	// Iter2931: a DELETE trigger can recreate the RPC barrier before commit.
	// A successful RowsAffected is not proof that authority was transferred.
	var remaining int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&remaining); err != nil {
		return err
	}
	if remaining != 0 {
		return errors.New("RPC recovery barrier reappeared before commit")
	}
	return tx.Commit()
}
