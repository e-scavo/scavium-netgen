package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Read cooldown against the approval instant, not mutable/historical claim
// chronology. Historical legacy rows without an approval snapshot fall back
// to the persisted accounting timestamp and finally CreatedAt.
// Iter5684: a LIMIT 1 ordered through SQLite's unixepoch() only validated
// one candidate. SQLite accepts e.g. "2026-11-29 09:00:00" which Go's
// RFC3339Nano parser rejects. An older invalid snapshot could therefore be
// hidden behind a newer valid approval and falsely authorize a payout.
// Validate every approval in the requested address/token scope and choose
// the latest instant using Go's nanosecond-aware time comparison. Do not
// include other tokens in token-scoped decisions. SQLite ASCII NOCASE matches
// legacy lowercase/mixed-checksum EVM addresses to the canonical Hex() form;
// otherwise the same wallet could evade cooldown after an import.
const lastCooldownApprovalQuery5633 = `
    SELECT COALESCE(p.approved_at, r.accounting_at_3675, r.created_at)
    FROM requests r
    LEFT JOIN claim_approval_policy_snapshots_3300 p ON p.claim_id = r.id
    WHERE r.address = ? COLLATE NOCASE AND (? = '' OR r.token_id = ?)`

type cooldownApprovalReader5633 interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func readLastCooldownApproval5633(ctx context.Context, reader cooldownApprovalReader5633, address common.Address, tokenID string) (time.Time, error) {
	if ctx == nil || reader == nil || tokenID != strings.TrimSpace(tokenID) {
		return time.Time{}, errors.New("cooldown approval requires context, reader and canonical token")
	}
	if err := ctx.Err(); err != nil {
		return time.Time{}, err
	}
	rows, err := reader.QueryContext(ctx, lastCooldownApprovalQuery5633, address.Hex(), tokenID, tokenID)
	if err != nil {
		return time.Time{}, err
	}
	defer rows.Close()
	var latest time.Time
	found := false
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return time.Time{}, err
		}
		var raw sql.NullString
		if err := rows.Scan(&raw); err != nil {
			return time.Time{}, err
		}
		if !raw.Valid {
			return time.Time{}, errors.New("invalid persisted claim approval time: NULL")
		}
		approved, err := parseTime(raw.String)
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid persisted claim approval time %q: %w", raw.String, err)
		}
		if approved.IsZero() {
			return time.Time{}, fmt.Errorf("invalid persisted claim approval time %q: zero", raw.String)
		}
		if !found || approved.After(latest) {
			latest = approved
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		return time.Time{}, err
	}
	if err := ctx.Err(); err != nil {
		return time.Time{}, err
	}
	if !found {
		return time.Time{}, ErrNotFound
	}
	return latest, nil
}

// LastCooldownApprovalAt supplies public eligibility with the same authoritative
// approval instant that the durable writer checks under its transaction lock.
// An empty token ID means the legacy unscoped address view.
func (s *Store) LastCooldownApprovalAt(ctx context.Context, address common.Address, tokenID string) (time.Time, error) {
	if s == nil || s.db == nil {
		return time.Time{}, errors.New("cooldown approval store unavailable")
	}
	return readLastCooldownApproval5633(ctx, s.db, address, tokenID)
}
