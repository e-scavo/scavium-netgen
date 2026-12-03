package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
)

// claimControlSnapshot5947 records the persisted claim row after the audited
// transition and before committing its immutable receipt. It is intentionally
// exact-byte (not case-folded): a legacy or cross-process writer may silently
// replace recipient, economics or claim metadata without updating updated_at.
// Signed attempt and transaction history are guarded independently.
func claimControlSnapshot5947(ctx context.Context, tx *sql.Tx, id string) (string, error) {
	var address, amount, status, reason, idempotency, created, updated, nextAttempt string
	var tokenID, tokenSymbol, tokenType, tokenAddress, campaignID, invitationCode, accountingAt string
	var retries, decimals, reservation int64
	err := tx.QueryRowContext(ctx, `SELECT address,amount_wei,status,reason,COALESCE(idempotency_key,''),created_at,updated_at,
  retry_count,COALESCE(next_attempt_at,''),token_id,token_symbol,token_type,token_address,token_decimals,
  campaign_id,invitation_code,signed_payout_reservation_version,COALESCE(accounting_at_3675,'')
  FROM requests WHERE id=?`, id).Scan(&address, &amount, &status, &reason, &idempotency, &created, &updated,
		&retries, &nextAttempt, &tokenID, &tokenSymbol, &tokenType, &tokenAddress, &decimals, &campaignID,
		&invitationCode, &reservation, &accountingAt)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal([]any{"claim-control-v1", id, address, amount, status, reason, idempotency, created, updated,
		retries, nextAttempt, tokenID, tokenSymbol, tokenType, tokenAddress, decimals, campaignID, invitationCode, reservation, accountingAt})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}
