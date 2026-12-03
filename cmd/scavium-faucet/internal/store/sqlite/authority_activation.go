package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

var ErrVerifiedActivationKeyConflict4330 = errors.New("verified activation key conflicts with prior request")

// ErrVerifiedActivationReplayStale4438 means a previously successful grant was
// revoked. Replaying its receipt cannot reactivate it; use a new key and
// complete a fresh authority verification.
var ErrVerifiedActivationReplayStale4438 = errors.New("verified activation receipt superseded by revocation")

// invalidActivationRPC984 rejects both nil interfaces and interfaces holding a
// nil pointer. Reject before catalog lookups to avoid accessing the database
// for an RPC client that can never provide on-chain authority evidence.
func invalidActivationRPC984(rpc chain.AuthorityReader) bool {
	if rpc == nil {
		return true
	}
	v := reflect.ValueOf(rpc)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return v.IsNil()
	}
	return false
}

// RevalidateAndEnableToken verifies authority against the operator's trusted RPC
// and atomically enables the exact token identity that was verified, with audit.
// The caller must separately enforce administrator authentication and authorization.
func (s *Store) RevalidateAndEnableToken(ctx context.Context, id, actor string, rpc chain.AuthorityReader, chainID int64, confirmations uint64, role common.Hash) error {
	return s.RevalidateAndEnableTokenKey4330(ctx, id, actor, rpc, chainID, confirmations, role, "")
}

func (s *Store) RevalidateAndEnableTokenKey4330(ctx context.Context, id, actor string, rpc chain.AuthorityReader, chainID int64, confirmations uint64, role common.Hash, key string) error {
	// Fail closed before RPC or database access, including typed nil stores.
	if s == nil || s.db == nil {
		return errors.New("authority activation requires sqlite store")
	}
	if ctx == nil {
		return errors.New("authority activation requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	actor = strings.TrimSpace(actor)
	if id == "" || id != strings.TrimSpace(id) {
		return errors.New("invalid token identity")
	}
	if key != "" && !validAdminTokenKey4463(key) {
		return errors.New("invalid verified activation key")
	}
	if id == "" || actor == "" || invalidActivationRPC984(rpc) || chainID <= 0 || confirmations == 0 || confirmations > math.MaxInt64 {
		return errors.New("missing activation inputs")
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil {
		return err
	}
	if token.Address == (common.Address{}) || token.OwnerAddress == (common.Address{}) {
		return errors.New("token has no on-chain identity")
	}
	evidence, err := chain.VerifyERC20Authority(ctx, rpc, chainID, token.Address, token.OwnerAddress, confirmations, role)
	if err != nil {
		return fmt.Errorf("token authority revalidation failed: %w", err)
	}
	if err := validateActivationIdentity1044(evidence, chainID, token.Address, token.OwnerAddress); err != nil {
		return err
	}
	if evidence.Name != token.Name || evidence.Symbol != token.Symbol || int(evidence.Decimals) != token.Decimals {
		return errors.New("on-chain token identity changed")
	}
	if time.Since(evidence.VerifiedAt) > 30*time.Second || time.Until(evidence.VerifiedAt) > 5*time.Second {
		return errors.New("authority evidence expired")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// The evidence must still be fresh when the database write is attempted,
	// not only before waiting for a transaction lock.
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateActivationEvidence(ctx, evidence); err != nil {
		return err
	}
	if key != "" {
		var savedActor, savedTarget, savedTokenSnapshot string
		err := tx.QueryRowContext(ctx, `SELECT actor, target_id, token_snapshot_hash FROM admin_verified_activation_results WHERE kind = ? AND request_key = ?`, "token", key).Scan(&savedActor, &savedTarget, &savedTokenSnapshot)
		if err == nil {
			if savedActor != actor || savedTarget != id {
				return ErrVerifiedActivationKeyConflict4330
			}
			var enabled bool
			if err := tx.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id = ?`, id).Scan(&enabled); err != nil {
				return err
			}
			if !enabled {
				return ErrVerifiedActivationReplayStale4438
			}
			// The catalog read before RPC can be stale. A replay must not
			// certify a token whose payout policy or on-chain identity changed.
			if savedTokenSnapshot == "" || savedTokenSnapshot != tokenActivationSnapshot4361(token) {
				return errors.New("verified activation token changed since receipt")
			}
			if err := validateActivationTokenSnapshot4360(ctx, tx, token); err != nil {
				return err
			}
			// The original RPC check can become stale while waiting for SQLite.
			// Revalidate the canonical block before accepting a durable replay.
			return chain.RecheckAuthorityCanonicalBeforeCommit4963(ctx, rpc, evidence, confirmations)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	activationAt := formatTime(monotonicActivationVersion4500(time.Now().UTC(), token.UpdatedAt))
	res, err := tx.ExecContext(ctx, `UPDATE faucet_tokens SET enabled = 1, updated_at = ? WHERE id = ? AND enabled = 0 AND updated_at = ? AND amount_wei = ? AND daily_budget_wei = ? AND source = ? AND metadata = ? AND token_type = 'erc20' AND lower(token_address) = lower(?) AND lower(owner_address) = lower(?) AND symbol = ? AND name = ? AND decimals = ? AND EXISTS (SELECT 1 FROM token_registrations WHERE token_id = faucet_tokens.id AND status = 'approved' AND reason IN ('verified_owner_onchain','verified_role_onchain') AND lower(owner_address) = lower(?) AND lower(token_address) = lower(?) AND token_type = faucet_tokens.token_type AND symbol = faucet_tokens.symbol AND name = faucet_tokens.name AND decimals = faucet_tokens.decimals AND amount_wei = faucet_tokens.amount_wei AND daily_budget_wei = faucet_tokens.daily_budget_wei) AND NOT EXISTS (SELECT 1 FROM token_registrations conflicting WHERE conflicting.token_id = faucet_tokens.id AND conflicting.status = 'approved' AND (lower(conflicting.owner_address) != lower(faucet_tokens.owner_address) OR lower(conflicting.token_address) != lower(faucet_tokens.token_address) OR conflicting.token_type != faucet_tokens.token_type OR conflicting.symbol != faucet_tokens.symbol OR conflicting.name != faucet_tokens.name OR conflicting.decimals != faucet_tokens.decimals OR conflicting.amount_wei != faucet_tokens.amount_wei OR conflicting.daily_budget_wei != faucet_tokens.daily_budget_wei))`, activationAt, id, formatTime(token.UpdatedAt), bigString(token.AmountWei), bigString(token.DailyBudgetWei), token.Source, token.Metadata, token.Address.Hex(), token.OwnerAddress.Hex(), token.Symbol, token.Name, token.Decimals, token.OwnerAddress.Hex(), token.Address.Hex())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("token changed or is not eligible for verified activation")
	}
	detail := fmt.Sprintf("chain=%d block=%d block_hash=%s contract=%s signer=%s mechanism=%s name=%q symbol=%q decimals=%d verified_at=%s", evidence.ChainID, evidence.Block, evidence.BlockHash.Hex(), evidence.Contract.Hex(), evidence.Signer.Hex(), evidence.Mechanism, evidence.Name, evidence.Symbol, evidence.Decimals, evidence.VerifiedAt.UTC().Format(time.RFC3339Nano))
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "token_enable_authority_revalidated", actor, id, detail, activationAt)
	if err != nil {
		return fmt.Errorf("activation audit: %w", err)
	}
	// The audit insert may block; never commit a now-cancelled or stale grant.
	if err := validateActivationEvidence(ctx, evidence); err != nil {
		return err
	}
	if key != "" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO admin_verified_activation_results (kind, request_key, actor, target_id, created_at, token_snapshot_hash) VALUES (?, ?, ?, ?, ?, ?)`, "token", key, actor, id, activationAt, tokenActivationSnapshot4361(token)); err != nil {
			return fmt.Errorf("verified activation receipt: %w", err)
		}
	}
	// Do not persist a grant against a block reorganized while SQLite was
	// preparing the audit and receipt. The transaction rolls back on failure.
	if err := chain.RecheckAuthorityCanonicalBeforeCommit4963(ctx, rpc, evidence, confirmations); err != nil {
		return fmt.Errorf("authority changed before activation commit: %w", err)
	}
	if err := validateActivationEvidence(ctx, evidence); err != nil {
		return err
	}
	return commitVerifiedActivation4941(conn, tx)
}

// RevalidateAndEnableCampaign independently checks authority before activating
// a campaign. An enabled catalog token is required; activation and audit commit
// together, and identity changes during RPC verification invalidate the write.
func (s *Store) RevalidateAndEnableCampaign(ctx context.Context, campaignID, actor string, rpc chain.AuthorityReader, chainID int64, confirmations uint64, role common.Hash) error {
	return s.RevalidateAndEnableCampaignKey4330(ctx, campaignID, actor, rpc, chainID, confirmations, role, "")
}

func (s *Store) RevalidateAndEnableCampaignKey4330(ctx context.Context, campaignID, actor string, rpc chain.AuthorityReader, chainID int64, confirmations uint64, role common.Hash, key string) error {
	// Fail closed before RPC or database access, including typed nil stores.
	if s == nil || s.db == nil {
		return errors.New("authority activation requires sqlite store")
	}
	if ctx == nil {
		return errors.New("authority activation requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	actor = strings.TrimSpace(actor)
	if campaignID == "" || campaignID != strings.TrimSpace(campaignID) {
		return errors.New("invalid campaign identity")
	}
	if key != "" && !validAdminTokenKey4463(key) {
		return errors.New("invalid verified activation key")
	}
	if campaignID == "" || actor == "" || invalidActivationRPC984(rpc) || chainID <= 0 || confirmations == 0 || confirmations > math.MaxInt64 {
		return errors.New("missing campaign activation inputs")
	}
	campaign, err := s.GetCampaign(ctx, campaignID)
	if err != nil {
		return err
	}
	token, err := s.GetFaucetToken(ctx, campaign.TokenID)
	if err != nil {
		return err
	}
	if campaign.StartsAt != nil && campaign.EndsAt != nil && !campaign.StartsAt.Before(*campaign.EndsAt) {
		return errors.New("invalid campaign schedule")
	}
	if campaign.EndsAt != nil && !time.Now().Before(*campaign.EndsAt) {
		return errors.New("campaign has expired")
	}
	if !token.Enabled || token.Address == (common.Address{}) || token.OwnerAddress == (common.Address{}) {
		return errors.New("token is not eligible for campaign activation")
	}
	// Owner-bound campaigns must never be activated using authority for a
	// different token owner, including after ownership changes in the catalog.
	if campaign.OwnerAddress != (common.Address{}) && campaign.OwnerAddress != token.OwnerAddress {
		return errors.New("campaign owner does not match token authority")
	}
	evidence, err := chain.VerifyERC20Authority(ctx, rpc, chainID, token.Address, token.OwnerAddress, confirmations, role)
	if err != nil {
		return fmt.Errorf("campaign authority revalidation failed: %w", err)
	}
	if err := validateActivationIdentity1044(evidence, chainID, token.Address, token.OwnerAddress); err != nil {
		return err
	}
	if evidence.Name != token.Name || evidence.Symbol != token.Symbol || int(evidence.Decimals) != token.Decimals {
		return errors.New("on-chain token identity changed")
	}
	if time.Since(evidence.VerifiedAt) > 30*time.Second || time.Until(evidence.VerifiedAt) > 5*time.Second {
		return errors.New("authority evidence expired")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// The evidence must still be fresh when the database write is attempted,
	// not only before waiting for a transaction lock.
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateActivationEvidence(ctx, evidence); err != nil {
		return err
	}
	// Iter1407: the authority grant and its audit must identify the same
	// server-side mutation instant inside this atomic transaction.
	if key != "" {
		var savedActor, savedTarget, savedTokenID, savedSnapshot, savedTokenSnapshot string
		err := tx.QueryRowContext(ctx, `SELECT actor, target_id, verified_token_id, campaign_snapshot_hash, token_snapshot_hash FROM admin_verified_activation_results WHERE kind = ? AND request_key = ?`, "campaign", key).Scan(&savedActor, &savedTarget, &savedTokenID, &savedSnapshot, &savedTokenSnapshot)
		if err == nil {
			if savedActor != actor || savedTarget != campaignID || savedTokenID != campaign.TokenID {
				return ErrVerifiedActivationKeyConflict4330
			}
			if savedTokenSnapshot == "" || savedTokenSnapshot != tokenActivationSnapshot4361(token) {
				return errors.New("verified activation token changed since receipt")
			}
			if savedSnapshot == "" || savedSnapshot != campaignActivationSnapshot4358(campaign) {
				return errors.New("verified activation campaign changed since receipt")
			}
			var enabled bool
			var persistedTokenID string
			if err := tx.QueryRowContext(ctx, `SELECT enabled, token_id FROM campaigns WHERE id = ?`, campaignID).Scan(&enabled, &persistedTokenID); err != nil {
				return err
			}
			if !enabled {
				return ErrVerifiedActivationReplayStale4438
			}
			if persistedTokenID != campaign.TokenID {
				return errors.New("verified activation campaign token changed during replay")
			}
			// The pre-RPC campaign snapshot may be stale. Replays must not
			// certify a schedule changed while authority was being checked.
			var scheduleMatches int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE id = ? AND starts_at IS ? AND ends_at IS ? AND name = ? AND scope = ? AND budget_wei = ? AND owner_address = ?`, campaignID, nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), campaign.Name, string(campaign.Scope), bigString(campaign.BudgetWei), tokenAddressHex(campaign.OwnerAddress)).Scan(&scheduleMatches); err != nil {
				return err
			}
			if scheduleMatches != 1 {
				return errors.New("verified activation campaign changed during replay")
			}
			// Replay is not a permanent authorization: check the token state
			// and schedule again within the same SQLite snapshot.
			var tokenEnabled bool
			if err := tx.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id = ?`, campaign.TokenID).Scan(&tokenEnabled); err != nil {
				return err
			}
			if !tokenEnabled {
				return ErrVerifiedActivationReplayStale4438
			}
			if err := validateActivationTokenSnapshot4360(ctx, tx, token); err != nil {
				return err
			}
			if err := validateCampaignActivationSchedule1017(campaign.StartsAt, campaign.EndsAt, time.Now()); err != nil {
				return err
			}
			// The original RPC check can become stale while waiting for SQLite.
			// Revalidate the canonical block before accepting a durable replay.
			return chain.RecheckAuthorityCanonicalBeforeCommit4963(ctx, rpc, evidence, confirmations)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	activationAt := formatTime(monotonicActivationVersion4500(time.Now().UTC(), campaign.UpdatedAt))
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled = 1, updated_at = ? WHERE id = ? AND token_id = ? AND enabled = 0 AND updated_at = ? AND name = ? AND scope = ? AND budget_wei = ? AND owner_address = ? AND (owner_address = '' OR lower(owner_address) = lower(?)) AND starts_at IS ? AND ends_at IS ? AND EXISTS (SELECT 1 FROM faucet_tokens t JOIN token_registrations r ON r.token_id = t.id WHERE t.id = campaigns.token_id AND t.enabled = 1 AND t.updated_at = ? AND t.amount_wei = ? AND t.daily_budget_wei = ? AND t.source = ? AND t.metadata = ? AND t.token_type = 'erc20' AND lower(t.token_address) = lower(?) AND lower(t.owner_address) = lower(?) AND t.symbol = ? AND t.name = ? AND t.decimals = ? AND r.status = 'approved' AND r.reason IN ('verified_owner_onchain','verified_role_onchain') AND lower(r.token_address) = lower(?) AND lower(r.owner_address) = lower(?) AND r.token_type = t.token_type AND r.symbol = t.symbol AND r.name = t.name AND r.decimals = t.decimals AND r.amount_wei = t.amount_wei AND r.daily_budget_wei = t.daily_budget_wei) AND NOT EXISTS (SELECT 1 FROM token_registrations conflicting JOIN faucet_tokens approved_token ON approved_token.id = conflicting.token_id WHERE conflicting.token_id = campaigns.token_id AND conflicting.status = 'approved' AND (lower(conflicting.owner_address) != lower(approved_token.owner_address) OR lower(conflicting.token_address) != lower(approved_token.token_address) OR conflicting.token_type != approved_token.token_type OR conflicting.symbol != approved_token.symbol OR conflicting.name != approved_token.name OR conflicting.decimals != approved_token.decimals OR conflicting.amount_wei != approved_token.amount_wei OR conflicting.daily_budget_wei != approved_token.daily_budget_wei))`, activationAt, campaignID, campaign.TokenID, formatTime(campaign.UpdatedAt), campaign.Name, string(campaign.Scope), bigString(campaign.BudgetWei), tokenAddressHex(campaign.OwnerAddress), token.OwnerAddress.Hex(), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), formatTime(token.UpdatedAt), bigString(token.AmountWei), bigString(token.DailyBudgetWei), token.Source, token.Metadata, token.Address.Hex(), token.OwnerAddress.Hex(), token.Symbol, token.Name, token.Decimals, token.Address.Hex(), token.OwnerAddress.Hex())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("campaign changed or is not eligible for verified activation")
	}
	detail := fmt.Sprintf("token=%s chain=%d block=%d block_hash=%s contract=%s signer=%s mechanism=%s verified_at=%s", token.ID, evidence.ChainID, evidence.Block, evidence.BlockHash.Hex(), evidence.Contract.Hex(), evidence.Signer.Hex(), evidence.Mechanism, evidence.VerifiedAt.UTC().Format(time.RFC3339Nano))
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "campaign_enable_authority_revalidated", actor, campaignID, detail, activationAt)
	if err != nil {
		return fmt.Errorf("campaign activation audit: %w", err)
	}
	// The audit insert may block; never commit a now-cancelled or stale grant.
	if err := validateActivationEvidence(ctx, evidence); err != nil {
		return err
	}
	// Iter1823: SQL julianday() can round valid submillisecond schedules;
	// the preflight and final Go checks enforce the exact schedule.
	// A campaign can expire while SQLite waits on an audit trigger or writer.
	// Recheck the immutable schedule at the commit boundary, not just before RPC.
	if err := validateCampaignActivationSchedule1017(campaign.StartsAt, campaign.EndsAt, time.Now()); err != nil {
		return err
	}
	if key != "" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO admin_verified_activation_results (kind, request_key, actor, target_id, created_at, verified_token_id, campaign_snapshot_hash, token_snapshot_hash) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, "campaign", key, actor, campaignID, activationAt, campaign.TokenID, campaignActivationSnapshot4358(campaign), tokenActivationSnapshot4361(token)); err != nil {
			return fmt.Errorf("verified activation receipt: %w", err)
		}
	}
	// Do not persist a grant against a block reorganized while SQLite was
	// preparing the audit and receipt. The transaction rolls back on failure.
	if err := chain.RecheckAuthorityCanonicalBeforeCommit4963(ctx, rpc, evidence, confirmations); err != nil {
		return fmt.Errorf("authority changed before activation commit: %w", err)
	}
	if err := validateActivationEvidence(ctx, evidence); err != nil {
		return err
	}
	return commitVerifiedActivation4941(conn, tx)
}

// tokenActivationSnapshot4361 binds receipts to the payout policy and
// on-chain identity originally revalidated, not just the current catalog.
func tokenActivationSnapshot4361(token domain.FaucetTokenCatalogEntry) string {
	payload, _ := json.Marshal([]any{token.ID, token.Name, token.Symbol, string(token.Type), token.Address.Hex(), token.OwnerAddress.Hex(), token.Decimals, bigString(token.AmountWei), bigString(token.DailyBudgetWei), token.Source, token.Metadata})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

// validateActivationTokenSnapshot4360 ensures replay uses the same token
// catalog policy that was checked by RPC, even across concurrent writers.
// The activation itself advances updated_at, so replay must compare immutable
// identity and payout policy rather than the pre-activation version.
func validateActivationTokenSnapshot4360(ctx context.Context, tx *sql.Tx, token domain.FaucetTokenCatalogEntry) error {
	var matches int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens WHERE id=? AND enabled=1 AND amount_wei=? AND daily_budget_wei=? AND source=? AND metadata=? AND token_type='erc20' AND lower(token_address)=lower(?) AND lower(owner_address)=lower(?) AND symbol=? AND name=? AND decimals=?`, token.ID, bigString(token.AmountWei), bigString(token.DailyBudgetWei), token.Source, token.Metadata, token.Address.Hex(), token.OwnerAddress.Hex(), token.Symbol, token.Name, token.Decimals).Scan(&matches)
	if err != nil {
		return err
	}
	if matches != 1 {
		return errors.New("verified activation token changed during replay")
	}
	// Iter4928: an immutable activation receipt is not a permanent approval.
	// A later rejection/revocation of the verified registration must invalidate
	// both token and campaign replays even if the catalog still says enabled.
	// Match the original activation's approval and conflicting-approval guards
	// within the same transaction snapshot as the catalog policy comparison.
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens t
		WHERE t.id = ? AND EXISTS (
		 SELECT 1 FROM token_registrations r WHERE r.token_id=t.id
		 AND r.status='approved' AND r.reason IN ('verified_owner_onchain','verified_role_onchain')
		 AND lower(r.owner_address)=lower(t.owner_address)
		 AND lower(r.token_address)=lower(t.token_address)
		 AND r.token_type=t.token_type AND r.symbol=t.symbol AND r.name=t.name
		 AND r.decimals=t.decimals AND r.amount_wei=t.amount_wei
		 AND r.daily_budget_wei=t.daily_budget_wei)
		AND NOT EXISTS (
		 SELECT 1 FROM token_registrations conflicting WHERE conflicting.token_id=t.id
		 AND conflicting.status='approved' AND (
		 lower(conflicting.owner_address)!=lower(t.owner_address)
		 OR lower(conflicting.token_address)!=lower(t.token_address)
		 OR conflicting.token_type!=t.token_type OR conflicting.symbol!=t.symbol
		 OR conflicting.name!=t.name OR conflicting.decimals!=t.decimals
		 OR conflicting.amount_wei!=t.amount_wei
		 OR conflicting.daily_budget_wei!=t.daily_budget_wei))`, token.ID).Scan(&matches)
	if err != nil {
		return err
	}
	if matches != 1 {
		return errors.New("verified activation registration approval changed during replay")
	}
	return nil
}

// campaignActivationSnapshot4358 binds replay to the campaign identity and
// schedule originally authorized. The receipt is immutable across updates.
func campaignActivationSnapshot4358(c domain.Campaign) string {
	payload, _ := json.Marshal([]any{c.ID, c.TokenID, c.Name, string(c.Scope), bigString(c.BudgetWei), tokenAddressHex(c.OwnerAddress), nullableTime(c.StartsAt), nullableTime(c.EndsAt)})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

// validateCampaignActivationSchedule1017 guards the final commit against an
// expiration that occurred during RPC inspection or SQLite audit persistence.
func validateCampaignActivationSchedule1017(start, end *time.Time, now time.Time) error {
	if start != nil && end != nil && !start.Before(*end) {
		return errors.New("invalid campaign schedule before commit")
	}
	if end != nil && !now.Before(*end) {
		return errors.New("campaign expired before commit")
	}
	return nil
}

// validateActivationIdentity1044 binds the trusted-RPC evidence to the exact
// requested chain, contract and signer before any privileged SQLite mutation.
// This is a defense in depth boundary: RPC adapters and future verifier
// implementations must not accidentally authorize a different asset.
func validateActivationIdentity1044(evidence chain.AuthorityEvidence, chainID int64, contract, signer common.Address) error {
	if chainID <= 0 || contract == (common.Address{}) || signer == (common.Address{}) ||
		evidence.ChainID != chainID || evidence.Contract != contract || evidence.Signer != signer ||
		strings.TrimSpace(evidence.Mechanism) == "" {
		return errors.New("authority evidence does not match activation identity")
	}
	return nil
}

// validateActivationEvidence is deliberately called inside the transaction both
// before the state change and after writing the audit. A slow SQLite writer or
// audit trigger must not turn expired on-chain evidence into an enabled grant.
func validateActivationEvidence(ctx context.Context, evidence chain.AuthorityEvidence) error {
	if ctx == nil {
		return errors.New("authority evidence validation requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if evidence.BlockHash == (common.Hash{}) || evidence.Block == 0 || evidence.ChainID <= 0 {
		return errors.New("authority evidence missing canonical block identity")
	}
	age := time.Since(evidence.VerifiedAt)
	if evidence.VerifiedAt.IsZero() || age < -5*time.Second || age > 30*time.Second {
		return errors.New("authority evidence expired before commit")
	}
	return nil
}

// requireAuditWriteContext844 prevents nil-store and nil-context panics in
// privileged mutations. It also rejects cancelled operations before SQL writes.
func (s *Store) requireAuditWriteContext844(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("audit mutation requires sqlite store")
	}
	if ctx == nil {
		return errors.New("audit mutation requires context")
	}
	return ctx.Err()
}

// DisableTokenWithAudit commits the administrative disable and its audit as one
// SQLite transaction. Unlike best-effort rollback, this also works for tokens
// whose re-enablement requires a fresh on-chain authority proof.
func (s *Store) DisableTokenWithAudit(ctx context.Context, id, actor string) error {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return err
	}
	if !domain.ValidTokenDisableID5082(id) {
		return errors.New("invalid token identifier")
	}
	actor = strings.TrimSpace(actor)
	if !validTokenDisableAuditActor5070(actor) {
		return errors.New("missing token disable inputs")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := checkTokenDisableAuthorityIter1(ctx, tx, id); err != nil {
		return err
	}
	// Iter5067: keyed and unkeyed disables share one transactional transition.
	// Receipt persistence remains keyed-only and occurs before the same commit.
	_, err = s.disableTokenCascadeAndAudit5067(ctx, tx, id, actor)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// DisableCampaignWithAudit prevents a failed audit from leaving an unaudited
// campaign state change. Repeated disables do not produce success audit rows.
func (s *Store) DisableCampaignWithAudit(ctx context.Context, id, actor string) error {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return errors.New("invalid campaign identifier")
	}
	actor = strings.TrimSpace(actor)
	if id == "" || actor == "" {
		return errors.New("missing campaign disable inputs")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Iter1404: the mutation and its audit must share one server timestamp.
	now, err := s.monotonicCampaignDisable4507(ctx, tx, id)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled = 0, updated_at = ? WHERE id = ? AND enabled = 1`, now, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "campaign_disable", actor, id, "", now)
	if err != nil {
		return fmt.Errorf("campaign disable audit: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// DisableOwnerCampaignWithAudit enforces campaign ownership at the write,
// preventing a stale owner read from disabling a transferred campaign.
// The mutation and its audit record commit atomically.
func (s *Store) DisableOwnerCampaignWithAudit(ctx context.Context, owner common.Address, id, actor string) error {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return errors.New("invalid owner campaign identifier")
	}
	actor = strings.TrimSpace(actor)
	if actor == "" || owner == (common.Address{}) {
		return ErrNotFound
	}
	tx, ownTx5801, err := s.ownerCampaignTx5801(ctx)
	if err != nil {
		return err
	}
	defer ownerCampaignRollback5801(tx, ownTx5801)
	// Iter5031: owner-authorized disable is risk-reducing. Require the
	// campaign and token to retain the same owner, but do not require
	// the token to remain enabled: disabling an inactive-token campaign
	// must remain possible without permitting updates or creation.
	// Iter4128: disabling must also advance the optimistic version. Otherwise
	// a backwards clock can resurrect a previously issued CAS token after a
	// disable/re-enable cycle. Read under the same write transaction and keep
	// the mutation and audit timestamp identical.
	now := formatTime(time.Now().UTC())
	var currentVersion string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id = ? AND lower(owner_address) = lower(?) AND enabled = 1 AND EXISTS (SELECT 1 FROM faucet_tokens WHERE faucet_tokens.id = campaigns.token_id AND lower(faucet_tokens.owner_address) = lower(?))`, id, owner.Hex(), owner.Hex()).Scan(&currentVersion); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	previous, err := parseTime(currentVersion)
	if err != nil {
		return err
	}
	next, err := parseTime(now)
	if err != nil {
		return err
	}
	if !next.After(previous) {
		now = formatTime(previous.Add(time.Nanosecond))
	}
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled = 0, updated_at = ? WHERE id = ? AND lower(owner_address) = lower(?) AND enabled = 1 AND updated_at = ? AND EXISTS (SELECT 1 FROM faucet_tokens WHERE faucet_tokens.id = campaigns.token_id AND lower(faucet_tokens.owner_address) = lower(?))`, now, id, owner.Hex(), currentVersion, owner.Hex())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "campaign_disable", actor, id, "owner_authorized", now)
	if err != nil {
		return fmt.Errorf("owner campaign disable audit: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return ownerCampaignCommit5801(ctx, tx, ownTx5801)
}

// DisableOwnerCampaignWithAuditKey atomically persists the disable and its
// replay result. The request ledger shares the owner/key namespace with CAS
// updates, so reusing a key for a different operation is a conflict.
func (s *Store) DisableOwnerCampaignWithAuditKey(ctx context.Context, owner common.Address, id, actor, requestKey string) error {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return err
	}
	if id == "" || id != strings.TrimSpace(id) {
		return errors.New("invalid owner campaign identifier")
	}
	actor = strings.TrimSpace(actor)
	if actor == "" || owner == (common.Address{}) {
		return ErrNotFound
	}
	if !validAdminTokenKey4463(requestKey) {
		return errors.New("invalid campaign request key")
	}
	fingerprint, err := json.Marshal([]string{"campaign_disable", owner.Hex(), id, actor})
	if err != nil {
		return err
	}
	digest := sha256.Sum256(fingerprint)
	hash := hex.EncodeToString(digest[:])
	tx, ownTx5801, err := s.ownerCampaignTx5801(ctx)
	if err != nil {
		return err
	}
	defer ownerCampaignRollback5801(tx, ownTx5801)
	var existingHash, result, receiptAt, receiptKind, receiptSeal string
	err = tx.QueryRowContext(ctx, `SELECT request_hash, result_json, created_at, receipt_kind, receipt_sha256 FROM owner_campaign_request_results WHERE owner_address = ? AND request_key = ?`, owner.Hex(), requestKey).Scan(&existingHash, &result, &receiptAt, &receiptKind, &receiptSeal)
	if err == nil {
		var authorized int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns c JOIN faucet_tokens t ON t.id=c.token_id WHERE c.id=? AND lower(c.owner_address)=lower(?) AND lower(t.owner_address)=lower(?)`, id, owner.Hex(), owner.Hex()).Scan(&authorized); err != nil {
			return err
		}
		if authorized != 1 {
			return ErrNotFound
		}
		if existingHash != hash {
			return ErrCampaignRequestKeyConflict
		}
		if !ownerCampaignReceiptValid6040(owner.Hex(), requestKey, hash, result, receiptAt, receiptKind, receiptSeal, "disable") {
			return ErrCampaignDisableReplayStale4431
		}
		// Iter5858: new receipts bind the complete disabled campaign state;
		// legacy receipts retain their historical version-only contract.
		validReceipt, err := ownerCampaignDisableReceiptValid5858(ctx, tx, owner, id, result)
		if err != nil {
			return err
		}
		if !validReceipt {
			return ErrCampaignDisableReplayStale4431
		}
		// A receipt is valid only for the exact disable transition it recorded.
		// Ownership alone is insufficient: reactivation or subsequent editing
		// must not make an old idempotency key appear successful.
		var stateCount int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE id=? AND enabled=0 AND updated_at=?`, id, receiptAt).Scan(&stateCount); err != nil {
			return err
		}
		if stateCount != 1 {
			return ErrCampaignDisableReplayStale4431
		}
		version, parseErr := parseTime(receiptAt)
		if parseErr != nil {
			return ErrCampaignDisableReplayStale4431
		}
		if !ownerCampaignReceiptChronology6040(receiptAt, receiptKind, "disable", version) {
			return ErrCampaignDisableReplayStale4431
		}
		auditCurrent, auditErr := ownerCampaignReceiptAuditCurrent5871(ctx, tx, "campaign_disable", actor, id, receiptAt, version)
		if auditErr != nil {
			return auditErr
		}
		if !auditCurrent {
			return ErrCampaignDisableReplayStale4431
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return ownerCampaignCommit5801(ctx, tx, ownTx5801)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	now := formatTime(time.Now().UTC())
	var previousText string
	err = tx.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=? AND lower(owner_address)=lower(?) AND enabled=1 AND EXISTS (SELECT 1 FROM faucet_tokens WHERE faucet_tokens.id=campaigns.token_id AND lower(faucet_tokens.owner_address)=lower(?))`, id, owner.Hex(), owner.Hex()).Scan(&previousText)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	previous, err := parseTime(previousText)
	if err != nil {
		return err
	}
	next, err := parseTime(now)
	if err != nil {
		return err
	}
	if !next.After(previous) {
		now = formatTime(previous.Add(time.Nanosecond))
	}
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled=0, updated_at=? WHERE id=? AND lower(owner_address)=lower(?) AND enabled=1 AND updated_at=? AND EXISTS (SELECT 1 FROM faucet_tokens WHERE faucet_tokens.id=campaigns.token_id AND lower(faucet_tokens.owner_address)=lower(?))`, now, id, owner.Hex(), previousText, owner.Hex())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "campaign_disable", actor, id, "owner_authorized", now); err != nil {
		return fmt.Errorf("owner campaign disable audit: %w", err)
	}
	// Persist the exact state that was disabled; unversioned legacy writes
	// cannot subsequently revive an obsolete successful replay.
	disableReceipt, err := ownerCampaignDisableReceiptNew5858(ctx, tx, owner, id)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO owner_campaign_request_results (owner_address, request_key, request_hash, result_json, created_at, receipt_kind, receipt_sha256) VALUES (?, ?, ?, ?, ?, ?, ?)`, owner.Hex(), requestKey, hash, disableReceipt, now, "disable", ownerCampaignReceiptSeal6040(owner.Hex(), requestKey, hash, disableReceipt, now, "disable")); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return ownerCampaignCommit5801(ctx, tx, ownTx5801)
}

// validateOwnerCampaignSchedule985 rejects impossible schedules before any
// privileged SQL mutation. Disabled campaigns may retain past schedules for
// historical editing, but a newly enabled campaign must not already be expired.
func validateOwnerCampaignSchedule985(campaign domain.Campaign, now time.Time) error {
	if campaign.StartsAt != nil && campaign.EndsAt != nil && !campaign.StartsAt.Before(*campaign.EndsAt) {
		return errors.New("invalid campaign schedule")
	}
	if campaign.Enabled && campaign.EndsAt != nil && !now.Before(*campaign.EndsAt) {
		return errors.New("cannot enable expired campaign")
	}
	return nil
}

var ErrCampaignVersionConflict = errors.New("campaign version conflict")
var ErrCampaignRequestKeyConflict = errors.New("campaign request key conflict")

// UpdateOwnerCampaignWithAudit binds both campaign ownership and enabled token
// ownership to the SQL write, avoiding authorization TOCTOU races.
func (s *Store) UpdateOwnerCampaignWithAudit(ctx context.Context, owner common.Address, campaign domain.Campaign, actor string) (domain.Campaign, error) {
	return s.updateOwnerCampaignWithAuditVersion(ctx, owner, campaign, actor, "")
}

// UpdateOwnerCampaignWithAuditCAS requires the version read by the client.
func (s *Store) UpdateOwnerCampaignWithAuditCAS(ctx context.Context, owner common.Address, campaign domain.Campaign, actor, expectedUpdatedAt string) (domain.Campaign, error) {
	// Iter4143: check store/context before parsing the client version, so
	// cancelled or invalid direct calls never proceed into persistence.
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return domain.Campaign{}, err
	}
	// Iter4140: direct callers may supply padded RFC3339 timestamps; normalize
	// them without allowing whitespace-only input to become an unguarded write.
	expectedUpdatedAt = strings.TrimSpace(expectedUpdatedAt)
	if expectedUpdatedAt == "" {
		return domain.Campaign{}, errors.New("missing expected campaign version")
	}
	if _, err := parseTime(expectedUpdatedAt); err != nil {
		return domain.Campaign{}, err
	}
	return s.updateOwnerCampaignWithAuditVersion(ctx, owner, campaign, actor, expectedUpdatedAt)
}

// UpdateOwnerCampaignWithAuditCASKey adds durable request-key replay to the CAS
// operation. A committed result is returned after a lost HTTP response without
// executing the mutation or duplicating the audit record.
func (s *Store) UpdateOwnerCampaignWithAuditCASKey(ctx context.Context, owner common.Address, campaign domain.Campaign, actor, expectedUpdatedAt, requestKey string) (domain.Campaign, error) {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return domain.Campaign{}, err
	}
	if !validAdminTokenKey4463(requestKey) {
		return domain.Campaign{}, errors.New("invalid campaign request key")
	}
	expectedUpdatedAt = strings.TrimSpace(expectedUpdatedAt)
	if expectedUpdatedAt == "" {
		return domain.Campaign{}, errors.New("missing expected campaign version")
	}
	if _, err := parseTime(expectedUpdatedAt); err != nil {
		return domain.Campaign{}, err
	}
	return s.updateOwnerCampaignWithAuditVersionKey(ctx, owner, campaign, actor, expectedUpdatedAt, requestKey)
}

func (s *Store) updateOwnerCampaignWithAuditVersion(ctx context.Context, owner common.Address, campaign domain.Campaign, actor, expectedUpdatedAt string) (domain.Campaign, error) {
	return s.updateOwnerCampaignWithAuditVersionKey(ctx, owner, campaign, actor, expectedUpdatedAt, "")
}

func (s *Store) updateOwnerCampaignWithAuditVersionKey(ctx context.Context, owner common.Address, campaign domain.Campaign, actor, expectedUpdatedAt, requestKey string) (domain.Campaign, error) {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return domain.Campaign{}, err
	}
	// Identity must not be silently rewritten: receipts and authorization
	// predicates must refer to the exact requested campaign and token.
	if campaign.ID == "" || campaign.ID != strings.TrimSpace(campaign.ID) || campaign.TokenID == "" || campaign.TokenID != strings.TrimSpace(campaign.TokenID) {
		return domain.Campaign{}, errors.New("invalid owner campaign identifier")
	}
	campaign.Name = strings.TrimSpace(campaign.Name)
	actor = strings.TrimSpace(actor)
	if owner == (common.Address{}) || campaign.ID == "" || campaign.TokenID == "" || actor == "" || campaign.Name == "" || !domain.IsValidCampaignScope(campaign.Scope) {
		return domain.Campaign{}, ErrNotFound
	}
	budget := ""
	if campaign.BudgetWei != nil {
		if campaign.BudgetWei.Sign() < 0 {
			return domain.Campaign{}, errors.New("invalid campaign budget")
		}
		budget = campaign.BudgetWei.String()
	}
	// Iter4141: avoid opening a write transaction after cancellation even when
	// a direct adapter caller bypasses the administrative preflight.
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	// Iter1406: use a single server timestamp for the owner mutation and audit.
	mutationAt := formatTime(time.Now().UTC())
	tx, ownTx5801, err := s.ownerCampaignTx5801(ctx)
	if err != nil {
		return domain.Campaign{}, err
	}
	defer ownerCampaignRollback5801(tx, ownTx5801)
	// Iter4145: request-key fingerprint binds the owner, actor, campaign payload
	// and CAS version. It is checked inside the same transaction as the write.
	var requestHash string
	if requestKey != "" {
		// Exclude server-generated chronology: an identical HTTP retry is
		// reconstructed at a different wall-clock instant.
		stableCampaign := campaign
		stableCampaign.CreatedAt = time.Time{}
		stableCampaign.UpdatedAt = time.Time{}
		// Iter4172: request identity depends on instants, not client timezone.
		// Canonicalize optional schedule bounds just as keyed creation does.
		if stableCampaign.StartsAt != nil {
			instant := stableCampaign.StartsAt.UTC()
			stableCampaign.StartsAt = &instant
		}
		if stableCampaign.EndsAt != nil {
			instant := stableCampaign.EndsAt.UTC()
			stableCampaign.EndsAt = &instant
		}
		stableExpected, err := parseTime(expectedUpdatedAt)
		if err != nil {
			return domain.Campaign{}, err
		}
		fingerprint, err := json.Marshal(struct {
			Owner    string          `json:"owner"`
			Actor    string          `json:"actor"`
			Campaign domain.Campaign `json:"campaign"`
			Expected string          `json:"expected"`
		}{owner.Hex(), actor, stableCampaign, formatTime(stableExpected.UTC())})
		if err != nil {
			return domain.Campaign{}, err
		}
		digest := sha256.Sum256(fingerprint)
		requestHash = hex.EncodeToString(digest[:])
		var existingHash, resultJSON, receiptAt, receiptKind, receiptSeal string
		err = tx.QueryRowContext(ctx, `SELECT request_hash, result_json, created_at, receipt_kind, receipt_sha256 FROM owner_campaign_request_results WHERE owner_address = ? AND request_key = ?`, owner.Hex(), requestKey).Scan(&existingHash, &resultJSON, &receiptAt, &receiptKind, &receiptSeal)
		if err == nil {
			// A replay must not revive authority after campaign/token transfer.
			var authorized int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns c JOIN faucet_tokens t ON t.id = c.token_id WHERE c.id = ? AND lower(c.owner_address) = lower(?) AND lower(t.owner_address) = lower(?)`, campaign.ID, owner.Hex(), owner.Hex()).Scan(&authorized); err != nil {
				return domain.Campaign{}, err
			}
			if authorized != 1 {
				return domain.Campaign{}, ErrNotFound
			}
			if existingHash != requestHash {
				return domain.Campaign{}, ErrCampaignRequestKeyConflict
			}
			if !ownerCampaignReceiptValid6040(owner.Hex(), requestKey, requestHash, resultJSON, receiptAt, receiptKind, receiptSeal, "update") {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			var replay domain.Campaign
			if err := json.Unmarshal([]byte(resultJSON), &replay); err != nil {
				return domain.Campaign{}, err
			}
			// Iter4175: never return a corrupted or cross-campaign replay
			// record even when its request fingerprint still matches.
			if replay.ID != campaign.ID || replay.OwnerAddress != owner || replay.TokenID != campaign.TokenID {
				return domain.Campaign{}, errors.New("invalid persisted campaign update result")
			}
			// Iter6027: a forged receipt and an out-of-band row edit can agree
			// with each other while disagreeing with the request whose hash was
			// stored. Bind the returned business fields to the original request.
			if !ownerCampaignRequestedFieldsCurrent6027(replay, campaign) {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			if !ownerCampaignReceiptChronology6040(receiptAt, receiptKind, "update", replay.UpdatedAt) {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			// Iter5849: a receipt must still match EVERY committed field, even
			// if legacy recovery wrote an unversioned campaign change.
			// Reading inside this transaction also fences token ownership.
			current, err := ownerCampaignReceiptStateCurrent5849(ctx, tx, owner, replay)
			if err != nil {
				return domain.Campaign{}, err
			}
			if !current {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			// A retry cannot claim an audited update that no longer has its
			// original audit entry. Historical no-op receipts remain valid.
			auditCurrent, auditErr := ownerCampaignReceiptAuditCurrent5871(ctx, tx, "campaign_update", actor, campaign.ID, receiptAt, replay.UpdatedAt)
			if auditErr != nil {
				return domain.Campaign{}, auditErr
			}
			if !auditCurrent {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			if err := ctx.Err(); err != nil {
				return domain.Campaign{}, err
			}
			if err := ownerCampaignCommit5801(ctx, tx, ownTx5801); err != nil {
				return domain.Campaign{}, err
			}
			return replay, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return domain.Campaign{}, err
		}
	}
	// Iter4534: reject an invalid requested schedule before consulting the
	// campaign row. Keyed replays are checked above so an already committed
	// update remains recoverable after its schedule expires.
	if err := validateOwnerCampaignSchedule985(campaign, time.Now()); err != nil {
		return domain.Campaign{}, err
	}
	// Iter4110: optimistic version precondition is checked inside the same
	// transaction as the mutation and audit. A stale writer cannot overwrite
	// a newer commit, even if its requested values happen to match.
	if expectedUpdatedAt != "" {
		var actual string
		if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id = ? AND lower(owner_address) = lower(?)`, campaign.ID, owner.Hex()).Scan(&actual); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return domain.Campaign{}, ErrNotFound
			}
			return domain.Campaign{}, err
		}
		// Iter4134: a CAS version is a timestamp, not a byte-for-byte
		// encoding. RFC3339 offsets and fractional precision may differ
		// between clients while denoting the same stored version.
		actualTime, actualErr := parseTime(actual)
		expectedTime, expectedErr := parseTime(expectedUpdatedAt)
		if actualErr != nil {
			return domain.Campaign{}, actualErr
		}
		if expectedErr != nil {
			return domain.Campaign{}, expectedErr
		}
		if !actualTime.Equal(expectedTime) {
			return domain.Campaign{}, ErrCampaignVersionConflict
		}
		// Preserve the exact database representation in the SQL predicate,
		// so a semantically equivalent client encoding does not spuriously
		// fail the guarded write.
		expectedUpdatedAt = actual
	}
	// Iter4124: keep the optimistic version strictly increasing even if the
	// system clock moves backwards or two writes share the same timestamp.
	// The version must never be reused after a successful mutation.
	var currentVersion string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id = ? AND lower(owner_address) = lower(?)`, campaign.ID, owner.Hex()).Scan(&currentVersion); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Campaign{}, ErrNotFound
		}
		return domain.Campaign{}, err
	}
	if previous, err := parseTime(currentVersion); err != nil {
		return domain.Campaign{}, err
	} else if next, parseErr := parseTime(mutationAt); parseErr != nil {
		return domain.Campaign{}, parseErr
	} else if !next.After(previous) {
		mutationAt = formatTime(previous.Add(time.Nanosecond))
	}
	// Iter4104: an identical owner update is a successful replay, not a new
	// business mutation. Verify ownership and both token bindings inside this
	// transaction before returning, so retries cannot bypass authority checks.
	var unchanged int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns c
		WHERE c.id = ? AND lower(c.owner_address) = lower(?)
		AND c.name = ? AND c.token_id = ? AND c.scope = ?
		AND c.budget_wei = ? AND c.enabled = ?
		AND c.starts_at IS ? AND c.ends_at IS ?
		AND EXISTS (SELECT 1 FROM faucet_tokens t WHERE t.id = c.token_id AND t.enabled = 1 AND lower(t.owner_address) = lower(?))
		AND EXISTS (SELECT 1 FROM faucet_tokens t WHERE t.id = ? AND t.enabled = 1 AND lower(t.owner_address) = lower(?))
		AND (? = 0 OR (NOT EXISTS (SELECT 1 FROM token_registrations r WHERE r.token_id = ? AND r.status = 'approved' AND r.reason IN ('verified_owner_onchain', 'verified_role_onchain')) AND NOT EXISTS (SELECT 1 FROM token_registrations r WHERE r.token_id = c.token_id AND r.status = 'approved' AND r.reason IN ('verified_owner_onchain', 'verified_role_onchain'))))`,
		campaign.ID, owner.Hex(), campaign.Name, campaign.TokenID, string(campaign.Scope), budget,
		boolInt(campaign.Enabled), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt),
		owner.Hex(), campaign.TokenID, owner.Hex(), boolInt(campaign.Enabled), campaign.TokenID).Scan(&unchanged)
	if err != nil {
		return domain.Campaign{}, err
	}
	if unchanged == 1 {
		persisted, lookupErr := scanCampaign(tx.QueryRowContext(ctx, `SELECT id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at FROM campaigns WHERE id = ?`, campaign.ID))
		if lookupErr != nil {
			return domain.Campaign{}, lookupErr
		}
		if err := ctx.Err(); err != nil {
			return domain.Campaign{}, err
		}
		if requestKey != "" {
			encoded, err := json.Marshal(persisted)
			if err != nil {
				return domain.Campaign{}, err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO owner_campaign_request_results (owner_address, request_key, request_hash, result_json, created_at, receipt_kind, receipt_sha256) VALUES (?, ?, ?, ?, ?, ?, ?)`, owner.Hex(), requestKey, requestHash, string(encoded), mutationAt, "noop", ownerCampaignReceiptSeal6040(owner.Hex(), requestKey, requestHash, string(encoded), mutationAt, "noop")); err != nil {
				return domain.Campaign{}, err
			}
		}
		if err := ownerCampaignCommit5801(ctx, tx, ownTx5801); err != nil {
			return domain.Campaign{}, err
		}
		return persisted, nil
	}
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET name = ?, token_id = ?, scope = ?, budget_wei = ?, enabled = ?, starts_at = ?, ends_at = ?, updated_at = ?
		WHERE id = ? AND lower(owner_address) = lower(?)
		AND EXISTS (SELECT 1 FROM faucet_tokens WHERE faucet_tokens.id = campaigns.token_id AND faucet_tokens.enabled = 1 AND lower(faucet_tokens.owner_address) = lower(?))
		AND EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 1 AND lower(owner_address) = lower(?))
		-- Iter1822: the schedule is validated at Go nanosecond precision before the write and before commit.
		AND (? = '' OR updated_at = ?)
		AND (? = 0 OR (NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain')) AND NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = campaigns.token_id AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain'))))`,
		campaign.Name, campaign.TokenID, string(campaign.Scope), budget, boolInt(campaign.Enabled), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), mutationAt, campaign.ID, owner.Hex(), owner.Hex(), campaign.TokenID, owner.Hex(), expectedUpdatedAt, expectedUpdatedAt, boolInt(campaign.Enabled), campaign.TokenID)
	if err != nil {
		return domain.Campaign{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.Campaign{}, err
	}
	if n != 1 {
		return domain.Campaign{}, ErrNotFound
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "campaign_update", actor, campaign.ID, "owner_authorized", mutationAt)
	if err != nil {
		return domain.Campaign{}, fmt.Errorf("owner campaign update audit: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	if err := validateOwnerCampaignSchedule985(campaign, time.Now()); err != nil {
		return domain.Campaign{}, err
	}
	persisted, err := scanCampaign(tx.QueryRowContext(ctx, `SELECT id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at FROM campaigns WHERE id = ?`, campaign.ID))
	if err != nil {
		return domain.Campaign{}, err
	}
	if requestKey != "" {
		encoded, err := json.Marshal(persisted)
		if err != nil {
			return domain.Campaign{}, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO owner_campaign_request_results (owner_address, request_key, request_hash, result_json, created_at, receipt_kind, receipt_sha256) VALUES (?, ?, ?, ?, ?, ?, ?)`, owner.Hex(), requestKey, requestHash, string(encoded), mutationAt, "update", ownerCampaignReceiptSeal6040(owner.Hex(), requestKey, requestHash, string(encoded), mutationAt, "update")); err != nil {
			return domain.Campaign{}, err
		}
	}
	if err := ownerCampaignCommit5801(ctx, tx, ownTx5801); err != nil {
		return domain.Campaign{}, err
	}
	return persisted, nil
}

// CreateOwnerCampaignWithAudit binds token ownership to the INSERT itself and
// commits the campaign and its audit record in a single SQLite transaction.
func (s *Store) CreateOwnerCampaignWithAudit(ctx context.Context, owner common.Address, campaign domain.Campaign, actor string) (domain.Campaign, error) {
	return s.createOwnerCampaignWithAuditKey(ctx, owner, campaign, actor, "")
}

// CreateOwnerCampaignWithAuditKey persists creation, audit and replay result
// atomically, allowing recovery after a committed response was lost.
// canonicalCampaignRequestTime4170 treats equivalent timezone representations
// of a schedule as the same idempotent request. A nil bound remains distinct.
func canonicalCampaignRequestTime4170(bound *time.Time) string {
	if bound == nil {
		return ""
	}
	return bound.UTC().Format(time.RFC3339Nano)
}

func (s *Store) CreateOwnerCampaignWithAuditKey(ctx context.Context, owner common.Address, campaign domain.Campaign, actor, requestKey string) (domain.Campaign, error) {
	if !validAdminTokenKey4463(requestKey) {
		return domain.Campaign{}, errors.New("invalid campaign request key")
	}
	return s.createOwnerCampaignWithAuditKey(ctx, owner, campaign, actor, requestKey)
}

func (s *Store) createOwnerCampaignWithAuditKey(ctx context.Context, owner common.Address, campaign domain.Campaign, actor, requestKey string) (domain.Campaign, error) {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return domain.Campaign{}, err
	}
	if campaign.ID == "" || campaign.ID != strings.TrimSpace(campaign.ID) || campaign.TokenID == "" || campaign.TokenID != strings.TrimSpace(campaign.TokenID) {
		return domain.Campaign{}, errors.New("invalid owner campaign identifier")
	}
	campaign.Name = strings.TrimSpace(campaign.Name)
	actor = strings.TrimSpace(actor)
	if owner == (common.Address{}) || campaign.ID == "" || campaign.Name == "" || campaign.TokenID == "" || actor == "" || !domain.IsValidCampaignScope(campaign.Scope) {
		return domain.Campaign{}, domain.ErrNotFound
	}
	budget := ""
	if campaign.BudgetWei != nil {
		if campaign.BudgetWei.Sign() < 0 {
			return domain.Campaign{}, errors.New("invalid campaign budget")
		}
		budget = campaign.BudgetWei.String()
	}
	// Hash the canonical requested fields, never server-generated timestamps.
	var requestHash string
	if requestKey != "" {
		fingerprint, err := json.Marshal([]string{"campaign_create", owner.Hex(), campaign.ID, campaign.Name, campaign.TokenID, string(campaign.Scope), budget, fmt.Sprint(campaign.Enabled), canonicalCampaignRequestTime4170(campaign.StartsAt), canonicalCampaignRequestTime4170(campaign.EndsAt), actor})
		if err != nil {
			return domain.Campaign{}, err
		}
		digest := sha256.Sum256(fingerprint)
		requestHash = hex.EncodeToString(digest[:])
	}
	// Iter1400: owner-facing creation must never trust caller-supplied audit
	// chronology. Persist server timestamps so a request cannot backdate or
	// future-date a campaign to defeat historical ownership investigations.
	// Update paths preserve the existing created_at in SQLite.
	now := time.Now().UTC()
	campaign.CreatedAt = now
	campaign.UpdatedAt = now
	campaign.OwnerAddress = owner
	tx, ownTx5801, err := s.ownerCampaignTx5801(ctx)
	if err != nil {
		return domain.Campaign{}, err
	}
	defer ownerCampaignRollback5801(tx, ownTx5801)
	if requestKey != "" {
		var oldHash, resultJSON, receiptAt, receiptKind, receiptSeal string
		err := tx.QueryRowContext(ctx, `SELECT request_hash, result_json, created_at, receipt_kind, receipt_sha256 FROM owner_campaign_request_results WHERE owner_address=? AND request_key=?`, owner.Hex(), requestKey).Scan(&oldHash, &resultJSON, &receiptAt, &receiptKind, &receiptSeal)
		if err == nil {
			// Re-check present ownership before revealing a historical result.
			var authorized int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns c JOIN faucet_tokens t ON t.id=c.token_id WHERE c.id=? AND lower(c.owner_address)=lower(?) AND lower(t.owner_address)=lower(?)`, campaign.ID, owner.Hex(), owner.Hex()).Scan(&authorized); err != nil {
				return domain.Campaign{}, err
			}
			if authorized != 1 {
				return domain.Campaign{}, ErrNotFound
			}
			if oldHash != requestHash {
				return domain.Campaign{}, ErrCampaignRequestKeyConflict
			}
			if !ownerCampaignReceiptValid6040(owner.Hex(), requestKey, requestHash, resultJSON, receiptAt, receiptKind, receiptSeal, "create") {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			var persisted domain.Campaign
			if err := json.Unmarshal([]byte(resultJSON), &persisted); err != nil {
				return domain.Campaign{}, err
			}
			// Iter4175: a damaged replay ledger must never disclose a
			// result belonging to another campaign or owner.
			if persisted.ID != campaign.ID || persisted.OwnerAddress != owner || persisted.TokenID != campaign.TokenID {
				return domain.Campaign{}, errors.New("invalid persisted campaign create result")
			}
			// Iter6027: comparing a replay only to its matching SQLite row
			// does not prove that the row still represents the original request.
			if !ownerCampaignRequestedFieldsCurrent6027(persisted, campaign) {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			// Iter6029: keyed creation always wrote created_at and updated_at
			// at the same server instant. A re-written campaign and matching
			// receipt JSON must not backdate the creation while keeping the
			// original audit/version unchanged. Preserve equivalent timezones.
			if !persisted.CreatedAt.Equal(persisted.UpdatedAt) {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			if !ownerCampaignReceiptChronology6040(receiptAt, receiptKind, "create", persisted.UpdatedAt) {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			// Iter5849: check the whole committed result, not only the version
			// and enabled bit: unversioned legacy writes can change other
			// fields without making updated_at disagree with this receipt.
			current, err := ownerCampaignReceiptStateCurrent5849(ctx, tx, owner, persisted)
			if err != nil {
				return domain.Campaign{}, err
			}
			if !current {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			auditCurrent, auditErr := ownerCampaignReceiptAuditCurrent5871(ctx, tx, "campaign_create", actor, campaign.ID, receiptAt, persisted.UpdatedAt)
			if auditErr != nil {
				return domain.Campaign{}, auditErr
			}
			if !auditCurrent {
				return domain.Campaign{}, ErrCampaignVersionConflict
			}
			if err := ctx.Err(); err != nil {
				return domain.Campaign{}, err
			}
			return persisted, ownerCampaignCommit5801(ctx, tx, ownTx5801)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return domain.Campaign{}, err
		}
	}
	// A committed keyed create must remain replayable after its schedule expires.
	// Validate the schedule only when performing a fresh insertion.
	if err := validateOwnerCampaignSchedule985(campaign, time.Now()); err != nil {
		return domain.Campaign{}, err
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO campaigns (id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
		WHERE EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 1 AND lower(owner_address) = lower(?))
		-- Iter1822: the schedule is validated at Go nanosecond precision before the write and before commit.
		AND (? = 0 OR NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain')))`,
		campaign.ID, campaign.Name, campaign.TokenID, string(campaign.Scope), budget, boolInt(campaign.Enabled), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), owner.Hex(), formatTime(campaign.CreatedAt), formatTime(campaign.UpdatedAt), campaign.TokenID, owner.Hex(), boolInt(campaign.Enabled), campaign.TokenID)
	if err != nil {
		return domain.Campaign{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.Campaign{}, err
	}
	if n != 1 {
		return domain.Campaign{}, domain.ErrNotFound
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "campaign_create", actor, campaign.ID, "owner_authorized", formatTime(now))
	if err != nil {
		return domain.Campaign{}, fmt.Errorf("owner campaign create audit: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	if err := validateOwnerCampaignSchedule985(campaign, time.Now()); err != nil {
		return domain.Campaign{}, err
	}
	persisted, err := scanCampaign(tx.QueryRowContext(ctx, `SELECT id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at FROM campaigns WHERE id = ?`, campaign.ID))
	if err != nil {
		return domain.Campaign{}, err
	}
	if requestKey != "" {
		encoded, err := json.Marshal(persisted)
		if err != nil {
			return domain.Campaign{}, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO owner_campaign_request_results (owner_address, request_key, request_hash, result_json, created_at, receipt_kind, receipt_sha256) VALUES (?, ?, ?, ?, ?, ?, ?)`, owner.Hex(), requestKey, requestHash, string(encoded), formatTime(now), "create", ownerCampaignReceiptSeal6040(owner.Hex(), requestKey, requestHash, string(encoded), formatTime(now), "create")); err != nil {
			return domain.Campaign{}, err
		}
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	if err := ownerCampaignCommit5801(ctx, tx, ownTx5801); err != nil {
		return domain.Campaign{}, err
	}
	return persisted, nil
}

// CreateInvitationCodeWithAudit commits the invitation and audit together.
func (s *Store) CreateInvitationCodeWithAudit(ctx context.Context, code domain.InvitationCode, actor string) (domain.InvitationCode, error) {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return domain.InvitationCode{}, err
	}
	code.Code, code.CampaignID, actor = strings.TrimSpace(code.Code), strings.TrimSpace(code.CampaignID), strings.TrimSpace(actor)
	if code.Code == "" || code.CampaignID == "" || actor == "" || code.MaxUses < 0 || code.Uses < 0 || (code.MaxUses > 0 && code.Uses > code.MaxUses) {
		return domain.InvitationCode{}, errors.New("invalid invitation inputs")
	}
	// Iter1401: invitation creation is an audited privileged operation.
	// Do not accept client-supplied historical or future creation timestamps.
	now := time.Now().UTC()
	code.CreatedAt = now
	code.UpdatedAt = now
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.InvitationCode{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO invitation_codes (code, campaign_id, max_uses, uses, enabled, created_at, updated_at) SELECT ?, ?, ?, ?, ?, ?, ? WHERE EXISTS (SELECT 1 FROM campaigns WHERE id = ?)`, code.Code, code.CampaignID, code.MaxUses, code.Uses, boolInt(code.Enabled), formatTime(code.CreatedAt), formatTime(code.UpdatedAt), code.CampaignID)
	if err != nil {
		return domain.InvitationCode{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.InvitationCode{}, err
	}
	if n != 1 {
		return domain.InvitationCode{}, ErrNotFound
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "invitation_create", actor, code.Code, code.CampaignID, formatTime(now))
	if err != nil {
		return domain.InvitationCode{}, err
	}
	persisted, err := scanInvitationCode(tx.QueryRowContext(ctx, `SELECT code, campaign_id, max_uses, uses, enabled, created_at, updated_at FROM invitation_codes WHERE code = ?`, code.Code))
	if err != nil {
		return domain.InvitationCode{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.InvitationCode{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.InvitationCode{}, err
	}
	return persisted, nil
}

// AddCampaignAllowlistEntryWithAudit records an audit only for a newly inserted entry.
// Existing entries are idempotent and are never removed as an audit compensation.
func (s *Store) AddCampaignAllowlistEntryWithAudit(ctx context.Context, entry domain.CampaignAllowlistEntry, actor string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}

	entry.CampaignID, entry.Note, actor = strings.TrimSpace(entry.CampaignID), strings.TrimSpace(entry.Note), strings.TrimSpace(actor)
	if entry.CampaignID == "" || entry.Address == (common.Address{}) || actor == "" {
		return errors.New("invalid allowlist inputs")
	}
	// Iter1403: audited allowlist creation is server-timestamped even when
	// callers supply a nonzero time; client chronology must not be trusted.
	entry.CreatedAt = time.Now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO campaign_allowlist (campaign_id, address, note, created_at) SELECT ?, ?, ?, ? WHERE EXISTS (SELECT 1 FROM campaigns WHERE id = ?)`, entry.CampaignID, entry.Address.Hex(), entry.Note, formatTime(entry.CreatedAt), entry.CampaignID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 1 {
		_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "campaign_allowlist_add", actor, entry.CampaignID, "", formatTime(entry.CreatedAt))
		if err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// AdminBlocklistAddWithAudit changes a blocklist entry and appends its audit
// record in one transaction, so audit failures cannot leave unaudited changes.
func (s *Store) AdminBlocklistAddWithAudit(ctx context.Context, keyType abuse.KeyType, value, reason, actor string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return errors.New("administrative audit write requires actor")
	}

	if !abuse.ValidKeyType(keyType) {
		return errors.New("invalid blocklist key type")
	}
	canonical := abuse.CanonicalizeBlocklistValue(keyType, value)
	if canonical == "" {
		return errors.New("empty blocklist value")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := formatTime(time.Now().UTC())
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_blocklist (key_type, key_value, reason, blocked_at)
		VALUES (?, ?, ?, ?) ON CONFLICT(key_type, key_value)
		DO UPDATE SET reason = excluded.reason, blocked_at = excluded.blocked_at`, string(keyType), canonical, strings.TrimSpace(reason), now)
	if err != nil {
		return fmt.Errorf("add admin blocklist entry: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "blocklist_add", actor, "blocklist", string(keyType), now)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// AdminBlocklistRemoveWithAudit preserves the existing no-op removal semantics
// while committing the removal and its audit record together.
func (s *Store) AdminBlocklistRemoveWithAudit(ctx context.Context, keyType abuse.KeyType, value, actor string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return errors.New("administrative audit write requires actor")
	}

	if !abuse.ValidKeyType(keyType) {
		return errors.New("invalid blocklist key type")
	}
	canonical := abuse.CanonicalizeBlocklistValue(keyType, value)
	if canonical == "" {
		return errors.New("empty blocklist value")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `DELETE FROM admin_blocklist WHERE key_type = ? AND key_value = ?`, string(keyType), canonical)
	if err != nil {
		return fmt.Errorf("remove admin blocklist entry: %w", err)
	}
	if err := removeBlocklistLegacyIPAliases5895(ctx, tx, keyType, canonical); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "blocklist_remove", actor, "blocklist", string(keyType), formatTime(time.Now().UTC()))
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// SetRuntimePolicyWithAudit commits the policy replacement and its audit together.
func (s *Store) SetRuntimePolicyWithAudit(ctx context.Context, policy domain.RuntimePolicy, actor string, summarize func(domain.RuntimePolicy) string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return errors.New("administrative audit write requires actor")
	}
	if summarize == nil {
		return errors.New("missing runtime policy audit formatter")
	}

	if err := validateRuntimePolicyForPersistence(policy); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	before, err := readRuntimePolicy(ctx, tx)
	if err != nil {
		return err
	}
	detail := summarize(before)
	if err := replaceRuntimePolicyTx(ctx, tx, policy); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "set_runtime_policy", actor, "policy", detail, formatTime(time.Now().UTC()))
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// ClearRuntimePolicyWithAudit commits the deletion and audit together.
func (s *Store) ClearRuntimePolicyWithAudit(ctx context.Context, actor string, summarize func(domain.RuntimePolicy) string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return errors.New("administrative audit write requires actor")
	}
	if summarize == nil {
		return errors.New("missing runtime policy audit formatter")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	before, err := readRuntimePolicy(ctx, tx)
	if err != nil {
		return err
	}
	detail := summarize(before)
	if _, err := tx.ExecContext(ctx, `DELETE FROM runtime_policy`); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "clear_runtime_policy", actor, "policy", detail, formatTime(time.Now().UTC()))
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// AdminRetryClaimWithAudit makes the eligible state transition and audit indivisible.
func (s *Store) AdminRetryClaimWithAudit(ctx context.Context, id, actor string) (bool, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return false, err
	}
	actor = strings.TrimSpace(actor)
	if id == "" || id != strings.TrimSpace(id) || actor == "" {
		return false, errors.New("administrative audit write requires actor")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback() //nolint:errcheck
	// Iter1048: audit and queue transition must be serialized with the
	// reconciliation lease in the same database transaction.
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return false, fmt.Errorf("audited administrative claim transition blocked: %w", err)
	}
	// Iter1409-1410: one server timestamp binds the claim transition to its audit.
	now := formatTime(time.Now().UTC())
	result, err := tx.ExecContext(ctx, `UPDATE requests SET status = ?, reason = '', next_attempt_at = NULL, updated_at = ? WHERE id = ? AND (status = ? OR (status = ? AND COALESCE(TRIM(reason), '') != ?)) AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id = requests.id) AND NOT EXISTS (SELECT 1 FROM transactions WHERE request_id = requests.id)`, string(domain.ClaimStatusQueued), now, id, string(domain.ClaimStatusFailed), string(domain.ClaimStatusRejected), "cancelled by admin")
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 0 {
		return false, nil
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "retry_claim", actor, id, "", now)
	if err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// AdminCancelClaimWithAudit prevents a cancellation without a matching audit record.
func (s *Store) AdminCancelClaimWithAudit(ctx context.Context, id, actor string) (bool, error) {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return false, err
	}
	actor = strings.TrimSpace(actor)
	if id == "" || id != strings.TrimSpace(id) || actor == "" {
		return false, errors.New("administrative audit write requires actor")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback() //nolint:errcheck
	// Iter1048: audit and queue transition must be serialized with the
	// reconciliation lease in the same database transaction.
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return false, fmt.Errorf("audited administrative claim transition blocked: %w", err)
	}
	// Iter1409-1410: one server timestamp binds the claim transition to its audit.
	now := formatTime(time.Now().UTC())
	result, err := tx.ExecContext(ctx, `UPDATE requests SET status = ?, reason = ?, next_attempt_at = NULL, updated_at = ? WHERE id = ? AND status IN (?, ?, ?, ?, ?) AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id = requests.id) AND NOT EXISTS (SELECT 1 FROM transactions WHERE request_id = requests.id)`, string(domain.ClaimStatusRejected), "cancelled by admin", now, id, string(domain.ClaimStatusReceived), string(domain.ClaimStatusValidated), string(domain.ClaimStatusQueued), string(domain.ClaimStatusFailed), string(domain.ClaimStatusPaused))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 0 {
		return false, nil
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "cancel_claim", actor, id, "", now)
	if err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// validateAuditWriteBoundary845 rejects invalid privileged write infrastructure
// before any SQL or audit side effects. A nil receiver is intentionally safe.
func (s *Store) validateAuditWriteBoundary845(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("administrative audit write requires sqlite store")
	}
	if ctx == nil {
		return errors.New("administrative audit write requires context")
	}
	return ctx.Err()
}

// commitVerifiedActivation4941 pins the SQLite connection until a failed
// deferred COMMIT has been cleaned up. A DB-level ROLLBACK could run on a
// different pooled connection and must never be used for this purpose.
func commitVerifiedActivation4941(conn *sql.Conn, tx *sql.Tx) error {
	if err := tx.Commit(); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, rollbackErr := conn.ExecContext(cleanupCtx, "ROLLBACK"); rollbackErr != nil {
			// A failed COMMIT can leave SQLite's underlying transaction open.
			// If cleanup also fails, this connection must never be reused by
			// another claim or administrative mutation. Raw's ErrBadConn marks
			// the pinned driver connection for removal from database/sql's pool.
			// This is conservative even when SQLite already auto-rolled back.
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			return fmt.Errorf("verified activation commit failed: %w; rollback outcome: %v (connection discarded)", err, rollbackErr)
		}
		return fmt.Errorf("verified activation commit failed (rolled back): %w", err)
	}
	return nil
}
