package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"

	"github.com/ethereum/go-ethereum/common"
)

func managedRuntimeFixture6572() lifecycleRuntime6572 {
	return lifecycleRuntime6572{audience: "https://faucet.fixture.invalid", chainID: 31337, distributor: common.HexToAddress("0x3333333333333333333333333333333333333333"), confirmations: 3}
}
func managedIntentFixture6572(t *testing.T, r lifecycleRuntime6572, l lifecycleToken6572, op, id, key string) ownerintent.Intent {
	t.Helper()
	i := intentFixture6572(t, op)
	a, b, e := lifecycleMoney6572(l.token)
	if e != nil {
		t.Fatal(e)
	}
	for k, v := range map[string]string{"audience": r.audience, "chain_id": r.chain(), "owner_address": strings.ToLower(l.token.OwnerAddress.Hex()), "token_id": l.token.ID, "registration_id": l.reg.ID, "token_contract": strings.ToLower(l.token.Address.Hex()), "amount_wei": a, "daily_budget_wei": b, "resource_id": id, "request_key": key} {
		i[k] = v
	}
	if _, ok := i["expected_token_version"]; ok {
		i["expected_token_version"] = l.version
	}
	return i
}
func issueManagedFixture6572(t *testing.T, s *Store, r lifecycleRuntime6572, i ownerintent.Intent, proof string) (ownerintent.Challenge, error) {
	t.Helper()
	id, sig := genericIntentProof6572(t, s, i, proof)
	return s.issueManagedIntent6572(context.Background(), r, common.HexToAddress(i["owner_address"]), id, sig, i)
}
func readManagedCampaignFixture6572(t *testing.T, s *Store, r lifecycleRuntime6572, id string, owner common.Address) lifecycleCampaign6572 {
	t.Helper()
	ctx := context.Background()
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	c, e := r.campaign(ctx, tx, id, owner)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func createManagedDraftFixture6572(t *testing.T, s *Store, r lifecycleRuntime6572, l lifecycleToken6572, id string) ownerintent.Intent {
	t.Helper()
	i := managedIntentFixture6572(t, r, l, "campaign_create", id, "create-"+id)
	ch, e := issueManagedFixture6572(t, s, r, i, "generic-create-"+id)
	if e != nil {
		t.Fatal(e)
	}
	res, e := s.executeManagedDraft6572(context.Background(), r, l.token.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), i)
	if e != nil || res.auditID <= 0 || !validIntentVersion6572(res.resultVersion) {
		t.Fatalf("create: %+v %v", res, e)
	}
	return i
}
func TestIter6572LifecycleDraftIntentAndReceipt(t *testing.T) {
	ctx := context.Background()
	s, path, e := openDurableTestFixture6568_1(t, "managed-draft.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	reg := createManagedApproval6572(t, s, "managed-draft-token", common.HexToAddress("0x1234"))
	if e = s.bootstrapLifecycle6572(ctx); e != nil {
		t.Fatal(e)
	}
	l := readManagedTokenFixture6572(t, s, reg.TokenID, reg.OwnerAddress)
	r := managedRuntimeFixture6572()
	i := createManagedDraftFixture6572(t, s, r, l, "managed-draft")
	c := readManagedCampaignFixture6572(t, s, r, i["resource_id"], reg.OwnerAddress)
	if c.campaign.Enabled || c.effective || !c.eligible || c.state != "draft" || c.campaign.BudgetWei.String() != i["budget_wei"] {
		t.Fatal(c.projection())
	}
	receipt, e := s.readManagedOperation6572(ctx, r, reg.OwnerAddress, i["request_key"])
	if e != nil || receipt["status"] != "committed" || receipt["result_version"] != c.version {
		t.Fatal(receipt, e)
	}
	p, e := s.managedFundingPolicy6572(ctx, r, reg.OwnerAddress, c.campaign.ID)
	if e != nil || !p.CanCreditERC20 || !p.CanCreditSCV || p.PolicyID == "" {
		t.Fatal(p, e)
	}
	update := managedIntentFixture6572(t, r, l, "campaign_update", c.campaign.ID, "edit-draft")
	update["expected_version"] = c.version
	update["expected_updated_at"] = formatTime(c.campaign.UpdatedAt)
	ch, e := issueManagedFixture6572(t, s, r, update, "generic-edit")
	if e != nil {
		t.Fatal(e)
	}
	changed := update.Clone()
	changed["name"] = "altered"
	if _, e = s.executeManagedDraft6572(ctx, r, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), changed); !errors.Is(e, ownerintent.ErrInvalidProof) {
		t.Fatal("body mismatch", e)
	}
	if _, e = s.executeManagedDraft6572(ctx, r, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), update); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	c2 := readManagedCampaignFixture6572(t, s, r, c.campaign.ID, reg.OwnerAddress)
	if c2.campaign.Name != update["name"] || c2.campaign.BudgetWei.String() != update["budget_wei"] || c2.version == c.version || c2.campaign.Enabled || c2.generation != c.generation {
		t.Fatal(c2.projection())
	}
	receipt, e = s.readManagedOperation6572(ctx, r, reg.OwnerAddress, i["request_key"])
	if e != nil || receipt["status"] != "superseded" || receipt["current_version"] != c2.version {
		t.Fatal(receipt, e)
	}
	receipt, e = s.readManagedOperation6572(ctx, r, reg.OwnerAddress, update["request_key"])
	if e != nil || receipt["status"] != "committed" {
		t.Fatal(receipt, e)
	}
	if _, e = s.executeManagedDraft6572(ctx, r, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), update); !errors.Is(e, ownerintent.ErrInvalidProof) {
		t.Fatal("replay", e)
	}
	update["request_key"] = "stale-edit"
	if _, e = issueManagedFixture6572(t, s, r, update, "generic-stale"); !errors.Is(e, errLifecycleVersion6572) {
		t.Fatal("stale", e)
	}
	var n int
	if e = s.db.QueryRow(`SELECT COUNT(*) FROM owner_campaign_funding_deposits_6562 WHERE campaign_id=?`, c.campaign.ID).Scan(&n); e != nil || n != 0 {
		t.Fatal("invented credit", n, e)
	}
}

func TestIter6572LifecycleAdminHoldRelease(t *testing.T) {
	ctx := context.Background()
	s, _, e := openDurableTestFixture6568_1(t, "managed-hold.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	reg := createManagedApproval6572(t, s, "managed-hold-token", common.HexToAddress("0x1234"))
	if e = s.bootstrapLifecycle6572(ctx); e != nil {
		t.Fatal(e)
	}
	l := readManagedTokenFixture6572(t, s, reg.TokenID, reg.OwnerAddress)
	r := managedRuntimeFixture6572()
	createManagedDraftFixture6572(t, s, r, l, "hold-campaign")
	c := readManagedCampaignFixture6572(t, s, r, "hold-campaign", reg.OwnerAddress)
	p, e := s.managedFundingPolicy6572(ctx, r, reg.OwnerAddress, c.campaign.ID)
	if e != nil || p.PolicyID == "" {
		t.Fatal(p, e)
	}
	update := managedIntentFixture6572(t, r, l, "campaign_update", c.campaign.ID, "edit-before-hold")
	update["expected_version"] = c.version
	update["expected_updated_at"] = formatTime(c.campaign.UpdatedAt)
	ch, e := issueManagedFixture6572(t, s, r, update, "generic-before-hold")
	if e != nil {
		t.Fatal(e)
	}
	req := lifecycleAdminRequest6572{Action: "hold", Reason: "fixture operational restriction", RequestKey: "admin-hold", ExpectedVersion: l.version}
	held, e := s.applyManagedAdminState6572(ctx, r, "fixture-admin", "token", l.token.ID, req)
	if e != nil || held["held"] != true || held["requires_reactivation"] != true || held["replayed"] != false {
		t.Fatal(held, e)
	}
	replay, e := s.applyManagedAdminState6572(ctx, r, "fixture-admin", "token", l.token.ID, req)
	if e != nil || replay["audit_id"] != held["audit_id"] || replay["replayed"] != true {
		t.Fatal(replay, e)
	}
	if _, e = s.executeManagedDraft6572(ctx, r, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), update); !errors.Is(e, ownerintent.ErrLifecycleBlocked) {
		t.Fatal("stale intent survived hold", e)
	}
	c2 := readManagedCampaignFixture6572(t, s, r, c.campaign.ID, reg.OwnerAddress)
	if !c2.held || c2.eligible || c2.effective || c2.version == c.version || c2.generation <= c.generation {
		t.Fatal(c2.projection())
	}
	negative, e := s.managedFundingPolicy6572(ctx, r, reg.OwnerAddress, c.campaign.ID)
	if e != nil || negative.CanCreditERC20 || negative.CanCreditSCV || negative.PolicyID != "" {
		t.Fatal(negative, e)
	}
	req2 := lifecycleAdminRequest6572{Action: "release", Reason: "fixture restriction resolved", RequestKey: "admin-release", ExpectedVersion: held["resource_version"].(string)}
	released, e := s.applyManagedAdminState6572(ctx, r, "fixture-admin", "token", l.token.ID, req2)
	if e != nil || released["held"] != false || released["requires_reactivation"] != true {
		t.Fatal(released, e)
	}
	c3 := readManagedCampaignFixture6572(t, s, r, c.campaign.ID, reg.OwnerAddress)
	if c3.state != "resume_required" || !c3.eligible || c3.effective || c3.token.effective || c3.generation <= c2.generation {
		t.Fatal(c3.projection())
	}
	positive, e := s.managedFundingPolicy6572(ctx, r, reg.OwnerAddress, c.campaign.ID)
	if e != nil || !positive.CanCreditERC20 || positive.Revision == p.Revision || positive.PolicyID == p.PolicyID {
		t.Fatal(positive, e)
	}
	if _, e = s.applyManagedAdminState6572(ctx, r, "fixture-admin", "token", l.token.ID, req); !errors.Is(e, errLifecycleVersion6572) {
		t.Fatal("old receipt reactivated hold", e)
	}
	var n int
	if e = s.db.QueryRow(`SELECT COUNT(*) FROM owner_lifecycle_admin_receipts_6572`).Scan(&n); e != nil || n != 2 {
		t.Fatal(n, e)
	}
}
