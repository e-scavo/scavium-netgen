package sqlite

import (
	"context"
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
	id, actor = strings.TrimSpace(id), strings.TrimSpace(actor)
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
	tx, err := s.db.BeginTx(ctx, nil)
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
	activationAt := formatTime(time.Now().UTC())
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
	return tx.Commit()
}

// RevalidateAndEnableCampaign independently checks authority before activating
// a campaign. An enabled catalog token is required; activation and audit commit
// together, and identity changes during RPC verification invalidate the write.
func (s *Store) RevalidateAndEnableCampaign(ctx context.Context, campaignID, actor string, rpc chain.AuthorityReader, chainID int64, confirmations uint64, role common.Hash) error {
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
	campaignID, actor = strings.TrimSpace(campaignID), strings.TrimSpace(actor)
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
	tx, err := s.db.BeginTx(ctx, nil)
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
	activationAt := formatTime(time.Now().UTC())
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled = 1, updated_at = ? WHERE id = ? AND token_id = ? AND enabled = 0 AND updated_at = ? AND name = ? AND scope = ? AND budget_wei = ? AND owner_address = ? AND (owner_address = '' OR lower(owner_address) = lower(?)) AND starts_at IS ? AND ends_at IS ? AND (ends_at IS NULL OR julianday(ends_at) > julianday(?)) AND (starts_at IS NULL OR ends_at IS NULL OR julianday(starts_at) < julianday(ends_at)) AND EXISTS (SELECT 1 FROM faucet_tokens t JOIN token_registrations r ON r.token_id = t.id WHERE t.id = campaigns.token_id AND t.enabled = 1 AND t.updated_at = ? AND t.amount_wei = ? AND t.daily_budget_wei = ? AND t.source = ? AND t.metadata = ? AND t.token_type = 'erc20' AND lower(t.token_address) = lower(?) AND lower(t.owner_address) = lower(?) AND t.symbol = ? AND t.name = ? AND t.decimals = ? AND r.status = 'approved' AND r.reason IN ('verified_owner_onchain','verified_role_onchain') AND lower(r.token_address) = lower(?) AND lower(r.owner_address) = lower(?) AND r.token_type = t.token_type AND r.symbol = t.symbol AND r.name = t.name AND r.decimals = t.decimals AND r.amount_wei = t.amount_wei AND r.daily_budget_wei = t.daily_budget_wei) AND NOT EXISTS (SELECT 1 FROM token_registrations conflicting JOIN faucet_tokens approved_token ON approved_token.id = conflicting.token_id WHERE conflicting.token_id = campaigns.token_id AND conflicting.status = 'approved' AND (lower(conflicting.owner_address) != lower(approved_token.owner_address) OR lower(conflicting.token_address) != lower(approved_token.token_address) OR conflicting.token_type != approved_token.token_type OR conflicting.symbol != approved_token.symbol OR conflicting.name != approved_token.name OR conflicting.decimals != approved_token.decimals OR conflicting.amount_wei != approved_token.amount_wei OR conflicting.daily_budget_wei != approved_token.daily_budget_wei))`, activationAt, campaignID, campaign.TokenID, formatTime(campaign.UpdatedAt), campaign.Name, string(campaign.Scope), bigString(campaign.BudgetWei), tokenAddressHex(campaign.OwnerAddress), token.OwnerAddress.Hex(), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), formatTime(time.Now().UTC()), formatTime(token.UpdatedAt), bigString(token.AmountWei), bigString(token.DailyBudgetWei), token.Source, token.Metadata, token.Address.Hex(), token.OwnerAddress.Hex(), token.Symbol, token.Name, token.Decimals, token.Address.Hex(), token.OwnerAddress.Hex())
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
	// A campaign can expire while SQLite waits on an audit trigger or writer.
	// Recheck the immutable schedule at the commit boundary, not just before RPC.
	if err := validateCampaignActivationSchedule1017(campaign.StartsAt, campaign.EndsAt, time.Now()); err != nil {
		return err
	}
	return tx.Commit()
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
	id, actor = strings.TrimSpace(id), strings.TrimSpace(actor)
	if id == "" || actor == "" {
		return errors.New("missing token disable inputs")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Iter1413: token, dependent campaigns and audit share the same server timestamp.
	disableAt := formatTime(time.Now().UTC())
	// Only an actual enabled -> disabled transition is auditable. A repeated
	// request must not manufacture another successful disable event.
	res, err := tx.ExecContext(ctx, `UPDATE faucet_tokens SET enabled = 0, updated_at = ? WHERE id = ? AND enabled = 1`, disableAt, id)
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
	// An enabled campaign must never outlive the enabled token on which it
	// depends. Keep the cascade and its audit in the same transaction.
	campaigns, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled = 0, updated_at = ? WHERE token_id = ? AND enabled = 1`, disableAt, id)
	if err != nil {
		return fmt.Errorf("disable dependent campaigns: %w", err)
	}
	disabledCampaigns, err := campaigns.RowsAffected()
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "token_disable", actor, id, fmt.Sprintf("dependent_campaigns_disabled=%d", disabledCampaigns), disableAt)
	if err != nil {
		return fmt.Errorf("token disable audit: %w", err)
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
	id, actor = strings.TrimSpace(id), strings.TrimSpace(actor)
	if id == "" || actor == "" {
		return errors.New("missing campaign disable inputs")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Iter1404: the mutation and its audit must share one server timestamp.
	now := formatTime(time.Now().UTC())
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
	id, actor = strings.TrimSpace(id), strings.TrimSpace(actor)
	if id == "" || actor == "" || owner == (common.Address{}) {
		return ErrNotFound
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Iter1404: the mutation and its audit must share one server timestamp.
	now := formatTime(time.Now().UTC())
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled = 0, updated_at = ? WHERE id = ? AND lower(owner_address) = lower(?) AND enabled = 1 AND EXISTS (SELECT 1 FROM faucet_tokens WHERE faucet_tokens.id = campaigns.token_id AND lower(faucet_tokens.owner_address) = lower(?))`, now, id, owner.Hex(), owner.Hex())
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
	return tx.Commit()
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

// UpdateOwnerCampaignWithAudit binds both campaign ownership and enabled token
// ownership to the SQL write, avoiding authorization TOCTOU races.
func (s *Store) UpdateOwnerCampaignWithAudit(ctx context.Context, owner common.Address, campaign domain.Campaign, actor string) (domain.Campaign, error) {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return domain.Campaign{}, err
	}
	// Keep update identity normalization consistent with campaign creation.
	// Without this, an otherwise valid owner update can silently fail its
	// SQL ownership predicate when IDs contain surrounding whitespace.
	campaign.ID = strings.TrimSpace(campaign.ID)
	campaign.TokenID = strings.TrimSpace(campaign.TokenID)
	campaign.Name = strings.TrimSpace(campaign.Name)
	actor = strings.TrimSpace(actor)
	if owner == (common.Address{}) || campaign.ID == "" || campaign.TokenID == "" || actor == "" || campaign.Name == "" || !domain.IsValidCampaignScope(campaign.Scope) {
		return domain.Campaign{}, ErrNotFound
	}
	if err := validateOwnerCampaignSchedule985(campaign, time.Now()); err != nil {
		return domain.Campaign{}, err
	}
	budget := ""
	if campaign.BudgetWei != nil {
		if campaign.BudgetWei.Sign() < 0 {
			return domain.Campaign{}, errors.New("invalid campaign budget")
		}
		budget = campaign.BudgetWei.String()
	}
	// Iter1406: use a single server timestamp for the owner mutation and audit.
	mutationAt := formatTime(time.Now().UTC())
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Campaign{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET name = ?, token_id = ?, scope = ?, budget_wei = ?, enabled = ?, starts_at = ?, ends_at = ?, updated_at = ?
		WHERE id = ? AND lower(owner_address) = lower(?)
		AND EXISTS (SELECT 1 FROM faucet_tokens WHERE faucet_tokens.id = campaigns.token_id AND lower(faucet_tokens.owner_address) = lower(?))
		AND EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 1 AND lower(owner_address) = lower(?))
		AND (? = 0 OR ? IS NULL OR julianday(?) > julianday(?))
		AND (? IS NULL OR ? IS NULL OR julianday(?) < julianday(?))
		AND (? = 0 OR (NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain')) AND NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = campaigns.token_id AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain'))))`,
		campaign.Name, campaign.TokenID, string(campaign.Scope), budget, boolInt(campaign.Enabled), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), mutationAt, campaign.ID, owner.Hex(), owner.Hex(), campaign.TokenID, owner.Hex(), boolInt(campaign.Enabled), nullableTime(campaign.EndsAt), nullableTime(campaign.EndsAt), mutationAt, nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), boolInt(campaign.Enabled), campaign.TokenID)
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
	if err := tx.Commit(); err != nil {
		return domain.Campaign{}, err
	}
	return persisted, nil
}

// CreateOwnerCampaignWithAudit binds token ownership to the INSERT itself and
// commits the campaign and its audit record in a single SQLite transaction.
func (s *Store) CreateOwnerCampaignWithAudit(ctx context.Context, owner common.Address, campaign domain.Campaign, actor string) (domain.Campaign, error) {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return domain.Campaign{}, err
	}
	campaign.ID = strings.TrimSpace(campaign.ID)
	campaign.Name = strings.TrimSpace(campaign.Name)
	campaign.TokenID = strings.TrimSpace(campaign.TokenID)
	actor = strings.TrimSpace(actor)
	if owner == (common.Address{}) || campaign.ID == "" || campaign.Name == "" || campaign.TokenID == "" || actor == "" || !domain.IsValidCampaignScope(campaign.Scope) {
		return domain.Campaign{}, domain.ErrNotFound
	}
	if err := validateOwnerCampaignSchedule985(campaign, time.Now()); err != nil {
		return domain.Campaign{}, err
	}
	budget := ""
	if campaign.BudgetWei != nil {
		if campaign.BudgetWei.Sign() < 0 {
			return domain.Campaign{}, errors.New("invalid campaign budget")
		}
		budget = campaign.BudgetWei.String()
	}
	// Iter1400: owner-facing creation must never trust caller-supplied audit
	// chronology. Persist server timestamps so a request cannot backdate or
	// future-date a campaign to defeat historical ownership investigations.
	// Update paths preserve the existing created_at in SQLite.
	now := time.Now().UTC()
	campaign.CreatedAt = now
	campaign.UpdatedAt = now
	campaign.OwnerAddress = owner
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Campaign{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO campaigns (id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
		WHERE EXISTS (SELECT 1 FROM faucet_tokens WHERE id = ? AND enabled = 1 AND lower(owner_address) = lower(?))
		AND (? = 0 OR ? IS NULL OR julianday(?) > julianday(?))
		AND (? IS NULL OR ? IS NULL OR julianday(?) < julianday(?))
		AND (? = 0 OR NOT EXISTS (SELECT 1 FROM token_registrations WHERE token_id = ? AND status = 'approved' AND reason IN ('verified_owner_onchain', 'verified_role_onchain')))`,
		campaign.ID, campaign.Name, campaign.TokenID, string(campaign.Scope), budget, boolInt(campaign.Enabled), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), owner.Hex(), formatTime(campaign.CreatedAt), formatTime(campaign.UpdatedAt), campaign.TokenID, owner.Hex(), boolInt(campaign.Enabled), nullableTime(campaign.EndsAt), nullableTime(campaign.EndsAt), formatTime(time.Now().UTC()), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), nullableTime(campaign.StartsAt), nullableTime(campaign.EndsAt), boolInt(campaign.Enabled), campaign.TokenID)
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
	if err := tx.Commit(); err != nil {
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
	id, actor = strings.TrimSpace(id), strings.TrimSpace(actor)
	if id == "" || actor == "" {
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
	id, actor = strings.TrimSpace(id), strings.TrimSpace(actor)
	if id == "" || actor == "" {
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
