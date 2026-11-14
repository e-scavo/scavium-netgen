package sqlite

import (
	"context"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/core/types"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// UnresolvedSignedAttempt is immutable evidence for a read-only reconciliation
// pass. The raw signed bytes are never rebroadcast by this API.
type UnresolvedSignedAttempt struct {
	ClaimID string
	Hash    common.Hash
	Signed  []byte
	Nonce   uint64
	Sender  common.Address
	ChainID int64
}

// ListUnresolvedSignedAttempts enumerates durable attempts in deterministic
// order. Corrupt records are errors, never treated as absent transactions.
func (s *Store) ListUnresolvedSignedAttempts(ctx context.Context) ([]UnresolvedSignedAttempt, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT claim_id, tx_hash, signed_tx, nonce, sender_address, chain_id FROM signed_transaction_attempts WHERE resolved_at IS NULL ORDER BY prepared_at, claim_id`)
	if err != nil {
		return nil, fmt.Errorf("list signed attempts: %w", err)
	}
	defer rows.Close()
	var result []UnresolvedSignedAttempt
	for rows.Next() {
		var a UnresolvedSignedAttempt
		var hash, sender string
		var nonce int64
		if err := rows.Scan(&a.ClaimID, &hash, &a.Signed, &nonce, &sender, &a.ChainID); err != nil {
			return nil, err
		}
		if a.ClaimID == "" || !common.IsHexAddress(sender) || !strings.HasPrefix(hash, "0x") || len(hash) != 66 || !isHexString(hash[2:]) || nonce < 0 || a.ChainID <= 0 || len(a.Signed) == 0 {
			return nil, fmt.Errorf("invalid durable signed attempt for claim %q", a.ClaimID)
		}
		a.Hash = common.HexToHash(hash)
		a.Sender = common.HexToAddress(sender)
		if a.Hash == (common.Hash{}) || a.Sender == (common.Address{}) {
			return nil, fmt.Errorf("invalid durable signed attempt for claim %q", a.ClaimID)
		}
		a.Nonce = uint64(nonce)
		if err := validateStoredSignedAttempt(a); err != nil {
			return nil, fmt.Errorf("invalid durable signed attempt for claim %q: %w", a.ClaimID, err)
		}
		result = append(result, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func isHexString(s string) bool {
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// validateStoredSignedAttempt prevents corrupted journal rows from reaching
// RPC inspection or being presented as trustworthy recovery evidence.
func validateStoredSignedAttempt(a UnresolvedSignedAttempt) error {
	var signedTx types.Transaction
	if err := signedTx.UnmarshalBinary(a.Signed); err != nil {
		return fmt.Errorf("decode signed bytes: %w", err)
	}
	if !signedTx.Protected() || signedTx.Hash() != a.Hash || signedTx.Nonce() != a.Nonce || signedTx.ChainId().Cmp(big.NewInt(a.ChainID)) != 0 {
		return fmt.Errorf("signed hash, nonce or protected chain ID mismatch")
	}
	recovered, err := types.Sender(types.LatestSignerForChainID(big.NewInt(a.ChainID)), &signedTx)
	if err != nil || recovered != a.Sender {
		return fmt.Errorf("signed sender mismatch or invalid signature: %v", err)
	}
	return nil
}
