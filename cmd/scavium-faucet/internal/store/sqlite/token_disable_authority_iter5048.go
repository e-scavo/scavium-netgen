package sqlite

import (
	"context"
	"database/sql"
	"errors"
)

// ErrTokenDisableAuthorityConflict is a state/authority refusal, not a missing token.
// A normal administrative disable cannot revoke an on-chain verified approval or
// silently disable an active owner-managed campaign. The check runs inside the
// same write transaction as the mutation, preventing a concurrent approval or
// campaign activation from slipping between authorization and commit.
var ErrTokenDisableAuthorityConflict = errors.New("token disable authority conflict")

func checkTokenDisableAuthorityIter1(ctx context.Context, tx *sql.Tx, id string) error {
	// Iter5049: match fallback precedence: a token already disabled (or absent)
	// is not a new revocation, even if its verified registration survives.
	// Check inside the same transaction so the following mutation cannot
	// observe a different authorization state.
	var enabled int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM faucet_tokens WHERE id=? AND enabled=1`, id).Scan(&enabled); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	blocked, err := tokenDisableAuthorityEvidence5094(ctx, tx, id)
	if err != nil {
		return err
	}
	if blocked {
		return ErrTokenDisableAuthorityConflict
	}
	return nil
}
