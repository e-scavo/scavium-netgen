package sqlite

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	"time"
)

var ErrExtraordinaryRevocationConflict = errors.New("extraordinary revocation: durable state or nonce conflict")

// RevokeVerifiedTokenWithApproval5343 is an explicitly invoked SQLite-only
// primitive, NOT exposed by the HTTP router. trustedChainID must be obtained
// from the server's trusted immutable EVM configuration, never the request.
// A separately configured Ed25519 public key is mandatory. The transaction
// checks signed state, consumes the global nonce, disables dependent campaigns,
// writes audit and commits as a unit. The ordinary disable remains prohibited.
func (s *Store) RevokeVerifiedTokenWithApproval5343(ctx context.Context, trustedChainID uint64, independentKey ed25519.PublicKey, approval revocationauthority.Authorization, signature []byte, now time.Time) error {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return err
	}
	// Never accept a caller-supplied historical clock as a way to revive an
	// expired signed approval. The input time is required to match the trusted
	// local wall clock closely; expiration is verified again immediately before
	// commit, after potentially slow SQLite writes and audit triggers.
	clock := time.Now().UTC()
	if now.IsZero() || now.Before(clock.Add(-5*time.Second)) || now.After(clock.Add(5*time.Second)) {
		return revocationauthority.ErrInvalidAuthorization
	}
	if trustedChainID == 0 || approval.ChainID != trustedChainID || !domain.ValidTokenDisableID5082(approval.TokenID) {
		return revocationauthority.ErrInvalidAuthorization
	}
	// Verify the independent approval before touching the database, and verify
	// it again against the actual row in the write transaction below.
	if err := revocationauthority.Verify(independentKey, approval, signature, now); err != nil {
		return err
	}
	digest, err := revocationauthority.Digest(approval)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version, owner string
	var enabled int
	err = tx.QueryRowContext(ctx, `SELECT updated_at,owner_address,enabled FROM faucet_tokens WHERE id=?`, approval.TokenID).Scan(&version, &owner, &enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrExtraordinaryRevocationConflict
	}
	if err != nil {
		// 5476: an unavailable/corrupt SQLite read is not a stale token.
		// Preserve its cause so HTTP returns 503 (retryable infrastructure
		// failure), not 409 (durable state/nonce conflict).
		return fmt.Errorf("load extraordinary revocation token: %w", err)
	}
	if enabled != 1 {
		return ErrExtraordinaryRevocationConflict
	}
	// A verified, approved registration is required. A merely owner-managed
	// campaign cannot opt a token into this extraordinary path. The stable
	// asset identity (contract, type, ticker and decimals) must still agree
	// with the originally verified registration; a stale approval for a
	// different asset must never grant the extraordinary path.
	var approved int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM token_registrations r JOIN faucet_tokens t ON t.id=r.token_id WHERE r.token_id=? AND r.status=? AND r.reason IN (?,?) AND r.owner_address=t.owner_address AND r.token_address=t.token_address AND r.token_type=t.token_type AND r.symbol=t.symbol AND r.decimals=t.decimals AND t.source='wallet_registration'`, approval.TokenID, string(domain.TokenRegistrationApproved), domain.TokenDisableVerifiedOwnerReason, domain.TokenDisableVerifiedRoleReason).Scan(&approved)
	if err != nil {
		return err
	}
	if approved == 0 {
		return ErrExtraordinaryRevocationConflict
	}
	// 5401: a second approved verified registration with a contradictory
	// asset identity must not be hidden by one matching row. This is
	// ambiguous authorization evidence; fail closed rather than choosing an
	// arbitrary registration. Multiple identical verified records remain
	// compatible with historical retry workflows.
	var approvedVerified int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM token_registrations WHERE token_id=? AND status=? AND reason IN (?,?)`, approval.TokenID, string(domain.TokenRegistrationApproved), domain.TokenDisableVerifiedOwnerReason, domain.TokenDisableVerifiedRoleReason).Scan(&approvedVerified); err != nil {
		return err
	}
	if approvedVerified != approved {
		return ErrExtraordinaryRevocationConflict
	}
	// The signed authority is the persisted token owner binding. This is a
	// conservative fail-closed restriction until all other authority models are
	// explicitly supported by a trusted configuration contract.
	if owner == "" {
		return ErrExtraordinaryRevocationConflict
	}
	state := revocationauthority.CurrentState{TokenID: approval.TokenID, ChainID: trustedChainID, Version: version, Authority: owner}
	if err := revocationauthority.VerifyForState(independentKey, approval, signature, now, state); err != nil {
		return err
	}
	// Any reused nonce fails before mutation, including a replay of the exact
	// signed approval. A replay is not reinterpreted as a new successful disable.
	var reused int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_extraordinary_token_revocations WHERE nonce=?`, approval.Nonce).Scan(&reused); err != nil {
		return err
	}
	if reused != 0 {
		return ErrExtraordinaryRevocationConflict
	}
	// Use the canonical disable transition (CAS, monotonic timestamp, campaign
	// cascade and audit) rather than maintaining a second implementation.
	keyFingerprint := sha256.Sum256(independentKey)
	resultVersion, err := s.disableTokenCascadeWithAction5348(ctx, tx, approval.TokenID, approval.Actor, "token_disable_extraordinary", fmt.Sprintf(";approval_sha256=%s;approver_key_sha256=%s;nonce_hex=%s;reason_hex=%s", hex.EncodeToString(digest[:]), hex.EncodeToString(keyFingerprint[:]), hex.EncodeToString([]byte(approval.Nonce)), hex.EncodeToString([]byte(approval.Reason))))
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrTokenDisableChronologyConflict) {
		// 5483/5485: a lost token CAS or corrupt durable chronology is a
		// non-retryable state conflict, not a transient SQLite outage.
		// The entire transaction rolls back without consuming the nonce.
		return ErrExtraordinaryRevocationConflict
	}
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_extraordinary_token_revocations(nonce,approval_digest,approver_key_sha256,token_id,actor,signed_version,result_version,chain_id,created_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		approval.Nonce, hex.EncodeToString(digest[:]), hex.EncodeToString(keyFingerprint[:]), approval.TokenID, approval.Actor, version, resultVersion, fmt.Sprint(trustedChainID), resultVersion)
	if err != nil {
		return fmt.Errorf("consume extraordinary approval: %w", err)
	}
	if err := revocationauthority.VerifyForState(independentKey, approval, signature, time.Now().UTC(), state); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
