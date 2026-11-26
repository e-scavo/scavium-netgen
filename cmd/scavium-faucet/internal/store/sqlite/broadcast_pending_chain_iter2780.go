package sqlite

import (
	"context"
	"errors"
	"fmt"
)

// VerifyUnresolvedSignedJournalNetwork2780 rejects mixed-chain or corrupt
// unresolved journals before the application queries an external RPC node.
// It is read-only: failures never resolve, delete or rebroadcast attempts.
func (s *Store) VerifyUnresolvedSignedJournalNetwork2780(ctx context.Context, expected int64) error {
	if s == nil || s.db == nil || ctx == nil || expected <= 0 {
		return errors.New("invalid signed journal network inspection")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT chain_id,typeof(chain_id) FROM signed_transaction_attempts WHERE resolved_at IS NULL`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var chain int64
		var kind string
		if err = rows.Scan(&chain, &kind); err != nil {
			rows.Close()
			return fmt.Errorf("read unresolved signed journal chain: %w", err)
		}
		if kind != "integer" || chain != expected {
			rows.Close()
			return errors.New("unresolved signed journal network does not match configured network")
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	return tx.Commit()
}
