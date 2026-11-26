package sqlite

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

// BroadcastRecoveryEvidence is a read-only snapshot of an RPC window that
// survived process termination. It is NOT permission to rebroadcast or clear
// the barrier: a pending transaction can be accepted by an RPC node without
// appearing in a receipt query yet.
type BroadcastRecoveryEvidence struct {
	ClaimID         string
	Hash            common.Hash
	JournalPending  bool
	ClaimSending    bool
	JournalVerified bool
	JournalChainID  int64 // Only populated for a cryptographically verified signed journal.
}

// InspectBroadcastRecovery exposes the persisted identity for chain-side
// investigation without modifying the fence. An absent barrier is an error,
// rather than an implicit authorization to resume payments.
func (s *Store) InspectBroadcastRecovery(ctx context.Context) (BroadcastRecoveryEvidence, error) {
	var out BroadcastRecoveryEvidence
	if s == nil || s.db == nil || ctx == nil {
		return out, errors.New("invalid broadcast recovery inspection")
	}
	// Iter2700: read the marker and journal from one SQLite snapshot. A
	// separate connection may ACK or change ownership between independent
	// SELECTs; recovery evidence must not mix two different database epochs.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	var hash string
	var markerTypes [3]string
	err = tx.QueryRowContext(ctx, `SELECT claim_id,tx_hash,typeof(id),typeof(claim_id),typeof(tx_hash) FROM broadcast_inflight WHERE id=1`).Scan(&out.ClaimID, &hash, &markerTypes[0], &markerTypes[1], &markerTypes[2])
	if err != nil {
		return BroadcastRecoveryEvidence{}, fmt.Errorf("read durable RPC barrier: %w", err)
	}
	if markerTypes != [3]string{"integer", "text", "text"} || out.ClaimID == "" || strings.TrimSpace(out.ClaimID) != out.ClaimID || len(hash) != 66 || !strings.HasPrefix(hash, "0x") || !validHashHex2698(hash[2:]) || common.HexToHash(hash) == (common.Hash{}) || common.HexToHash(hash).Hex() != hash {
		return BroadcastRecoveryEvidence{}, errors.New("corrupt durable RPC barrier identity")
	}
	out.Hash = common.HexToHash(hash)
	var pending, sending int
	err = tx.QueryRowContext(ctx, `SELECT count(*), coalesce(max(CASE WHEN r.status='sending' THEN 1 ELSE 0 END),0) FROM signed_transaction_attempts a JOIN requests r ON r.id=a.claim_id WHERE a.claim_id=? AND a.tx_hash=? AND a.resolved_at IS NULL`, out.ClaimID, hash).Scan(&pending, &sending)
	if err != nil {
		return BroadcastRecoveryEvidence{}, fmt.Errorf("read RPC recovery journal: %w", err)
	}
	out.JournalPending = pending == 1
	out.ClaimSending = sending == 1
	// Iter2701: a matching text hash is not proof that the persisted signed
	// transaction is intact. Expose verified evidence only when payload,
	// nonce, chain and recovered signer all match the journal columns.
	if out.JournalPending {
		var raw []byte
		var nonce, chainID int64
		var sender, storedHash, storedClaim string
		var typesStored [6]string
		err = tx.QueryRowContext(ctx, `SELECT signed_tx,nonce,chain_id,sender_address,tx_hash,claim_id,typeof(signed_tx),typeof(nonce),typeof(chain_id),typeof(sender_address),typeof(tx_hash),typeof(claim_id) FROM signed_transaction_attempts WHERE claim_id=? AND tx_hash=? AND resolved_at IS NULL`, out.ClaimID, hash).Scan(&raw, &nonce, &chainID, &sender, &storedHash, &storedClaim, &typesStored[0], &typesStored[1], &typesStored[2], &typesStored[3], &typesStored[4], &typesStored[5])
		if err != nil {
			return BroadcastRecoveryEvidence{}, fmt.Errorf("read signed RPC recovery payload: %w", err)
		}
		if typesStored == [6]string{"blob", "integer", "integer", "text", "text", "text"} && nonce >= 0 && chainID > 0 && storedHash == hash && storedClaim == out.ClaimID {
			var signed types.Transaction
			if signed.UnmarshalBinary(raw) == nil && signed.Hash() == out.Hash && signed.Nonce() == uint64(nonce) && signed.ChainId().Cmp(big.NewInt(chainID)) == 0 {
				recovered, recoverErr := types.Sender(types.LatestSignerForChainID(big.NewInt(chainID)), &signed)
				out.JournalVerified = recoverErr == nil && recovered.Hex() == sender
				if out.JournalVerified {
					out.JournalChainID = chainID
				}
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return BroadcastRecoveryEvidence{}, err
	}
	return out, nil
}

func validHashHex2698(s string) bool { _, err := hex.DecodeString(s); return err == nil }
