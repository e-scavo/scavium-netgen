package sqlite

import (
	"context"
	"database/sql"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// tokenDisableAuthorityEvidence5094 is the single transactional authority
// predicate used by new disables and durable replays. Keeping both paths on
// the same SQL predicate prevents an old receipt from bypassing a newly
// protected registration or owner-managed campaign. Caller owns the tx.
func tokenDisableAuthorityEvidence5094(ctx context.Context, tx *sql.Tx, id string) (bool, error) {
	const query = `SELECT CASE WHEN
 EXISTS (SELECT 1 FROM token_registrations WHERE token_id=? AND status=? AND reason IN (?,?))
 OR EXISTS (SELECT 1 FROM campaigns WHERE token_id=? AND enabled=1 AND owner_address IS NOT NULL AND trim(owner_address)<>'' AND lower(trim(owner_address))<>'0x0000000000000000000000000000000000000000')
 THEN 1 ELSE 0 END`
	var blocked int
	if err := tx.QueryRowContext(ctx, query, id, string(domain.TokenRegistrationApproved), domain.TokenDisableVerifiedOwnerReason, domain.TokenDisableVerifiedRoleReason, id).Scan(&blocked); err != nil {
		return false, err
	}
	return blocked != 0, nil
}
