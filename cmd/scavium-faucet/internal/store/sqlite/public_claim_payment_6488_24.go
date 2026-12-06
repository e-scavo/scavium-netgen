package sqlite

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// publicPaymentClaimScan6488_24 extends the existing claim scanner with the
// payment evidence from the SAME SQLite statement/snapshot. A separate query
// after reading the claim could combine pre-confirmation and post-confirmation
// states from different snapshots.
type publicPaymentClaimScan6488_24 struct {
	row        claimScanner
	hash       sql.NullString
	hashType   string
	status     sql.NullString
	statusType string
	count      int
}

func (s *publicPaymentClaimScan6488_24) Scan(dest ...any) error {
	return s.row.Scan(append(dest, &s.hash, &s.hashType, &s.status, &s.statusType, &s.count)...)
}

// GetClaimWithPublicPayment is reserved for public claim reporting. Internal
// worker/recovery GetClaim reads remain unchanged. A terminal/on-chain claim
// must have exactly one matching, canonical transaction record before a hash
// can be disclosed as the payout's transaction identity. Never infer a hash
// from the signed journal, an ambiguous 'sending' reservation, or RPC alone.
func (s *Store) GetClaimWithPublicPayment(ctx context.Context, id string) (domain.Claim, error) {
	if s == nil || s.db == nil || ctx == nil || id == "" || id != strings.TrimSpace(id) {
		return domain.Claim{}, errors.New("public claim lookup requires canonical id, store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	row := s.db.QueryRowContext(ctx, `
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
        WHERE r.id = ?
    `, id)
	observed := &publicPaymentClaimScan6488_24{row: row}
	claim, err := scanClaim(observed)
	if err != nil {
		return domain.Claim{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	return observed.verifiedClaim6488_27(claim)
}

// The identical payment gate serves public single-claim and address-history
// readers. Never silently omit a corrupt payout from a public history page.
func (observed *publicPaymentClaimScan6488_24) verifiedClaim6488_27(claim domain.Claim) (domain.Claim, error) {
	id := claim.ID
	if claim.Status != domain.ClaimStatusSent && claim.Status != domain.ClaimStatusConfirmed {
		// Queued, sending, failed and quarantined claims must never gain an
		// apparent payout identity from a stale or unrelated transaction.
		return claim, nil
	}
	if observed.count != 1 || observed.hashType != "text" ||
		observed.statusType != "text" || !observed.hash.Valid || !observed.status.Valid ||
		observed.status.String != string(claim.Status) {
		return domain.Claim{}, fmt.Errorf("public payment evidence inconsistent for claim %q", id)
	}
	encoded := observed.hash.String
	if len(encoded) != 66 || !strings.HasPrefix(encoded, "0x") {
		return domain.Claim{}, fmt.Errorf("public payment hash malformed for claim %q", id)
	}
	decoded, err := hex.DecodeString(encoded[2:])
	if err != nil || len(decoded) != common.HashLength {
		return domain.Claim{}, fmt.Errorf("public payment hash malformed for claim %q", id)
	}
	hash := common.BytesToHash(decoded)
	if hash == (common.Hash{}) || hash.Hex() != encoded {
		return domain.Claim{}, fmt.Errorf("public payment hash noncanonical for claim %q", id)
	}
	claim.Transaction = &domain.Transaction{Hash: hash, Status: claim.Status}
	return claim, nil
}
