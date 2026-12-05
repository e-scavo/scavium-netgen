package sqlite

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/big"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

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
	// Iter3234: the claim's payout destination and amount are part of the
	// signed recovery authority. Capture their exact SQLite representations
	// before the marker DELETE: an AFTER DELETE trigger must not be able to
	// silently rewrite the recipient or value while releasing RPC ownership.
	var claimAddress, claimAmount string
	var claimAddressKind, claimAmountKind string
	if err = tx.QueryRowContext(ctx, `SELECT address,amount_wei,typeof(address),typeof(amount_wei) FROM requests WHERE id=? AND status='sending'`, evidence.ClaimID).Scan(&claimAddress, &claimAmount, &claimAddressKind, &claimAmountKind); err != nil {
		return fmt.Errorf("recheck RPC recovery payout identity: %w", err)
	}
	if claimAddressKind != "text" || claimAmountKind != "text" || claimAddress == "" || claimAmount == "" {
		return errors.New("RPC recovery payout identity invalid")
	}
	// Iter3244: preserve the entire reserved payout contract, not just its
	// destination and amount. A DELETE trigger could otherwise replace the
	// asset, token contract or reservation generation without changing status.
	// Preserve storage classes too: SQLite affinity must not hide a mutation.
	var payoutContract [4]string
	if err = tx.QueryRowContext(ctx, `SELECT quote(token_id),quote(token_type),quote(token_address),quote(signed_payout_reservation_version) FROM requests WHERE id=? AND status='sending'`, evidence.ClaimID).Scan(&payoutContract[0], &payoutContract[1], &payoutContract[2], &payoutContract[3]); err != nil {
		return fmt.Errorf("recheck RPC recovery asset identity: %w", err)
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
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		return fmt.Errorf("broadcast recovery header before release: %w", err)
	}
	currentOK, currentErr := chain.MatchCanonicalHeader6488_18(ctx, rpc, currentHeader, currentReceipt.BlockNumber, currentReceipt.BlockHash)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if currentErr != nil {
		return fmt.Errorf("broadcast recovery published block before release: %w", currentErr)
	}
	if !currentOK {
		return errors.New("broadcast recovery canonical block changed before release")
	}
	// Iter3871: the release writer epoch must not trust a single head sample.
	// A provider can roll back after the depth check but before the marker
	// deletion, while the receipt block and its header still look canonical.
	finalHead, headErr := rpc.BlockNumber(ctx)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if headErr != nil {
		return fmt.Errorf("recheck RPC recovery head before release: %w", headErr)
	}
	if finalHead < currentHead {
		return errors.New("broadcast recovery head regressed before release")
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
	// Iter3228: DELETE triggers can install a live reconciliation owner while
	// removing the RPC marker. Revalidate authority inside this writer epoch;
	// rollback restores both marker and lease if the handoff is unsafe.
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return fmt.Errorf("RPC recovery reconciliation authority changed before commit: %w", err)
	}
	// Iter3229: the DELETE itself can execute arbitrary SQLite triggers. A
	// trigger may resolve the journal, change its signed identity, or move
	// the claim out of sending after the pre-delete checks. Re-read all
	// authority-bearing fields in the same writer epoch, and rollback the
	// entire marker deletion if the signed recovery proof has changed.
	var finalRaw []byte
	var finalNonce, finalChainID int64
	var finalSender, finalHash, finalClaim, finalStatus string
	var finalKinds [7]string
	err = tx.QueryRowContext(ctx, `SELECT a.signed_tx,a.nonce,a.chain_id,a.sender_address,a.tx_hash,a.claim_id,r.status,typeof(a.signed_tx),typeof(a.nonce),typeof(a.chain_id),typeof(a.sender_address),typeof(a.tx_hash),typeof(a.claim_id),typeof(r.status) FROM signed_transaction_attempts a JOIN requests r ON r.id=a.claim_id WHERE a.claim_id=? AND a.tx_hash=? AND a.resolved_at IS NULL`, evidence.ClaimID, evidence.Hash.Hex()).Scan(&finalRaw, &finalNonce, &finalChainID, &finalSender, &finalHash, &finalClaim, &finalStatus, &finalKinds[0], &finalKinds[1], &finalKinds[2], &finalKinds[3], &finalKinds[4], &finalKinds[5], &finalKinds[6])
	if err != nil || finalKinds != [7]string{"blob", "integer", "integer", "text", "text", "text", "text"} || finalNonce != nonce || finalChainID != chainID || finalSender != sender || finalHash != storedHash || finalClaim != storedClaim || finalStatus != "sending" || !bytes.Equal(finalRaw, raw) {
		return errors.New("RPC recovery journal or claim changed during marker deletion")
	}
	// Iter3235: DELETE triggers can mutate request fields without changing
	// its status. A successful handoff requires the payout identity to remain
	// byte-for-byte identical through the transaction's final writer epoch.
	var finalAddress, finalAmount, finalAddressKind, finalAmountKind string
	if err = tx.QueryRowContext(ctx, `SELECT address,amount_wei,typeof(address),typeof(amount_wei) FROM requests WHERE id=? AND status='sending'`, evidence.ClaimID).Scan(&finalAddress, &finalAmount, &finalAddressKind, &finalAmountKind); err != nil || finalAddressKind != claimAddressKind || finalAmountKind != claimAmountKind || finalAddress != claimAddress || finalAmount != claimAmount {
		return errors.New("RPC recovery payout identity changed during marker deletion")
	}
	// Iter3245: compare the asset and reservation identity after trigger
	// execution, within the same writer epoch as the marker deletion.
	var finalPayoutContract [4]string
	if err = tx.QueryRowContext(ctx, `SELECT quote(token_id),quote(token_type),quote(token_address),quote(signed_payout_reservation_version) FROM requests WHERE id=? AND status='sending'`, evidence.ClaimID).Scan(&finalPayoutContract[0], &finalPayoutContract[1], &finalPayoutContract[2], &finalPayoutContract[3]); err != nil || finalPayoutContract != payoutContract {
		return errors.New("RPC recovery asset or reservation identity changed during marker deletion")
	}
	// Iter3874: the marker DELETE and its triggers run after the previous
	// canonical-depth check. A late provider rollback must still abort the
	// writer epoch and restore the marker instead of transferring authority.
	commitHead, commitHeadErr := rpc.BlockNumber(ctx)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if commitHeadErr != nil {
		return fmt.Errorf("recheck RPC recovery head after marker deletion: %w", commitHeadErr)
	}
	if commitHead < finalHead {
		return errors.New("broadcast recovery head regressed after marker deletion")
	}
	// Iter3877: a provider can switch networks after the earlier identity
	// checks while SQLite DELETE triggers execute. Never commit the release
	// unless the final RPC identity still matches the signed transaction.
	if hasChainIdentity {
		commitChain, chainErr := identityRPC.ChainID(ctx)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if chainErr != nil {
			return fmt.Errorf("recheck RPC recovery chain after marker deletion: %w", chainErr)
		}
		if commitChain == nil || commitChain.Cmp(big.NewInt(chainID)) != 0 {
			return errors.New("broadcast recovery RPC chain identity changed after marker deletion")
		}
	}
	// Iter3880: the DELETE and its triggers can overlap a reorg that changes
	// the receipt or canonical block without lowering the latest head. Verify
	// the same canonical evidence again in the final writer epoch.
	commitReceipt, receiptErr := rpc.TransactionReceipt(ctx, evidence.Hash)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if receiptErr != nil {
		return fmt.Errorf("recheck RPC recovery receipt after marker deletion: %w", receiptErr)
	}
	if commitReceipt == nil || commitReceipt.TxHash != evidence.Hash || commitReceipt.Status != types.ReceiptStatusSuccessful || commitReceipt.BlockNumber == nil || commitReceipt.BlockNumber.Cmp(currentReceipt.BlockNumber) != 0 || commitReceipt.BlockHash != evidence.ReceiptBlockHash || commitReceipt.GasUsed != evidence.ReceiptGasUsed || commitReceipt.TransactionIndex != evidence.ReceiptTxIndex {
		return errors.New("broadcast recovery receipt changed after marker deletion")
	}
	commitHeader, headerErr := rpc.HeaderByNumber(ctx, commitReceipt.BlockNumber)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if headerErr != nil {
		return fmt.Errorf("recheck RPC recovery header after marker deletion: %w", headerErr)
	}
	commitOK, commitErr := chain.MatchCanonicalHeader6488_18(ctx, rpc, commitHeader, commitReceipt.BlockNumber, commitReceipt.BlockHash)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if commitErr != nil {
		return fmt.Errorf("broadcast recovery published block after marker deletion: %w", commitErr)
	}
	if !commitOK {
		return errors.New("broadcast recovery canonical block changed after marker deletion")
	}
	return tx.Commit()
}
