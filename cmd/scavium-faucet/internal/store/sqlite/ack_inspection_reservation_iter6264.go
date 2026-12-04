package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/ethereum/go-ethereum/core/types"
)

// verifyAckReservedPayout6264 reapplies the *versioned* economic contract
// when inspecting an already prepared signed payout. A correctly signed RLP
// can still be inconsistent with a subsequently modified claim reservation.
// Version 0 is intentionally not promoted to version 1: historic claims did
// not have the same economics contract, and cannot be retroactively attested.
func verifyAckReservedPayout6264(ctx context.Context, tx *sql.Tx, claimID string) error {
	var version int64
	var versionType, recipientType, amountType, tokenTypeType, contractType string
	var recipient, amount, tokenType, contract string
	err := tx.QueryRowContext(ctx, `SELECT signed_payout_reservation_version,typeof(signed_payout_reservation_version),
  address,typeof(address),amount_wei,typeof(amount_wei),token_type,typeof(token_type),
  token_address,typeof(token_address) FROM requests WHERE id=?`, claimID).
		Scan(&version, &versionType, &recipient, &recipientType, &amount, &amountType, &tokenType, &tokenTypeType, &contract, &contractType)
	if err != nil {
		return fmt.Errorf("read durable ACK signed reservation: %w", err)
	}
	if versionType != "integer" || (version != 0 && version != 1) {
		return fmt.Errorf("unsupported durable ACK signed reservation version")
	}
	if version == 1 && (recipientType != "text" || amountType != "text" || tokenTypeType != "text" || contractType != "text") {
		// Iter6275: an empty token type was permitted by historical v1
		// write paths, but only when physically stored as TEXT. Scanning
		// BLOB bytes into Go strings must not bypass the economic check.
		return fmt.Errorf("versioned durable ACK reservation has incompatible SQLite types")
	}
	if version == 0 || (version == 1 && tokenType == "") {
		// Compatibility: early CreateClaim callers persisted version 1 with
		// empty token_type, and legacy/manual signed journals were ACKed from
		// those rows before the strict Prepare contract existed. The reader
		// cannot retroactively derive a native/ERC20 economic binding here.
		return nil
	}
	var raw []byte
	if err = tx.QueryRowContext(ctx, `SELECT signed_tx FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&raw); err != nil {
		return fmt.Errorf("read versioned signed payload: %w", err)
	}
	var signed types.Transaction
	if err = signed.UnmarshalBinary(raw); err != nil {
		return fmt.Errorf("decode versioned durable ACK: %w", err)
	}
	if err = validateReservedSignedPayout2580(&signed, tokenType, recipient, amount, contract); err != nil {
		return fmt.Errorf("durable ACK contradicts versioned reservation: %w", err)
	}
	return nil
}
