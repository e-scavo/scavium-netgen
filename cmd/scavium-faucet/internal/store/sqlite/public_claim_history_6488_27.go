package sqlite

import (
	"context"
	"errors"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// ListClaimsByAddressPageWithPublicPayments is a public-view-only capability.
// Each page and its transaction evidence are read in ONE SQLite statement so
// the browser cannot observe a confirmed claim without its committed hash.
// Internal address/history readers retain the original behavior.
func (s *Store) ListClaimsByAddressPageWithPublicPayments(ctx context.Context, address common.Address, limit, offset int) ([]domain.Claim, error) {
	if s == nil || s.db == nil || ctx == nil {
		return nil, errors.New("public address history requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.db.QueryContext(ctx, `
        SELECT r.id, r.address, r.token_id, r.token_symbol, r.token_type,
               r.token_address, r.token_decimals, r.amount_wei, r.status,
               r.reason, r.retry_count, r.next_attempt_at, r.campaign_id,
               r.invitation_code, r.created_at, r.updated_at,
               t.tx_hash, typeof(t.tx_hash), t.status, typeof(t.status),
               (SELECT COUNT(*) FROM transactions WHERE request_id = r.id)
        FROM requests AS r
        LEFT JOIN transactions AS t ON t.id = (
            SELECT id FROM transactions WHERE request_id = r.id
            ORDER BY id LIMIT 1
        )
        WHERE r.address = ? COLLATE NOCASE
        ORDER BY unixepoch(substr(r.created_at, 1, 19) || CASE WHEN substr(r.created_at, -1) = 'Z' THEN 'Z' ELSE substr(r.created_at, -6) END) DESC,
                 CASE WHEN instr(r.created_at, '.') = 0 THEN '000000000' ELSE substr(substr(r.created_at, instr(r.created_at, '.') + 1, length(r.created_at) - instr(r.created_at, '.') - CASE WHEN substr(r.created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, r.id DESC
        LIMIT ? OFFSET ?
    `, address.Hex(), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var claims []domain.Claim
	for rows.Next() {
		observed := &publicPaymentClaimScan6488_24{row: rows}
		claim, err := scanClaim(observed)
		if err != nil {
			return nil, err
		}
		claim, err = observed.verifiedClaim6488_27(claim)
		if err != nil {
			return nil, err
		}
		claims = append(claims, claim)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return claims, nil
}
