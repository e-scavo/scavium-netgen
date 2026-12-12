package sqlite

import (
	"context"
	"errors"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// publicClaimKeyScan6568 extends only the recovery query. Its key identity
// checks share the same snapshot as the existing public payment witness.
type publicClaimKeyScan6568 struct {
	row     claimScanner
	count   int
	storage string
}

func (s *publicClaimKeyScan6568) Scan(dest ...any) error {
	return s.row.Scan(append(dest, &s.count, &s.storage)...)
}

// GetClaimByIdempotencyKeyWithPublicPayment6568 is a read-only recovery query.
// Key resolution, claim status and payment hash share one SQLite statement.
// In particular, a missing key cannot create a new claim, consume proof or
// enqueue a payout. The HTTP/service caller additionally checks the original
// recipient, token, campaign and invitation before disclosing the result.
func (s *Store) GetClaimByIdempotencyKeyWithPublicPayment6568(ctx context.Context, key string) (domain.Claim, error) {
	if s == nil || s.db == nil || ctx == nil || !canonicalClaimKey4603(key, false) {
		return domain.Claim{}, errors.New("public claim result requires canonical key, store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	row := s.db.QueryRowContext(ctx, `
        SELECT r.id,r.address,r.token_id,r.token_symbol,r.token_type,
               r.token_address,r.token_decimals,r.amount_wei,r.status,
               r.reason,r.retry_count,r.next_attempt_at,r.campaign_id,
               r.invitation_code,r.created_at,r.updated_at,
               t.tx_hash,typeof(t.tx_hash),t.status,typeof(t.status),
               (SELECT COUNT(*) FROM transactions WHERE request_id=r.id),
               (SELECT COUNT(*) FROM requests WHERE idempotency_key=?),typeof(r.idempotency_key)
        FROM requests AS r
        LEFT JOIN transactions AS t ON t.id=(
            SELECT id FROM transactions WHERE request_id=r.id ORDER BY id LIMIT 1
        )
        WHERE r.idempotency_key=?`, key, key)
	identity := &publicClaimKeyScan6568{row: row}
	observed := &publicPaymentClaimScan6488_24{row: identity}
	claim, err := scanClaim(observed)
	if err != nil {
		return domain.Claim{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	if identity.count != 1 || identity.storage != "text" {
		return domain.Claim{}, errors.New("public claim result has ambiguous or malformed durable key")
	}
	return observed.verifiedClaim6488_27(claim)
}
