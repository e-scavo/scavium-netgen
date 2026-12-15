package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"

	"github.com/ethereum/go-ethereum/common"
)

// Trusted runtime identity. This is constructed from the existing server
// config and processor, never from a Wallet payload. New routes are not
// advertised until all the production adapters and distribution gates exist.
type lifecycleRuntime6572 struct {
	audience      string
	chainID       int64
	role          common.Hash
	distributor   common.Address
	confirmations uint64
	bound         bool // production adapter requires the durable runtime latch
}

func (r lifecycleRuntime6572) valid() bool {
	return ownerintent.ValidAudience(r.audience) && r.chainID > 0 && r.distributor != (common.Address{}) && r.confirmations > 0 && r.confirmations <= (1<<53)-1
}
func (r lifecycleRuntime6572) chain() string { return strconv.FormatInt(r.chainID, 10) }

// A stale adapter can still resolve ownership for read-only recovery, but
// never project a positive managed capability. The authoritative writer
// independently requires the durable binding before accepting any mutation.
func (r lifecycleRuntime6572) token(ctx context.Context, tx *sql.Tx, id string, owner common.Address) (lifecycleToken6572, error) {
	l, e := readLifecycleToken6572(ctx, tx, id, owner, r.chain(), r.role)
	if e != nil || l.mode != "managed" {
		return l, e
	}
	ok, e := r.bindingMatches(ctx, tx)
	if e != nil {
		return l, e
	}
	if !ok {
		markLifecycleUnavailable6572(&l)
	}
	return l, nil
}
func markLifecycleUnavailable6572(l *lifecycleToken6572) {
	l.effective = false
	l.eligible = false
	l.runtimeUnavailable = true
	l.state = "blocked"
	l.reason = "registration_ineligible"
	l.version = "sha256:" + lifecycleDigest6572("runtime-unavailable/6572", l.version)
}
func (r lifecycleRuntime6572) campaign(ctx context.Context, tx *sql.Tx, id string, owner common.Address) (lifecycleCampaign6572, error) {
	c, e := readLifecycleCampaign6572(ctx, tx, id, owner, r.chain(), r.role)
	if e != nil || c.token.mode != "managed" {
		return c, e
	}
	ok, e := r.bindingMatches(ctx, tx)
	if e != nil {
		return c, e
	}
	if !ok {
		markLifecycleUnavailable6572(&c.token)
		c.effective = false
		c.eligible = false
		c.runtimeUnavailable = true
		c.state = "blocked"
		c.reason = "registration_ineligible"
		c.version = "sha256:" + lifecycleDigest6572("runtime-unavailable/6572", c.version, c.token.version)
	}
	return c, nil
}
func (r lifecycleRuntime6572) policy(c lifecycleCampaign6572) (ownerintent.PolicyIdentity, error) {
	if !r.valid() || c.token.mode != "managed" || c.token.reg.ID == "" || c.generation <= 0 || c.token.generation <= 0 {
		return ownerintent.PolicyIdentity{}, errLifecycleRequired6572
	}
	a, b, e := lifecycleMoney6572(c.token.token)
	if e != nil {
		return ownerintent.PolicyIdentity{}, e
	}
	p := ownerintent.PolicyIdentity{ChainID: r.chain(), OwnerAddress: strings.ToLower(c.campaign.OwnerAddress.Hex()), CampaignID: c.campaign.ID, TokenID: c.token.token.ID, RegistrationID: c.token.reg.ID, TokenContract: strings.ToLower(c.token.token.Address.Hex()), TokenType: "erc20", Decimals: strconv.Itoa(c.token.token.Decimals), AmountWei: a, DailyBudgetWei: b, ERC20Recipient: strings.ToLower(r.distributor.Hex()), SCVRecipient: strings.ToLower(r.distributor.Hex()), Confirmations: r.confirmations, TokenGeneration: strconv.FormatInt(c.token.generation, 10), CampaignGeneration: strconv.FormatInt(c.generation, 10), Eligible: c.eligible}
	return p, p.Validate()
}
func checkIntentIdentity6572(i ownerintent.Intent, l lifecycleToken6572, r lifecycleRuntime6572) error {
	if l.mode != "managed" {
		return errLifecycleRequired6572
	}
	a, b, e := lifecycleMoney6572(l.token)
	if e != nil {
		return e
	}
	for k, v := range map[string]string{"protocol": ownerintent.Protocol, "audience": r.audience, "chain_id": r.chain(), "owner_address": strings.ToLower(l.token.OwnerAddress.Hex()), "token_id": l.token.ID, "registration_id": l.reg.ID, "token_contract": strings.ToLower(l.token.Address.Hex()), "token_type": "erc20", "decimals": strconv.Itoa(l.token.Decimals), "amount_wei": a, "daily_budget_wei": b} {
		if i[k] != v {
			return errLifecycleAuthority6572
		}
	}
	if l.reg.OwnerAddress != l.token.OwnerAddress || l.reg.Address != l.token.Address || l.chainID != r.chain() {
		return errLifecycleAuthority6572
	}
	return nil
}
func campaignFromIntent6572(i ownerintent.Intent) (domain.Campaign, error) {
	var c domain.Campaign
	if i.Validate() != nil {
		return c, ownerintent.ErrInvalidIntent
	}
	b, e := positiveDecimal6562(i["budget_wei"])
	if e != nil || b.Sign() <= 0 {
		return c, ownerintent.ErrInvalidIntent
	}
	c = domain.Campaign{ID: i["resource_id"], Name: i["name"], TokenID: i["token_id"], Scope: domain.CampaignScope(i["scope"]), BudgetWei: b, Enabled: false, OwnerAddress: common.HexToAddress(i["owner_address"])}
	if !domain.IsValidCampaignScope(c.Scope) {
		return c, ownerintent.ErrInvalidIntent
	}
	if v := i["starts_at"]; v != "" {
		t, e := ownerintent.ParseTime(v)
		if e != nil {
			return c, e
		}
		c.StartsAt = &t
	}
	if v := i["ends_at"]; v != "" {
		t, e := ownerintent.ParseTime(v)
		if e != nil {
			return c, e
		}
		c.EndsAt = &t
	}
	if e = validateOwnerCampaignSchedule985(c, time.Now().UTC()); e != nil {
		return c, errLifecycleState6572
	}
	if c.EndsAt != nil && !time.Now().UTC().Before(*c.EndsAt) {
		return c, errLifecycleState6572
	}
	return c, nil
}
func requireCampaignEconomy6572(ctx context.Context, tx *sql.Tx, c lifecycleCampaign6572) error {
	if c.campaign.BudgetWei == nil || c.campaign.BudgetWei.Sign() <= 0 || c.campaign.BudgetWei.BitLen() > 256 || c.token.token.AmountWei == nil || c.campaign.BudgetWei.Cmp(c.token.token.AmountWei) < 0 {
		return errLifecycleFunding6572
	}
	if d := c.token.token.DailyBudgetWei; d != nil && d.Sign() > 0 && d.Cmp(c.token.token.AmountWei) < 0 {
		return errLifecycleFunding6572
	}
	if e := validateCampaignActivationSchedule1017(c.campaign.StartsAt, c.campaign.EndsAt, time.Now().UTC()); e != nil {
		return errLifecycleState6572
	}
	// Do not grant activation based on money alone. Private scopes must have
	// an available access path; existing admission keeps enforcing it.
	var n int
	switch c.campaign.Scope {
	case domain.CampaignScopeInvite:
		if e := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM invitation_codes WHERE campaign_id=? AND enabled=1 AND (max_uses=0 OR uses<max_uses)`, c.campaign.ID).Scan(&n); e != nil {
			return e
		}
		if n == 0 {
			return errLifecycleState6572
		}
	case domain.CampaignScopeAllowlist:
		if e := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_allowlist WHERE campaign_id=?`, c.campaign.ID).Scan(&n); e != nil {
			return e
		}
		if n == 0 {
			return errLifecycleState6572
		}
	case domain.CampaignScopePublic:
	default:
		return errLifecycleState6572
	}
	return nil
}

// All three boundaries (issue, admit, commit) use the same live predicate.
// This does not perform an RPC or authorize money from a client amount.
func (r lifecycleRuntime6572) check(ctx context.Context, tx *sql.Tx, i ownerintent.Intent) error {
	if !r.valid() || i.Validate() != nil {
		return ownerintent.ErrInvalidIntent
	}
	if e := r.requireBound(ctx, tx); e != nil {
		return e
	}
	if e := verifyLifecycleGuards6572(ctx, tx); e != nil {
		return e
	}
	owner := common.HexToAddress(i["owner_address"])
	l, e := r.token(ctx, tx, i["token_id"], owner)
	if e != nil {
		return e
	}
	if e = checkIntentIdentity6572(i, l, r); e != nil {
		return e
	}
	op := i["operation"]
	if op != "token_disable" && op != "campaign_disable" && !l.eligible {
		return ownerintent.ErrLifecycleBlocked
	}
	if v, ok := i["expected_token_version"]; ok && v != l.version {
		return errLifecycleVersion6572
	}
	switch op {
	case "campaign_create":
		if _, e = campaignFromIntent6572(i); e != nil {
			return e
		}
		var n int
		if e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE id=?`, i["resource_id"]).Scan(&n); e != nil {
			return e
		}
		if n != 0 {
			return errLifecycleState6572
		}
	case "token_disable":
		if i["expected_version"] != l.version {
			return errLifecycleVersion6572
		}
		if !l.token.Enabled {
			return errLifecycleState6572
		}
	case "token_enable_verified":
		if i["expected_version"] != l.version {
			return errLifecycleVersion6572
		}
		if l.effective {
			return errLifecycleState6572
		}
		c, e := r.campaign(ctx, tx, i["campaign_id"], owner)
		if e != nil {
			return e
		}
		if c.token.token.ID != l.token.ID {
			return errLifecycleAuthority6572
		}
		if c.version != i["expected_campaign_version"] {
			return errLifecycleVersion6572
		}
		if !c.eligible || c.effective {
			return errLifecycleState6572
		}
		return requireCampaignEconomy6572(ctx, tx, c)
	default:
		c, e := r.campaign(ctx, tx, i["resource_id"], owner)
		if e != nil {
			return e
		}
		if c.token.token.ID != l.token.ID {
			return errLifecycleAuthority6572
		}
		if op != "campaign_disable" && !c.eligible {
			return ownerintent.ErrLifecycleBlocked
		}
		if v, ok := i["expected_version"]; ok && v != c.version {
			return errLifecycleVersion6572
		}
		switch op {
		case "campaign_update":
			if i["expected_updated_at"] != formatTime(c.campaign.UpdatedAt) {
				return errLifecycleVersion6572
			}
			if c.campaign.Enabled {
				return errLifecycleState6572
			}
			proposed, e := campaignFromIntent6572(i)
			if e != nil {
				return e
			}
			// Preserve the existing admin accounting fence, plus immutable token
			// binding and the actual funding reservation ledger.
			if e = validateCampaignAdminAccounting3655(ctx, tx, c.campaign.ID, c.campaign.TokenID, proposed.BudgetWei); e != nil {
				return errLifecycleFunding6572
			}
			used, e := campaignFundedUsage6572(ctx, tx, c.campaign.ID)
			if e != nil {
				return e
			}
			if used.Cmp(proposed.BudgetWei) > 0 {
				return errLifecycleFunding6572
			}
			if c.campaign.Scope != proposed.Scope {
				var n int
				if e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE campaign_id=?`, c.campaign.ID).Scan(&n); e != nil {
					return e
				}
				if n != 0 {
					return errLifecycleState6572
				}
			}
		case "campaign_disable":
			if !c.campaign.Enabled {
				return errLifecycleState6572
			}
		case "campaign_enable_verified":
			if !l.effective || c.effective {
				return errLifecycleState6572
			}
			return requireCampaignEconomy6572(ctx, tx, c)
		case "funding_deposit":
			p, e := r.policy(c)
			if e != nil {
				return e
			}
			_, e = checkFundingPolicyPair6572(ctx, tx, i, p)
			return e
		default:
			return ownerintent.ErrInvalidIntent
		}
	}
	return ctx.Err()
}
func (r lifecycleRuntime6572) currentVersion(ctx context.Context, tx *sql.Tx, i ownerintent.Intent) (string, error) {
	owner := common.HexToAddress(i["owner_address"])
	if i["resource_type"] == "token" {
		l, e := r.token(ctx, tx, i["resource_id"], owner)
		if errors.Is(e, ErrNotFound) {
			return "", nil
		}
		if e != nil {
			return "", e
		}
		return l.version, nil
	}
	c, e := r.campaign(ctx, tx, i["resource_id"], owner)
	if errors.Is(e, ErrNotFound) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	if c.token.token.ID != i["token_id"] {
		return "", nil
	}
	return c.version, nil
}
func strictOne6572(res sql.Result, e error) error {
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return errLifecycleVersion6572
	}
	return nil
}
func laterLifecycleStamp6572(old time.Time) (string, error) {
	now := time.Now().UTC()
	if !now.After(old) {
		now = old.Add(time.Nanosecond)
	}
	if now.After(time.Now().UTC().Add(time.Second)) {
		return "", errIntentIntegrity6572
	}
	return formatTime(now), nil
}
func intentAudit6572(ctx context.Context, tx *sql.Tx, i ownerintent.Intent, detail string) (int64, error) {
	request, full, e := i.Digests()
	if e != nil {
		return 0, e
	}
	res, e := tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, intentAuditAction6572(i["operation"]), common.HexToAddress(i["owner_address"]).Hex(), i["resource_id"], fmt.Sprintf("owner_authorized;request_key=%s;request_sha256=%s;intent_sha256=%s;%s", i["request_key"], request, full, detail), formatTime(time.Now().UTC()))
	if e != nil {
		return 0, e
	}
	return res.LastInsertId()
}

// Real draft/disable writers, invoked only inside the durable intent commit.
// No alternate money ledger, no independent transaction, no synthetic audit.
func (r lifecycleRuntime6572) writeDraftOrDisable(ctx context.Context, tx *sql.Tx, i ownerintent.Intent) (intentResult6572, error) {
	var out intentResult6572
	owner := common.HexToAddress(i["owner_address"])
	op := i["operation"]
	id := i["resource_id"]
	if e := r.check(ctx, tx, i); e != nil {
		return out, e
	}
	switch op {
	case "campaign_create":
		c, e := campaignFromIntent6572(i)
		if e != nil {
			return out, e
		}
		stamp := formatTime(time.Now().UTC())
		if e = strictOne6572(tx.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,budget_wei,enabled,starts_at,ends_at,owner_address,created_at,updated_at) VALUES(?,?,?,?,?,0,?,?,?,?,?)`, c.ID, c.Name, c.TokenID, string(c.Scope), c.BudgetWei.String(), nullableTime(c.StartsAt), nullableTime(c.EndsAt), owner.Hex(), stamp, stamp)); e != nil {
			return out, e
		}
		if e = strictOne6572(tx.ExecContext(ctx, `INSERT INTO owner_lifecycle_campaigns_6572(campaign_id,token_id,owner_address,generation,token_authorization_generation,state,held,updated_at) VALUES(?,?,?,1,0,'draft',0,?)`, c.ID, c.TokenID, strings.ToLower(owner.Hex()), stamp)); e != nil {
			return out, e
		}
	case "campaign_update":
		old, e := r.campaign(ctx, tx, id, owner)
		if e != nil {
			return out, e
		}
		c, e := campaignFromIntent6572(i)
		if e != nil {
			return out, e
		}
		stamp, e := laterLifecycleStamp6572(old.campaign.UpdatedAt)
		if e != nil {
			return out, e
		}
		if e = strictOne6572(tx.ExecContext(ctx, `UPDATE campaigns SET name=?,scope=?,budget_wei=?,starts_at=?,ends_at=?,updated_at=? WHERE id=? AND token_id=? AND enabled=0 AND updated_at=? AND lower(owner_address)=?`, c.Name, string(c.Scope), c.BudgetWei.String(), nullableTime(c.StartsAt), nullableTime(c.EndsAt), stamp, c.ID, c.TokenID, formatTime(old.campaign.UpdatedAt), i["owner_address"])); e != nil {
			return out, e
		}
		// Editing policy changes version but NOT deposit generation (budget and
		// cosmetic edits cannot invalidate a compatible issued funding policy).
	case "campaign_disable":
		c, e := r.campaign(ctx, tx, id, owner)
		if e != nil {
			return out, e
		}
		stamp, e := laterLifecycleStamp6572(c.campaign.UpdatedAt)
		if e != nil {
			return out, e
		}
		if e = strictOne6572(tx.ExecContext(ctx, `UPDATE campaigns SET enabled=0,updated_at=? WHERE id=? AND enabled=1`, stamp, id)); e != nil {
			return out, e
		}
		if e = strictOne6572(tx.ExecContext(ctx, `UPDATE owner_lifecycle_campaigns_6572 SET generation=generation+1,token_authorization_generation=0,state=CASE WHEN held=1 THEN 'resume_required' WHEN state='blocked' THEN 'blocked' ELSE 'owner_disabled' END,updated_at=? WHERE campaign_id=? AND generation=?`, stamp, id, c.generation)); e != nil {
			return out, e
		}
	case "token_disable":
		l, e := r.token(ctx, tx, id, owner)
		if e != nil {
			return out, e
		}
		stamp, e := laterLifecycleStamp6572(l.token.UpdatedAt)
		if e != nil {
			return out, e
		}
		// Existing versions of all dependent campaigns must remain monotonic.
		rows, e := tx.QueryContext(ctx, `SELECT updated_at FROM campaigns WHERE token_id=?`, id)
		if e != nil {
			return out, e
		}
		last, _ := parseTime(stamp)
		for rows.Next() {
			var v string
			if e = rows.Scan(&v); e != nil {
				rows.Close()
				return out, e
			}
			t, e := parseTime(v)
			if e != nil {
				rows.Close()
				return out, e
			}
			if !last.After(t) {
				last = t.Add(time.Nanosecond)
			}
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return out, e
		}
		if last.After(time.Now().UTC().Add(time.Second)) {
			return out, errIntentIntegrity6572
		}
		stamp = formatTime(last)
		if e = strictOne6572(tx.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0,updated_at=? WHERE id=? AND enabled=1`, stamp, id)); e != nil {
			return out, e
		}
		if _, e = tx.ExecContext(ctx, `UPDATE campaigns SET enabled=0,updated_at=? WHERE token_id=? AND enabled=1`, stamp, id); e != nil {
			return out, e
		}
		if _, e = tx.ExecContext(ctx, `UPDATE owner_lifecycle_campaigns_6572 SET generation=generation+1,token_authorization_generation=0,state=CASE WHEN held=1 THEN 'resume_required' WHEN state='blocked' THEN 'blocked' ELSE 'owner_disabled' END,updated_at=? WHERE token_id=?`, stamp, id); e != nil {
			return out, e
		}
		if e = strictOne6572(tx.ExecContext(ctx, `UPDATE owner_lifecycle_tokens_6572 SET generation=generation+1,state=CASE WHEN held=1 THEN 'resume_required' WHEN state='blocked' THEN 'blocked' ELSE 'owner_disabled' END,updated_at=? WHERE token_id=? AND generation=?`, stamp, id, l.generation)); e != nil {
			return out, e
		}
	default:
		return out, errLifecycleRequired6572
	}
	var e error
	out.auditID, e = intentAudit6572(ctx, tx, i, "managed lifecycle")
	if e != nil {
		return out, e
	}
	out.resultVersion, e = r.currentVersion(ctx, tx, i)
	if e != nil || !validIntentVersion6572(out.resultVersion) {
		return intentResult6572{}, errIntentIntegrity6572
	}
	if e = r.fillBusinessResult(ctx, tx, i, &out); e != nil {
		return intentResult6572{}, e
	}
	return out, nil
}

func (r lifecycleRuntime6572) fillBusinessResult(ctx context.Context, tx *sql.Tx, i ownerintent.Intent, out *intentResult6572) error {
	owner := common.HexToAddress(i["owner_address"])
	if i["resource_type"] == "token" {
		l, e := r.token(ctx, tx, i["resource_id"], owner)
		if e != nil {
			return e
		}
		out.projection = l.projection()
		return nil
	}
	c, e := r.campaign(ctx, tx, i["resource_id"], owner)
	if e != nil {
		return e
	}
	out.projection = c.projection()
	switch i["operation"] {
	case "campaign_create", "campaign_update":
		out.resource, e = wireObject6572(c.campaign)
	case "campaign_disable":
		out.resource = map[string]any{"status": "disabled", "id": c.campaign.ID}
	}
	return e
}

// Economic-policy generation comes from the actual control and business
// rows. A concurrent hold cannot be hidden behind a client-supplied digest.
func (s *Store) managedFundingPolicy6572(ctx context.Context, r lifecycleRuntime6572, owner common.Address, id string) (ownerintent.Policy6572, error) {
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return ownerintent.Policy6572{}, e
	}
	defer tx.Rollback()
	c, e := r.campaign(ctx, tx, id, owner)
	if e != nil {
		return ownerintent.Policy6572{}, e
	}
	p, e := r.policy(c)
	if e != nil {
		return ownerintent.Policy6572{}, e
	}
	if e = tx.Commit(); e != nil {
		return ownerintent.Policy6572{}, e
	}
	return s.issueFundingPolicy6572(ctx, p, func(ctx context.Context, tx *sql.Tx) (ownerintent.PolicyIdentity, error) {
		c, e := r.campaign(ctx, tx, id, owner)
		if e != nil {
			return ownerintent.PolicyIdentity{}, e
		}
		return r.policy(c)
	})
}

// Avoid accidentally accepting new business writes through generic proof.
// This adapter is deliberately private pending complete HTTP/gates binding.
func (s *Store) issueManagedIntent6572(ctx context.Context, r lifecycleRuntime6572, owner common.Address, id, sig string, i ownerintent.Intent) (ownerintent.Challenge, error) {
	return s.issueOwnerIntent6572(ctx, owner, id, sig, r.audience, r.chain(), i, r.check, r.currentVersion)
}
func (s *Store) executeManagedDraft6572(ctx context.Context, r lifecycleRuntime6572, owner common.Address, id, sig string, i ownerintent.Intent) (intentResult6572, error) {
	var out intentResult6572
	switch i["operation"] {
	case "campaign_create", "campaign_update", "campaign_disable", "token_disable":
	default:
		return out, errLifecycleRequired6572
	}
	a, e := s.admitOwnerIntent6572(ctx, owner, id, sig, r.audience, r.chain(), i, r.check)
	if e != nil {
		return out, e
	}
	// A proven precommit rollback can abort; an uncertain SQL commit cannot.
	return s.commitOwnerIntent6572(ctx, a, r.check, r.writeDraftOrDisable, true)
}

// A real recovery resolver, rather than a fixture's version callback.
func (s *Store) readManagedOperation6572(ctx context.Context, r lifecycleRuntime6572, owner common.Address, key string) (map[string]any, error) {
	return s.readOwnerAttempt6572(ctx, owner, key, r.currentVersion)
}

// Shared-ledger usage for a budget edit: a reserved payout is counted even
// if the corresponding request was paused for reconciliation.
func campaignFundedUsage6572(ctx context.Context, tx *sql.Tx, id string) (*big.Int, error) {
	rows, e := tx.QueryContext(ctx, `SELECT f.reserved_token_wei FROM owner_campaign_funding_claims_6562 f JOIN requests r ON r.id=f.claim_id WHERE f.campaign_id=? AND r.status NOT IN ('failed','rejected')`, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	sum := new(big.Int)
	for rows.Next() {
		var raw string
		if e = rows.Scan(&raw); e != nil {
			return nil, e
		}
		n, e := positiveDecimal6562(raw)
		if e != nil {
			return nil, e
		}
		sum.Add(sum, n)
		if sum.BitLen() > 256 {
			return nil, errIntentIntegrity6572
		}
	}
	return sum, rows.Err()
}
