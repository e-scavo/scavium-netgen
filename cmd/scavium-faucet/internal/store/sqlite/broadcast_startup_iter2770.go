package sqlite

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

// HasDurableBroadcastBarrier2770 detects a stranded RPC window before startup
// reconciliation. It deliberately does not interpret absence as authorization
// to resend: the signed journal and reservation inventory remain mandatory.
// Corrupt or duplicate markers fail closed instead of being silently ignored.
func (s *Store) HasDurableBroadcastBarrier2770(ctx context.Context) (bool, error) {
	if s == nil || s.db == nil || ctx == nil {
		return false, errors.New("invalid broadcast startup inspection")
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	// Iter2774: marker count and identity must come from one SQLite read epoch.
	// A concurrent recovery may otherwise replace the row between two SELECTs.
	tx, beginErr := s.db.BeginTx(ctx, nil)
	if beginErr != nil {
		return false, fmt.Errorf("begin startup RPC barrier snapshot: %w", beginErr)
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil {
		return false, fmt.Errorf("inspect startup RPC barrier: %w", err)
	}
	if count > 1 {
		return false, errors.New("multiple durable RPC barriers: manual review required")
	}
	if count == 0 {
		if err := tx.Commit(); err != nil {
			return false, err
		}
		return false, nil
	}
	// Iter2773: a count alone is not a valid crash-recovery marker. Reject
	// malformed identities before the startup path makes external RPC calls.
	var id int64
	var claim, hash, idType, claimType, hashType string
	err := tx.QueryRowContext(ctx, `SELECT id,claim_id,tx_hash,typeof(id),typeof(claim_id),typeof(tx_hash) FROM broadcast_inflight LIMIT 1`).Scan(&id, &claim, &hash, &idType, &claimType, &hashType)
	if err != nil {
		return false, fmt.Errorf("read startup RPC barrier identity: %w", err)
	}
	if id != 1 || idType != "integer" || claimType != "text" || hashType != "text" || claim == "" || strings.TrimSpace(claim) != claim || len(hash) != 66 || !strings.HasPrefix(hash, "0x") || !validHashHex2698(hash[2:]) || common.HexToHash(hash) == (common.Hash{}) || common.HexToHash(hash).Hex() != hash {
		return false, errors.New("corrupt startup RPC barrier identity: manual review required")
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit startup RPC barrier snapshot: %w", err)
	}
	return true, nil
}
