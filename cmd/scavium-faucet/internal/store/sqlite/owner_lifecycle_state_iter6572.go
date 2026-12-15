package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strconv"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"
	"scavium-netgen/cmd/scavium-faucet/migrations"

	"github.com/ethereum/go-ethereum/common"
)

var errLifecycleVersion6572 = errors.New("resource_version_conflict")
var errLifecycleState6572 = errors.New("resource_state_conflict")
var errLifecycleRequired6572 = errors.New("owner_lifecycle_required")
var errLifecycleAuthority6572 = errors.New("authority_conflict")
var errLifecycleFunding6572 = errors.New("campaign_funding_insufficient")
var errLifecycleInsolvent6572 = errors.New("shared_balance_insolvent")
var errLifecycleActivation6572 = errors.New("verified_activation_required")

const tokenColumns6572 = `id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at`
const registrationColumns6572 = `id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at`
const campaignColumns6572 = `id,name,token_id,scope,budget_wei,enabled,starts_at,ends_at,owner_address,created_at,updated_at`

type lifecycleToken6572 struct {
	token                                                               domain.FaucetTokenCatalogEntry
	reg                                                                 domain.FaucetTokenRegistration
	chainID, mechanism, identity, state, reason, mode, version, updated string
	auditID, generation                                                 int64
	held, listed, effective, eligible, runtimeUnavailable               bool
	curation                                                            string
}
type lifecycleCampaign6572 struct {
	campaign                                      domain.Campaign
	token                                         lifecycleToken6572
	generation, activationGeneration              int64
	held, effective, eligible, runtimeUnavailable bool
	state, reason, version, updated               string
}

// Internal versions are opaque; LP1 applies only to the client-visible intent.
// A typed, fixed-order JSON array avoids string delimiter ambiguities.
func lifecycleDigest6572(values ...any) string {
	data, e := json.Marshal(values)
	if e != nil {
		panic(e)
	} // all callers supply only scalar, time or domain fields
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
func lifecycleMoney6572(t domain.FaucetTokenCatalogEntry) (string, string, error) {
	a, b := bigString(t.AmountWei), bigString(t.DailyBudgetWei)
	if b == "" {
		b = "0"
	}
	x, e := positiveDecimal6562(a)
	if e != nil || x.Sign() <= 0 {
		return "", "", errIntentIntegrity6572
	}
	if _, e = positiveDecimal6562(b); e != nil {
		return "", "", errIntentIntegrity6572
	}
	return a, b, nil
}
func lifecycleIdentity6572(t domain.FaucetTokenCatalogEntry, r domain.FaucetTokenRegistration, chainID, mechanism string, audit int64) (string, error) {
	a, b, e := lifecycleMoney6572(t)
	if e != nil {
		return "", e
	}
	rb := bigString(r.DailyBudgetWei)
	if rb == "" {
		rb = "0"
	}
	if t.Type != domain.TokenTypeERC20 || t.Source != "wallet_registration" || t.OwnerAddress == (common.Address{}) || t.Address == (common.Address{}) || t.Decimals < 0 || t.Decimals > 36 || r.Status != domain.TokenRegistrationApproved || r.Type != t.Type || r.TokenID != t.ID || r.OwnerAddress != t.OwnerAddress || r.Address != t.Address || r.Name != t.Name || r.Symbol != t.Symbol || r.Decimals != t.Decimals || bigString(r.AmountWei) != a || rb != b || r.WalletChallengeID == "" || audit <= 0 {
		return "", errLifecycleAuthority6572
	}
	if (mechanism == "owner()" && r.Reason != domain.TokenDisableVerifiedOwnerReason) || (mechanism != "owner()" && (r.Reason != domain.TokenDisableVerifiedRoleReason || !validAuthorityRoleMechanism(mechanism))) {
		return "", errLifecycleAuthority6572
	}
	return lifecycleDigest6572("owner-lifecycle-identity/6572", chainID, t.ID, r.ID, strings.ToLower(t.OwnerAddress.Hex()), strings.ToLower(t.Address.Hex()), t.Name, t.Symbol, t.Decimals, a, b, t.Source, r.Reason, r.WalletChallengeID, formatTime(r.CreatedAt), formatTime(r.UpdatedAt), mechanism, audit), nil
}

// Strict parser for the two historical automatic approval audit formats.
// Do not accept substrings or infer authority from the approved status alone.
type approvalEvidence6572 struct {
	token, hash, contract, owner, mechanism, name, symbol, verified, recovery, challenge string
	chain                                                                                int64
	block                                                                                uint64
	decimals                                                                             int
}

func parseApprovalEvidence6572(action, detail string) (approvalEvidence6572, error) {
	var a approvalEvidence6572
	f := "token=%s chain=%d block=%d block_hash=%s contract=%s owner=%s mechanism=%s name=%q symbol=%q decimals=%d verified_at=%s"
	args := []any{&a.token, &a.chain, &a.block, &a.hash, &a.contract, &a.owner, &a.mechanism, &a.name, &a.symbol, &a.decimals, &a.verified}
	if action == "token_registration_auto_reverified_6571" {
		f += " recovery=%s challenge_id=%s"
		args = append(args, &a.recovery, &a.challenge)
	} else if action != "token_registration_auto_approved" {
		return a, errLifecycleAuthority6572
	}
	n, e := fmt.Sscanf(detail, f, args...)
	if e != nil || n != len(args) {
		return a, errLifecycleAuthority6572
	}
	values := []any{a.token, a.chain, a.block, a.hash, a.contract, a.owner, a.mechanism, a.name, a.symbol, a.decimals, a.verified}
	if a.recovery != "" {
		values = append(values, a.recovery, a.challenge)
	}
	if fmt.Sprintf(f, values...) != detail || a.chain <= 0 || a.block == 0 || !isHexHash6566(a.hash) || common.HexToHash(a.hash) == (common.Hash{}) || !common.IsHexAddress(a.contract) || !common.IsHexAddress(a.owner) {
		return a, errLifecycleAuthority6572
	}
	if _, e = ownerintent.ParseTime(a.verified); e != nil {
		return a, errLifecycleAuthority6572
	}
	return a, nil
}
func proofConsumedLifecycle6572(ctx context.Context, tx *sql.Tx, id string, owner common.Address) (time.Time, error) {
	var addr, nonce, msg, created, expires, consumed string
	e := tx.QueryRowContext(ctx, `SELECT address,nonce,message,created_at,expires_at,consumed_at FROM wallet_challenges WHERE id=? AND consumed_at IS NOT NULL`, id).Scan(&addr, &nonce, &msg, &created, &expires, &consumed)
	if errors.Is(e, sql.ErrNoRows) {
		return time.Time{}, errLifecycleAuthority6572
	}
	if e != nil {
		return time.Time{}, e
	}
	c, ce := parseTime(created)
	x, xe := parseTime(expires)
	u, ue := parseTime(consumed)
	if !common.IsHexAddress(addr) || common.HexToAddress(addr) != owner || nonce == "" || msg == "" || ce != nil || xe != nil || ue != nil || u.Before(c) || !u.Before(x) || u.After(time.Now().UTC()) {
		return time.Time{}, errLifecycleAuthority6572
	}
	return u, nil
}
func lifecycleUniqueIdentity6572(ctx context.Context, tx *sql.Tx, t domain.FaucetTokenCatalogEntry, r domain.FaucetTokenRegistration) error {
	var n int
	e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM token_registrations WHERE id<>? AND (lower(token_id)=lower(?) OR lower(token_address)=lower(?)) UNION ALL SELECT 1 FROM faucet_tokens WHERE id<>? AND (lower(id)=lower(?) OR lower(token_address)=lower(?)) UNION ALL SELECT 1 FROM wallet_token_publication_6569 WHERE token_id<>? AND (lower(token_id)=lower(?) OR lower(token_address)=lower(?)))`, r.ID, t.ID, t.Address.Hex(), t.ID, t.ID, t.Address.Hex(), t.ID, t.ID, t.Address.Hex()).Scan(&n)
	if e != nil {
		return e
	}
	if n != 0 {
		return errLifecycleAuthority6572
	}
	return nil
}
func lifecyclePublication6572(ctx context.Context, tx *sql.Tx, t domain.FaucetTokenCatalogEntry) (bool, string, error) {
	var owner, contract, curation string
	var listed int
	e := tx.QueryRowContext(ctx, `SELECT owner_address,token_address,listed,curation_status FROM wallet_token_publication_6569 WHERE token_id=?`, t.ID).Scan(&owner, &contract, &listed, &curation)
	if errors.Is(e, sql.ErrNoRows) {
		return false, "", errLifecycleAuthority6572
	}
	if e != nil {
		return false, "", e
	}
	if !common.IsHexAddress(owner) || common.HexToAddress(owner) != t.OwnerAddress || !common.IsHexAddress(contract) || common.HexToAddress(contract) != t.Address || (listed != 0 && listed != 1) {
		return false, "", errLifecycleAuthority6572
	}
	switch curation {
	case "provisional", "curated", "suspended":
	default:
		return false, "", errLifecycleAuthority6572
	}
	return listed == 1, curation, nil
}

// Enrollment requires the original durable proof, canonical audit metadata and
// exact registration/token/publication identity. This is provenance, not a
// replacement for live authority verification on enable.
func provenanceLifecycle6572(ctx context.Context, tx *sql.Tx, t domain.FaucetTokenCatalogEntry) (lifecycleToken6572, error) {
	l := lifecycleToken6572{token: t, mode: "managed", state: "preparation", generation: 1}
	if t.Enabled || t.Type != domain.TokenTypeERC20 || t.Source != "wallet_registration" {
		return l, errLifecycleAuthority6572
	}
	r, e := scanTokenRegistration(tx.QueryRowContext(ctx, `SELECT `+registrationColumns6572+` FROM token_registrations WHERE token_id=? AND status='approved'`, t.ID))
	if e != nil {
		return l, e
	}
	l.reg = r
	if e = lifecycleUniqueIdentity6572(ctx, tx, t, r); e != nil {
		return l, e
	}
	l.listed, l.curation, e = lifecyclePublication6572(ctx, tx, t)
	if e != nil {
		return l, e
	}
	if !l.listed || l.curation == "suspended" {
		return l, errLifecycleAuthority6572
	}
	var n int
	var action, actor, detail, at string
	e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action IN ('token_registration_auto_approved','token_registration_auto_reverified_6571')`, r.ID).Scan(&n)
	if e != nil {
		return l, e
	}
	if n != 1 {
		return l, errLifecycleAuthority6572
	}
	e = tx.QueryRowContext(ctx, `SELECT id,action,actor,detail,created_at FROM admin_audit_logs WHERE target=? AND action IN ('token_registration_auto_approved','token_registration_auto_reverified_6571')`, r.ID).Scan(&l.auditID, &action, &actor, &detail, &at)
	if e != nil {
		return l, e
	}
	ev, e := parseApprovalEvidence6572(action, detail)
	if e != nil {
		return l, e
	}
	auditAt, ae := parseTime(at)
	verified, _ := ownerintent.ParseTime(ev.verified)
	if ae != nil || auditAt.After(time.Now().UTC()) || !common.IsHexAddress(actor) || common.HexToAddress(actor) != t.OwnerAddress || ev.token != t.ID || common.HexToAddress(ev.contract) != t.Address || common.HexToAddress(ev.owner) != t.OwnerAddress || ev.name != t.Name || ev.symbol != t.Symbol || ev.decimals != t.Decimals || !t.CreatedAt.Equal(r.UpdatedAt) || !t.UpdatedAt.Equal(t.CreatedAt) || verified.After(r.UpdatedAt.Add(30*time.Second)) || r.UpdatedAt.Sub(verified) > 2*time.Minute {
		return l, errLifecycleAuthority6572
	}
	consumed, e := proofConsumedLifecycle6572(ctx, tx, r.WalletChallengeID, r.OwnerAddress)
	if e != nil {
		return l, e
	}
	if action == "token_registration_auto_reverified_6571" {
		if ev.recovery != "6571" || ev.challenge == "" || ev.challenge == r.WalletChallengeID || !auditAt.Equal(r.UpdatedAt) || consumed.After(r.UpdatedAt) {
			return l, errLifecycleAuthority6572
		}
		fresh, e := proofConsumedLifecycle6572(ctx, tx, ev.challenge, r.OwnerAddress)
		if e != nil {
			return l, e
		}
		if fresh.Before(r.CreatedAt) || fresh.After(r.UpdatedAt) {
			return l, errLifecycleAuthority6572
		}
		e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_submit' AND target=? AND lower(actor)=lower(?) AND detail=? AND id<?`, r.ID, r.OwnerAddress.Hex(), r.TokenID, l.auditID).Scan(&n)
		if e != nil {
			return l, e
		}
		if n != 1 {
			return l, errLifecycleAuthority6572
		}
	} else if !auditAt.Equal(r.UpdatedAt.Truncate(time.Second)) || consumed.After(r.UpdatedAt) {
		return l, errLifecycleAuthority6572
	}
	// Do not turn previous admin activation/disable/revocation or a historical
	// campaign into an initial preparation permission. Any non-cosmetic audit
	// touching this identity after approval is ambiguous for automatic enrollment.
	e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM admin_audit_logs WHERE id>? AND (lower(target)=lower(?) OR lower(target)=lower(?) OR lower(target)=lower(?)) AND action NOT IN ('wallet_token_update','token_publication_curate') UNION ALL SELECT 1 FROM campaigns WHERE token_id=? UNION ALL SELECT 1 FROM requests WHERE token_id=?)`, l.auditID, t.ID, r.ID, t.Address.Hex(), t.ID, t.ID).Scan(&n)
	if e != nil {
		return l, e
	}
	if n != 0 {
		return l, errLifecycleAuthority6572
	}
	l.chainID = strconv.FormatInt(ev.chain, 10)
	l.mechanism = ev.mechanism
	l.identity, e = lifecycleIdentity6572(t, r, l.chainID, l.mechanism, l.auditID)
	if e != nil {
		return l, e
	}
	l.updated = formatTime(time.Now().UTC())
	return l, nil
}
func enrollLifecycleToken6572(ctx context.Context, tx *sql.Tx, id string) error {
	t, e := scanFaucetToken(tx.QueryRowContext(ctx, `SELECT `+tokenColumns6572+` FROM faucet_tokens WHERE id=?`, id))
	if e != nil {
		return e
	}
	l, e := provenanceLifecycle6572(ctx, tx, t)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO owner_lifecycle_tokens_6572(token_id,registration_id,owner_address,token_contract,chain_id,authority_mechanism,approval_audit_id,identity_sha256,generation,state,held,updated_at) VALUES(?,?,?,?,?,?,?,?,1,'preparation',0,?)`, t.ID, l.reg.ID, strings.ToLower(t.OwnerAddress.Hex()), strings.ToLower(t.Address.Hex()), l.chainID, l.mechanism, l.auditID, l.identity, l.updated)
	return e
}

// A bootstrapped runtime must enroll automatic approvals atomically with
// the existing registration and publication. Historical raw writers do not
// acquire a managed permission simply because a registration is approved.
func maybeEnrollLifecycleToken6572(ctx context.Context, tx *sql.Tx, id string) error {
	var n int
	if e := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_lifecycle_bootstrap_6572 WHERE id=1`).Scan(&n); e != nil {
		return e
	}
	if n == 0 {
		return nil
	}
	if n != 1 {
		return errIntentIntegrity6572
	}
	if e := verifyLifecycleGuards6572(ctx, tx); e != nil {
		return e
	}
	return enrollLifecycleToken6572(ctx, tx, id)
}
func verifyLifecycleGuards6572(ctx context.Context, tx *sql.Tx) error {
	data, e := fs.ReadFile(migrations.FS, "117_owner_lifecycle_6572.sql")
	if e != nil {
		return e
	}
	matches := intentDDL6572.FindAllStringSubmatch(string(data), -1)
	if len(matches) != 20 {
		return fmt.Errorf("owner lifecycle DDL count %d", len(matches))
	}
	for _, m := range matches {
		var got string
		if e = tx.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type=? AND name=?`, strings.ToLower(m[1]), m[2]).Scan(&got); e != nil {
			return e
		}
		a, e := migrationDDLTokens6132(m[0])
		if e != nil {
			return e
		}
		b, e := migrationDDLTokens6132(got)
		if e != nil {
			return e
		}
		if !reflect.DeepEqual(a, b) {
			return fmt.Errorf("owner lifecycle guard definition mismatch %s", m[2])
		}
	}
	return nil
}

// Bootstrap only candidates with a real publication. Older tokens without
// that evidence and previously enabled legacy tokens retain 6571 behavior.
// Never enable anything and never reconstruct missing evidence retroactively.
func (s *Store) bootstrapLifecycle6572(ctx context.Context) error {
	tx, e := s.beginIntentWriter6572(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = verifyLifecycleGuards6572(ctx, tx); e != nil {
		return e
	}
	var complete int
	if e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_lifecycle_bootstrap_6572 WHERE id=1`).Scan(&complete); e != nil {
		return e
	}
	if complete == 1 {
		return tx.Commit()
	}
	if complete != 0 {
		return errIntentIntegrity6572
	}
	rows, e := tx.QueryContext(ctx, `SELECT t.id FROM faucet_tokens t JOIN wallet_token_publication_6569 p ON p.token_id=t.id WHERE t.source='wallet_registration' AND t.token_type='erc20' AND t.enabled=0 AND NOT EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 l WHERE l.token_id=t.id) AND NOT EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 b WHERE b.token_id=t.id) ORDER BY t.id`)
	if e != nil {
		return e
	}
	var ids []string
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return e
		}
		ids = append(ids, id)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	for _, id := range ids {
		e = enrollLifecycleToken6572(ctx, tx, id)
		if errors.Is(e, errLifecycleAuthority6572) || errors.Is(e, ErrNotFound) {
			_, e = tx.ExecContext(ctx, `INSERT INTO owner_lifecycle_blocked_6572(token_id,reason,recorded_at) VALUES(?,'registration_ineligible',?)`, id, formatTime(time.Now().UTC()))
		}
		if e != nil {
			return e
		}
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO owner_lifecycle_bootstrap_6572(id,completed_at) VALUES(1,?)`, formatTime(time.Now().UTC())); e != nil {
		return e
	}
	return tx.Commit()
}

// Resolves raw business rows and the durable control in one snapshot. A role
// approval must match the effective configured role, not a client assertion.
func readLifecycleToken6572(ctx context.Context, tx *sql.Tx, id string, owner common.Address, chainID string, role common.Hash) (lifecycleToken6572, error) {
	l := lifecycleToken6572{mode: "legacy", state: "legacy", reason: "legacy_policy"}
	t, e := scanFaucetToken(tx.QueryRowContext(ctx, `SELECT `+tokenColumns6572+` FROM faucet_tokens WHERE id=?`, id))
	if e != nil {
		return l, e
	}
	l.token = t
	if owner != (common.Address{}) && t.OwnerAddress != owner {
		return l, ErrNotFound
	}
	var regID, addr, contract string
	var held int
	e = tx.QueryRowContext(ctx, `SELECT registration_id,owner_address,token_contract,chain_id,authority_mechanism,approval_audit_id,identity_sha256,generation,state,held,updated_at FROM owner_lifecycle_tokens_6572 WHERE token_id=?`, id).Scan(&regID, &addr, &contract, &l.chainID, &l.mechanism, &l.auditID, &l.identity, &l.generation, &l.state, &held, &l.updated)
	if errors.Is(e, sql.ErrNoRows) {
		e = tx.QueryRowContext(ctx, `SELECT reason FROM owner_lifecycle_blocked_6572 WHERE token_id=?`, id).Scan(&l.reason)
		if errors.Is(e, sql.ErrNoRows) {
			l.effective = t.Enabled
			return l, nil
		}
		if e != nil {
			return l, e
		}
		l.mode = "blocked"
		l.state = "blocked"
		// Internal snapshot equality also protects negative economic reads.
		l.version = "sha256:" + lifecycleDigest6572("blocked-token/6572", t, l.reason)
		return l, nil
	}
	if e != nil {
		return l, e
	}
	l.mode = "managed"
	l.held = held == 1
	if l.generation <= 0 || held < 0 || held > 1 || addr != strings.ToLower(t.OwnerAddress.Hex()) || contract != strings.ToLower(t.Address.Hex()) || len(l.identity) != 64 {
		return l, errIntentIntegrity6572
	}
	if _, e = ownerintent.ParseTime(l.updated); e != nil {
		return l, errIntentIntegrity6572
	}
	switch l.state {
	case "preparation", "enabled", "owner_disabled", "resume_required", "blocked":
	default:
		return l, errIntentIntegrity6572
	}
	l.reg, e = scanTokenRegistration(tx.QueryRowContext(ctx, `SELECT `+registrationColumns6572+` FROM token_registrations WHERE id=?`, regID))
	if e != nil {
		return l, e
	}
	identity, ie := lifecycleIdentity6572(t, l.reg, l.chainID, l.mechanism, l.auditID)
	if ie != nil || identity != l.identity || l.chainID != chainID || l.mechanism != "owner()" && (role == (common.Hash{}) || l.mechanism != "access_control:"+role.Hex()) {
		l.state = "blocked"
		l.reason = "authority_conflict"
	} else if e = lifecycleUniqueIdentity6572(ctx, tx, t, l.reg); e != nil {
		if !errors.Is(e, errLifecycleAuthority6572) {
			return l, e
		}
		l.state = "blocked"
		l.reason = "authority_conflict"
	}
	l.listed, l.curation, e = lifecyclePublication6572(ctx, tx, t)
	if e != nil {
		if !errors.Is(e, errLifecycleAuthority6572) {
			return l, e
		}
		l.state = "blocked"
		l.reason = "registration_ineligible"
	}
	if l.curation == "suspended" {
		l.state = "blocked"
		l.reason = "publication_suspended"
	} else if !l.listed && l.state != "blocked" {
		l.state = "blocked"
		l.reason = "publication_withdrawn"
	}
	if l.state == "enabled" && !t.Enabled {
		l.state = "blocked"
		l.reason = "authority_conflict"
	}
	if l.state != "enabled" && l.state != "resume_required" && t.Enabled {
		l.state = "blocked"
		l.reason = "authority_conflict"
	}
	if l.state == "blocked" && l.reason == "legacy_policy" {
		l.reason = "registration_ineligible"
	}
	if l.state != "blocked" && l.held {
		l.state = "admin_hold"
		l.reason = "admin_hold"
	}
	l.eligible = l.state != "blocked" && !l.held
	l.effective = l.eligible && l.state == "enabled" && t.Enabled
	if l.eligible {
		switch l.state {
		case "preparation":
			l.reason = "eligible_for_preparation"
		default:
			l.reason = l.state
		}
	}
	// Version includes raw authorization, all relevant identity and lifecycle
	// fields, not mutable description/site or observation of balances.
	l.version = "sha256:" + lifecycleDigest6572("owner-token-version/6572", l.identity, identity, l.generation, l.state, l.held, t.Enabled, l.listed, l.curation, l.reason, formatTime(t.UpdatedAt), l.updated)
	return l, nil
}
func readLifecycleCampaign6572(ctx context.Context, tx *sql.Tx, id string, owner common.Address, chainID string, role common.Hash) (lifecycleCampaign6572, error) {
	var c lifecycleCampaign6572
	row, e := scanCampaign(tx.QueryRowContext(ctx, `SELECT `+campaignColumns6572+` FROM campaigns WHERE id=?`, id))
	if e != nil {
		return c, e
	}
	c.campaign = row
	if owner != (common.Address{}) && row.OwnerAddress != owner {
		return c, ErrNotFound
	}
	c.token, e = readLifecycleToken6572(ctx, tx, row.TokenID, owner, chainID, role)
	if e != nil {
		return c, e
	}
	if c.token.mode != "managed" {
		c.state = c.token.state
		c.reason = c.token.reason
		c.effective = c.token.effective && row.Enabled
		c.version = "sha256:" + lifecycleDigest6572("unmanaged-campaign/6572", c.token.version, row)
		return c, nil
	}
	var token, addr string
	var held int
	e = tx.QueryRowContext(ctx, `SELECT token_id,owner_address,generation,token_authorization_generation,state,held,updated_at FROM owner_lifecycle_campaigns_6572 WHERE campaign_id=?`, id).Scan(&token, &addr, &c.generation, &c.activationGeneration, &c.state, &held, &c.updated)
	if errors.Is(e, sql.ErrNoRows) {
		return c, errIntentIntegrity6572
	}
	if e != nil {
		return c, e
	}
	if token != row.TokenID || addr != strings.ToLower(row.OwnerAddress.Hex()) || row.OwnerAddress != c.token.token.OwnerAddress || c.generation <= 0 || c.activationGeneration < 0 || held < 0 || held > 1 {
		return c, errIntentIntegrity6572
	}
	if _, e = ownerintent.ParseTime(c.updated); e != nil {
		return c, errIntentIntegrity6572
	}
	switch c.state {
	case "draft", "enabled", "owner_disabled", "resume_required", "blocked":
	default:
		return c, errIntentIntegrity6572
	}
	c.held = held == 1 || c.token.held
	c.reason = c.state
	if c.token.state == "blocked" || c.state == "blocked" {
		c.state = "blocked"
		c.reason = c.token.reason
		if c.token.state != "blocked" {
			c.reason = "registration_ineligible"
		}
	} else if c.held {
		c.state = "admin_hold"
		c.reason = "admin_hold"
	} else if c.state == "enabled" && (c.activationGeneration != c.token.generation || !c.token.effective) {
		c.state = "resume_required"
		c.reason = "resume_required"
	} else if c.state == "enabled" && !row.Enabled {
		c.state = "blocked"
		c.reason = "authority_conflict"
	}
	c.eligible = c.token.eligible && !c.held && c.state != "blocked"
	c.effective = c.eligible && c.token.effective && row.Enabled && c.state == "enabled" && c.activationGeneration == c.token.generation
	if c.eligible && !c.token.effective && c.state == "draft" {
		c.reason = "token_distribution_disabled"
	}
	if c.eligible && c.state == "draft" && c.token.effective {
		c.reason = "eligible_for_activation"
	}
	c.version = "sha256:" + lifecycleDigest6572("owner-campaign-version/6572", c.token.version, row, c.generation, c.activationGeneration, c.state, c.held, c.updated)
	return c, nil
}

func (l lifecycleToken6572) projection() map[string]any {
	out := map[string]any{"version": "6572", "mode": l.mode, "state": l.state, "reason": l.reason}
	if l.mode != "managed" {
		return out
	}
	a, b, e := lifecycleMoney6572(l.token)
	if e != nil || l.reg.ID == "" {
		return map[string]any{"version": "6572", "mode": "blocked", "state": "blocked", "reason": "registration_ineligible"}
	}
	for k, v := range map[string]any{"resource_version": l.version, "registration_id": l.reg.ID, "chain_id": l.chainID, "token_id": l.token.ID, "token_contract": strings.ToLower(l.token.Address.Hex()), "owner_address": strings.ToLower(l.token.OwnerAddress.Hex()), "token_type": "erc20", "decimals": l.token.Decimals, "amount_wei": a, "daily_budget_wei": b, "distribution_authorized": l.token.Enabled, "distribution_enabled": l.effective, "administrative_hold": l.held, "requires_reactivation": l.held || l.state == "resume_required", "can_create_draft": l.eligible, "can_request_enable": l.eligible && !l.effective, "can_request_disable": l.token.Enabled && !l.runtimeUnavailable} {
		out[k] = v
	}
	return out
}
func (c lifecycleCampaign6572) projection() map[string]any {
	out := map[string]any{"version": "6572", "mode": c.token.mode, "state": c.state, "reason": c.reason}
	if c.token.mode != "managed" {
		return out
	}
	a, b, e := lifecycleMoney6572(c.token.token)
	if e != nil || c.campaign.BudgetWei == nil {
		return map[string]any{"version": "6572", "mode": "blocked", "state": "blocked", "reason": "registration_ineligible"}
	}
	for k, v := range map[string]any{"resource_version": c.version, "token_resource_version": c.token.version, "campaign_id": c.campaign.ID, "registration_id": c.token.reg.ID, "token_id": c.token.token.ID, "token_contract": strings.ToLower(c.token.token.Address.Hex()), "owner_address": strings.ToLower(c.campaign.OwnerAddress.Hex()), "chain_id": c.token.chainID, "token_type": "erc20", "decimals": c.token.token.Decimals, "per_claim_wei": a, "daily_budget_wei": b, "budget_wei": c.campaign.BudgetWei.String(), "campaign_authorized": c.campaign.Enabled, "campaign_enabled": c.effective, "distribution_enabled": c.token.effective, "administrative_hold": c.held, "requires_reactivation": c.held || c.state == "resume_required", "can_edit_draft": c.eligible && !c.campaign.Enabled, "can_fund": c.eligible, "can_request_enable": c.eligible && c.token.effective && !c.effective, "can_request_disable": c.campaign.Enabled && !c.runtimeUnavailable} {
		out[k] = v
	}
	return out
}
