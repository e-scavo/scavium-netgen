package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// signedPayloadQuery661 is implemented by both *sql.Tx and *sql.DB. The
// watcher passes its read snapshot; terminal transitions pass their write tx.
type signedPayloadQuery661 interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// validateSentSignedPayloads661 checks cryptographic evidence for every sent
// claim, or one claim when claimID is nonempty. Never rebroadcast here.
func validateSentSignedPayloads661(ctx context.Context, q signedPayloadQuery661, claimID string) error {
	query := `SELECT a.claim_id,a.tx_hash,a.signed_tx,a.nonce,a.sender_address,a.chain_id,a.prepared_at,typeof(a.prepared_at),
 typeof(a.claim_id),typeof(a.tx_hash),typeof(a.signed_tx),typeof(a.nonce),
 typeof(a.sender_address),typeof(a.chain_id)
 FROM signed_transaction_attempts a JOIN requests r ON r.id=a.claim_id
 WHERE r.status='sent'`
	args := []any{}
	if claimID != "" {
		// Terminal validation runs after the status update in the same SQL transaction.
		// Restrict to the selected claim, but include its new terminal state;
		// otherwise the WHERE r.status=sent predicate silently skips validation.
		query = strings.Replace(query, "WHERE r.status='sent'", "WHERE r.status IN ('sent','confirmed','failed')", 1)
		query += ` AND a.claim_id=?`
		args = append(args, claimID)
	}
	query += ` ORDER BY a.claim_id`
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("read sent signed evidence: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var a UnresolvedSignedAttempt
		var hash, sender, prepared, preparedType string
		var nonce int64
		var claimType, hashType, signedType, nonceType, senderType, chainType string
		if err := rows.Scan(&a.ClaimID, &hash, &a.Signed, &nonce, &sender, &a.ChainID, &prepared, &preparedType, &claimType, &hashType, &signedType, &nonceType, &senderType, &chainType); err != nil {
			return fmt.Errorf("scan sent signed evidence: %w", err)
		}
		if preparedType != "text" || claimType != "text" || hashType != "text" || signedType != "blob" || nonceType != "integer" || senderType != "text" || chainType != "integer" || a.ClaimID == "" || nonce < 0 || a.ChainID <= 0 || len(a.Signed) == 0 || len(hash) != 66 || !strings.HasPrefix(hash, "0x") || !isHexString(hash[2:]) || !common.IsHexAddress(sender) {
			return fmt.Errorf("sent claim %q has malformed signed payload metadata", a.ClaimID)
		}
		a.Hash = common.HexToHash(hash)
		a.Sender = common.HexToAddress(sender)
		a.Nonce = uint64(nonce)
		if a.Hash == (common.Hash{}) || a.Sender == (common.Address{}) {
			return fmt.Errorf("sent claim %q has empty signed hash or sender", a.ClaimID)
		}
		// Iter1954: terminal/watcher validation must carry the persisted
		// preparation time into the shared cryptographic/chronology guard.
		a.PreparedAt, err = time.Parse(time.RFC3339Nano, prepared)
		if err != nil {
			return fmt.Errorf("sent claim %q has invalid preparation timestamp: %w", a.ClaimID, err)
		}
		if err := validateStoredSignedAttempt(a); err != nil {
			return fmt.Errorf("sent claim %q has invalid signed transaction: %w", a.ClaimID, err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate sent signed evidence: %w", err)
	}
	return nil
}
