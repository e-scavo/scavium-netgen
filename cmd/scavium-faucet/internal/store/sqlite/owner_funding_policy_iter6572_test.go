package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"
)

func policyIdentityFixture6572(i ownerintent.Intent) ownerintent.PolicyIdentity {
	return ownerintent.PolicyIdentity{ChainID: i["chain_id"], OwnerAddress: i["owner_address"], CampaignID: i["resource_id"], TokenID: i["token_id"], RegistrationID: i["registration_id"], TokenContract: i["token_contract"], TokenType: i["token_type"], Decimals: i["decimals"], AmountWei: i["amount_wei"], DailyBudgetWei: i["daily_budget_wei"], ERC20Recipient: i["erc20_recipient"], SCVRecipient: i["scv_recipient"], Confirmations: 8, TokenGeneration: "1", CampaignGeneration: "1", Eligible: true}
}
func intentWithPolicies6572(i ownerintent.Intent, origin, current ownerintent.Policy6572) ownerintent.Intent {
	i = i.Clone()
	i["origin_policy_id"] = origin.PolicyID
	i["policy_id"] = current.PolicyID
	i["policy_revision"] = current.Revision
	i["policy_expires_at"] = current.ExpiresAt
	i["erc20_recipient"] = current.ERC20Recipient
	i["scv_recipient"] = current.SCVRecipient
	i["min_canonical_confirmations"] = strconv.FormatUint(current.MinCanonicalConfirmations, 10)
	return i
}
func TestIter6572PolicyDurableOriginCurrent(t *testing.T) {
	ctx := context.Background()
	s, path, e := openDurableTestFixture6568_1(t, "policies.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	i := intentFixture6572(t, "deposit_erc20_original")
	live := policyIdentityFixture6572(i)
	resolve := func(context.Context, *sql.Tx) (ownerintent.PolicyIdentity, error) { return live, nil }
	origin, e := s.issueFundingPolicy6572(ctx, live, resolve)
	if e != nil || !origin.CanCreditERC20 || origin.PolicyID == "" {
		t.Fatal(origin, e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	live.TokenGeneration = "2"
	live.Eligible = false
	denied, e := s.issueFundingPolicy6572(ctx, live, resolve)
	if e != nil || denied.CanCreditERC20 || denied.CanCreditSCV || denied.PolicyID != "" || denied.IssuedAt != "" {
		t.Fatal(denied, e)
	}
	var n int
	if e = s.db.QueryRow(`SELECT COUNT(*) FROM owner_funding_policies_6572`).Scan(&n); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	tx, e := s.beginIntentWriter6572(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = checkFundingPolicyPair6572(ctx, tx, intentWithPolicies6572(i, origin, origin), live); !errors.Is(e, ownerintent.ErrLifecycleBlocked) {
		t.Fatal("hold", e)
	}
	tx.Rollback()
	// Release + policy renewal must keep historical attribution and the maximum
	// confirmation depth. A change of generation does not migrate any funds.
	live.TokenGeneration = "3"
	live.Eligible = true
	live.Confirmations = 2
	current, e := s.issueFundingPolicy6572(ctx, live, resolve)
	if e != nil || current.PolicyID == origin.PolicyID || current.Revision == origin.Revision {
		t.Fatal(current, e)
	}
	renewed := intentWithPolicies6572(i, origin, current)
	old := intentWithPolicies6572(i, origin, origin)
	a, b, _ := old.Digests()
	c, d, _ := renewed.Digests()
	if a != c || b == d {
		t.Fatal("renewal changed logical digest")
	}
	tx, e = s.beginIntentWriter6572(ctx)
	if e != nil {
		t.Fatal(e)
	}
	depth, e := checkFundingPolicyPair6572(ctx, tx, renewed, live)
	if e != nil || depth != 8 {
		t.Fatal(depth, e)
	}
	// Neither a stale snapshot nor a client-supplied expiry can create a valid
	// instruction; persisted fields must match exactly.
	changed := renewed.Clone()
	changed["policy_expires_at"] = time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano)
	if _, e = checkFundingPolicyPair6572(ctx, tx, changed, live); !errors.Is(e, ownerintent.ErrPolicyStale) {
		t.Fatal(e)
	}
	changed = renewed.Clone()
	changed["origin_policy_id"] = "pol_" + strings.Repeat("d", 32)
	if _, e = checkFundingPolicyPair6572(ctx, tx, changed, live); !errors.Is(e, ownerintent.ErrOriginPolicyUnavailable) {
		t.Fatal(e)
	}
	tx.Rollback()
	stale := live
	live.CampaignGeneration = "2"
	if _, e = s.issueFundingPolicy6572(ctx, stale, resolve); !errors.Is(e, ownerintent.ErrPolicyStale) {
		t.Fatal("stale observation", e)
	}
	live.ERC20Recipient = "0x1111111111111111111111111111111111111111"
	live.SCVRecipient = live.ERC20Recipient
	rotated, e := s.issueFundingPolicy6572(ctx, live, resolve)
	if e != nil {
		t.Fatal(e)
	}
	tx, e = s.beginIntentWriter6572(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = checkFundingPolicyPair6572(ctx, tx, intentWithPolicies6572(i, origin, rotated), live); !errors.Is(e, ownerintent.ErrPolicyRecipientChanged) {
		t.Fatal("rotation", e)
	}
	tx.Rollback()
	for _, q := range []string{`UPDATE owner_funding_policies_6572 SET revision='bad' WHERE policy_id=?`, `DELETE FROM owner_funding_policies_6572 WHERE policy_id=?`, `INSERT OR REPLACE INTO owner_funding_policies_6572 SELECT * FROM owner_funding_policies_6572 WHERE policy_id=?`} {
		if _, e = s.db.Exec(q, origin.PolicyID); e == nil {
			t.Fatal("mutable history", q)
		}
	}
}
func TestIter6572PolicyExpiredOriginAndAttribution(t *testing.T) {
	i := intentFixture6572(t, "deposit_scv")
	live := policyIdentityFixture6572(i)
	now := time.Now().UTC()
	origin, e := ownerintent.NewPolicyRecord(live, now.Add(-3*time.Minute))
	if e != nil {
		t.Fatal(e)
	}
	live.TokenGeneration = "2"
	live.Confirmations = 16
	current, e := ownerintent.NewPolicyRecord(live, now.Add(-time.Second))
	if e != nil {
		t.Fatal(e)
	}
	i = intentWithPolicies6572(i, origin.Policy, current.Policy)
	if d, e := ownerintent.ValidatePolicyPair(origin, current, live, i, now); e != nil || d != 16 {
		t.Fatal(d, e)
	}
	if _, e = ownerintent.ValidatePolicyPair(origin, current, live, i, now.Add(2*time.Minute)); !errors.Is(e, ownerintent.ErrPolicyStale) {
		t.Fatal("expired current", e)
	}
	changed := i.Clone()
	changed["resource_id"] = "another-campaign"
	if _, e = ownerintent.ValidatePolicyPair(origin, current, live, changed, now); !errors.Is(e, ownerintent.ErrAttributionConflict) {
		t.Fatal("attribution", e)
	}
	changed = i.Clone()
	changed["amount_wei"] = "9007199254740993000000000000"
	if _, e = ownerintent.ValidatePolicyPair(origin, current, live, changed, now); !errors.Is(e, ownerintent.ErrAttributionConflict) {
		t.Fatal("economy", e)
	}
}
