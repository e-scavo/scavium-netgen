package ownerintent

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"time"
)

var ErrPolicyStale = errors.New("funding_policy_stale")
var ErrOriginPolicyUnavailable = errors.New("funding_origin_policy_unavailable")
var ErrPolicyRecipientChanged = errors.New("funding_policy_recipient_changed")
var ErrAttributionConflict = errors.New("funding_deposit_attribution_conflict")
var ErrLifecycleBlocked = errors.New("owner_lifecycle_blocked")

// PolicyIdentity is trusted server state, not an HTTP request DTO. Its
// caller must reconstruct it from the authorized SQLite snapshot plus the
// configured chain and custodian. Revisions intentionally exclude balance,
// cosmetic metadata, and the campaign's mutable budget.
type PolicyIdentity struct {
	ChainID            string `json:"chain_id"`
	OwnerAddress       string `json:"owner_address"`
	CampaignID         string `json:"campaign_id"`
	TokenID            string `json:"token_id"`
	RegistrationID     string `json:"registration_id"`
	TokenContract      string `json:"token_contract"`
	TokenType          string `json:"token_type"`
	Decimals           string `json:"decimals"`
	AmountWei          string `json:"amount_wei"`
	DailyBudgetWei     string `json:"daily_budget_wei"`
	ERC20Recipient     string `json:"erc20_recipient"`
	SCVRecipient       string `json:"scv_recipient"`
	Confirmations      uint64 `json:"min_canonical_confirmations"`
	TokenGeneration    string `json:"token_generation"`
	CampaignGeneration string `json:"campaign_generation"`
	Eligible           bool   `json:"eligible"`
}

func (p PolicyIdentity) common() Intent {
	return Intent{"chain_id": p.ChainID, "owner_address": p.OwnerAddress, "token_id": p.TokenID, "registration_id": p.RegistrationID, "token_contract": p.TokenContract, "token_type": p.TokenType, "decimals": p.Decimals, "amount_wei": p.AmountWei, "daily_budget_wei": p.DailyBudgetWei}
}
func (p PolicyIdentity) Validate() error {
	if !validAddress(p.OwnerAddress) || !validAddress(p.TokenContract) || !validAddress(p.ERC20Recipient) || !validAddress(p.SCVRecipient) || !idPattern.MatchString(p.CampaignID) || !idPattern.MatchString(p.TokenID) || !idPattern.MatchString(p.RegistrationID) || p.TokenType != "erc20" || p.Confirmations == 0 || p.Confirmations > (1<<53)-1 {
		return ErrInvalidIntent
	}
	for k, v := range map[string]string{"chain": p.ChainID, "decimals": p.Decimals, "amount": p.AmountWei, "daily": p.DailyBudgetWei, "token generation": p.TokenGeneration, "campaign generation": p.CampaignGeneration} {
		n, ok := decimal(v)
		if !ok || (k != "decimals" && k != "daily" && n.Sign() == 0) || k == "decimals" && n.BitLen() > 8 {
			return ErrInvalidIntent
		}
	}
	return nil
}
func (p PolicyIdentity) Revision() (string, error) {
	if e := p.Validate(); e != nil {
		return "", e
	}
	i := p.common()
	i["protocol"] = "scavium-faucet-managed-deposit-policy/6572"
	i["campaign_id"] = p.CampaignID
	i["erc20_recipient"] = p.ERC20Recipient
	i["scv_recipient"] = p.SCVRecipient
	i["confirmations"] = strconv.FormatUint(p.Confirmations, 10)
	i["token_generation"] = p.TokenGeneration
	i["campaign_generation"] = p.CampaignGeneration
	i["eligible"] = strconv.FormatBool(p.Eligible)
	return fmt.Sprintf("sha256:%x", sha256.Sum256(lp1(i))), nil
}

// Policy6572 preserves the exact positive/negative 6564 wire shape, with
// policy_id and issued_at present ONLY for a persisted positive managed
// policy. This is separate from the immutable historical 6564 contract.
type Policy6572 struct {
	ChainID                   string `json:"chain_id"`
	CampaignID                string `json:"campaign_id"`
	TokenID                   string `json:"token_id"`
	TokenContract             string `json:"token_contract"`
	ERC20Recipient            string `json:"erc20_recipient"`
	SCVRecipient              string `json:"scv_recipient"`
	MinCanonicalConfirmations uint64 `json:"min_canonical_confirmations"`
	CanCreditERC20            bool   `json:"can_credit_erc20"`
	CanCreditSCV              bool   `json:"can_credit_scv"`
	DirectTransfersOnly       bool   `json:"direct_transfers_only"`
	Revision                  string `json:"revision"`
	ExpiresAt                 string `json:"expires_at"`
	PolicyID                  string `json:"policy_id,omitempty"`
	IssuedAt                  string `json:"issued_at,omitempty"`
}

// PolicyRecord contains internal provenance, not another ledger balance.
type PolicyRecord struct {
	Identity PolicyIdentity `json:"identity"`
	Policy   Policy6572     `json:"policy"`
}

func NewPolicyRecord(p PolicyIdentity, now time.Time) (PolicyRecord, error) {
	rev, e := p.Revision()
	if e != nil {
		return PolicyRecord{}, e
	}
	now = now.UTC()
	w := Policy6572{ChainID: p.ChainID, CampaignID: p.CampaignID, TokenID: p.TokenID, TokenContract: p.TokenContract, ERC20Recipient: p.ERC20Recipient, SCVRecipient: p.SCVRecipient, MinCanonicalConfirmations: p.Confirmations, CanCreditERC20: p.Eligible, CanCreditSCV: p.Eligible, DirectTransfersOnly: true, Revision: rev, ExpiresAt: now.Add(TTL).Format(time.RFC3339Nano)}
	if p.Eligible {
		id, e := randomHex(16)
		if e != nil {
			return PolicyRecord{}, e
		}
		w.PolicyID = "pol_" + id
		w.IssuedAt = now.Format(time.RFC3339Nano)
	}
	return PolicyRecord{Identity: p, Policy: w}, nil
}
func (r PolicyRecord) ValidatePositive() error {
	p := r.Identity
	w := r.Policy
	rev, e := p.Revision()
	if e != nil || !p.Eligible || !w.CanCreditERC20 || !w.CanCreditSCV || !w.DirectTransfersOnly || !policyPattern.MatchString(w.PolicyID) || w.Revision != rev || p.ChainID != w.ChainID || p.CampaignID != w.CampaignID || p.TokenID != w.TokenID || p.TokenContract != w.TokenContract || p.ERC20Recipient != w.ERC20Recipient || p.SCVRecipient != w.SCVRecipient || p.Confirmations != w.MinCanonicalConfirmations {
		return ErrInvalidIntent
	}
	issued, e := ParseTime(w.IssuedAt)
	end, f := ParseTime(w.ExpiresAt)
	if e != nil || f != nil || !end.Equal(issued.Add(TTL)) {
		return ErrInvalidIntent
	}
	return nil
}

// ValidatePolicyPair verifies durable origin/current evidence and the exact
// signed intent against live server identity. This does not inspect a tx or
// credit it. VerifyDeposit and the writer's final canonical check remain
// independently mandatory. A successful result returns the required depth.
func ValidatePolicyPair(origin, current PolicyRecord, live PolicyIdentity, i Intent, now time.Time) (uint64, error) {
	if i.Validate() != nil || i["operation"] != "funding_deposit" || live.Validate() != nil {
		return 0, ErrInvalidIntent
	}
	if origin.ValidatePositive() != nil {
		return 0, ErrOriginPolicyUnavailable
	}
	if current.ValidatePositive() != nil {
		return 0, ErrPolicyStale
	}
	if !live.Eligible {
		return 0, ErrLifecycleBlocked
	}
	a, b := origin.Identity, current.Identity
	w := current.Policy
	if a.ERC20Recipient != b.ERC20Recipient || a.SCVRecipient != b.SCVRecipient || b.ERC20Recipient != live.ERC20Recipient || b.SCVRecipient != live.SCVRecipient {
		return 0, ErrPolicyRecipientChanged
	}
	for k, v := range a.common() {
		if b.common()[k] != v || live.common()[k] != v || i[k] != v {
			return 0, ErrAttributionConflict
		}
	}
	if a.CampaignID != b.CampaignID || b.CampaignID != live.CampaignID || i["resource_id"] != live.CampaignID {
		return 0, ErrAttributionConflict
	}
	if origin.Policy.PolicyID != i["origin_policy_id"] || w.PolicyID != i["policy_id"] || w.Revision != i["policy_revision"] || w.ExpiresAt != i["policy_expires_at"] || w.ERC20Recipient != i["erc20_recipient"] || w.SCVRecipient != i["scv_recipient"] || strconv.FormatUint(w.MinCanonicalConfirmations, 10) != i["min_canonical_confirmations"] {
		return 0, ErrPolicyStale
	}
	expected, e := live.Revision()
	if e != nil || expected != w.Revision {
		return 0, ErrPolicyStale
	}
	originAt, _ := ParseTime(origin.Policy.IssuedAt)
	start, _ := ParseTime(w.IssuedAt)
	end, _ := ParseTime(w.ExpiresAt)
	if originAt.After(start) || now.Before(start) || !now.Before(end) {
		return 0, ErrPolicyStale
	}
	depth := max(a.Confirmations, b.Confirmations, live.Confirmations)
	return depth, nil
}
