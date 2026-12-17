package sqlite

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"

	"github.com/ethereum/go-ethereum/common"
)

// A single acceptance path through existing production writers, real SQLite,
// signed synthetic owner intents and canonical RPC fixtures. No broadcast or
// external network. No credit inserted directly into the database.
func TestIter6573ManagedTransversalLifecycle(t *testing.T) {
	ctx := context.Background()
	s, path, err := openDurableTestFixture6568_1(t, "managed-transversal.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	reg := createManagedApproval6572(t, s, "managed-transversal-token", common.HexToAddress("0x1234"))
	if err = s.bootstrapLifecycle6572(ctx); err != nil {
		t.Fatal(err)
	}
	r := managedRuntimeFixture6572()
	if err = s.setLifecycleRuntime6572(ctx, &r); err != nil {
		t.Fatal(err)
	}
	r.bound = true
	const campaign = "managed-transversal-campaign"
	token := func() lifecycleToken6572 { return readManagedTokenFixture6572(t, s, reg.TokenID, reg.OwnerAddress) }
	camp := func() lifecycleCampaign6572 {
		return readManagedCampaignFixture6572(t, s, r, campaign, reg.OwnerAddress)
	}
	createManagedDraftFixture6572(t, s, r, token(), campaign)
	rpc := &managedRPCFixture6572{owner: reg.OwnerAddress, distributor: r.distributor, native: big.NewInt(900000000), token: big.NewInt(2000000000000000000), head: 100}
	p := funding.NewProcessor(s, rpc, rpc, r.distributor, r.chainID, r.confirmations, big.NewInt(1000))
	read := func() map[string]any {
		t.Helper()
		v, e := s.readManagedFunding6572(ctx, r, p, reg.OwnerAddress, campaign)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	nonce := uint64(0)
	deposit := func(asset string, amount int64) {
		t.Helper()
		nonce++
		policy := read()["deposit_policy"].(ownerintent.Policy6572)
		rpc.setDeposit(t, reg.Address, asset, big.NewInt(amount), nonce)
		i := managedDepositFixture6572(t, r, token(), camp(), rpc, policy, policy.PolicyID, asset)
		ch, e := issueManagedFixture6572(t, s, r, i, "generic-"+i["request_key"])
		if e != nil {
			t.Fatal(e)
		}
		res, e := s.executeManagedDeposit6572(ctx, r, p, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), i)
		if e != nil || res.depositHash != i["tx_hash"] {
			t.Fatal(res, e)
		}
	}
	apply := func(i ownerintent.Intent, activate bool) {
		t.Helper()
		ch, e := issueManagedFixture6572(t, s, r, i, "generic-"+i["request_key"])
		if e != nil {
			t.Fatal(i["operation"], e)
		}
		var res intentResult6572
		if activate {
			res, e = s.executeManagedActivation6572(ctx, r, p, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), i)
		} else {
			res, e = s.executeManagedDraft6572(ctx, r, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), i)
		}
		if e != nil || res.auditID <= 0 {
			t.Fatal(i["operation"], res, e)
		}
	}
	enableToken := func(key string) {
		t.Helper()
		l, c := token(), camp()
		i := managedIntentFixture6572(t, r, l, "token_enable_verified", l.token.ID, key)
		i["expected_version"], i["campaign_id"], i["expected_campaign_version"] = l.version, campaign, c.version
		apply(i, true)
		if !token().effective || camp().effective {
			t.Fatal("token activation must not activate campaign")
		}
	}
	enableCampaign := func(key string) {
		t.Helper()
		i := managedIntentFixture6572(t, r, token(), "campaign_enable_verified", campaign, key)
		i["expected_version"] = camp().version
		apply(i, true)
		if !camp().effective {
			t.Fatal("campaign not effective")
		}
	}
	disable := func(kind, key string) {
		t.Helper()
		l, c := token(), camp()
		id, version := l.token.ID, l.version
		if kind == "campaign" {
			id, version = campaign, c.version
		}
		i := managedIntentFixture6572(t, r, l, kind+"_disable", id, key)
		i["expected_version"] = version
		apply(i, false)
		if camp().effective || (kind == "token" && token().effective) {
			t.Fatal("disable not effective")
		}
	}
	moderate := func(action string) domain.CatalogToken6569 {
		t.Helper()
		old, e := s.PublicationByID6569(ctx, reg.TokenID)
		if e != nil {
			t.Fatal(e)
		}
		v, e := s.ModeratePublication6569(ctx, reg.TokenID, action, "fixture-admin", old.UpdatedAt)
		if e != nil {
			t.Fatal(action, e)
		}
		return v
	}
	adminChange := func(kind, action, key string) {
		t.Helper()
		id, version := reg.TokenID, token().version
		if kind == "campaign" {
			id, version = campaign, camp().version
		}
		v, e := s.applyManagedAdminState6572(ctx, r, "fixture-admin", kind, id, lifecycleAdminRequest6572{Action: action, Reason: "transversal fixture", RequestKey: key, ExpectedVersion: version})
		if e != nil || v["requires_reactivation"] != true {
			t.Fatal(v, e)
		}
	}
	deposit("erc20", 1000000000000000000)
	deposit("scv", 300000000)
	if v := read(); v["affordable_claims"] != "1" {
		t.Fatal(v)
	}
	enableToken("enable-initial-token")
	enableCampaign("enable-initial-campaign")
	// Recharge while enabled; cumulative funding and capacity are increased
	// exactly once, without changing token or campaign authorization.
	deposit("erc20", 1000000000000000000)
	deposit("scv", 300000000)
	if v := read(); v["token_credited_wei"] != "2000000000000000000" || v["gas_credited_wei"] != "600000000" || v["affordable_claims"] != "2" || v["solvent"] != true {
		t.Fatal(v)
	}
	if !token().effective || !camp().effective {
		t.Fatal("recharge changed authorization")
	}
	// An explicit campaign hold survives an inherited token hold and release.
	adminChange("token", "hold", "admin-parent-hold")
	adminChange("campaign", "hold", "admin-child-hold")
	if token().effective || camp().effective || !camp().held {
		t.Fatal("hold did not block distribution")
	}
	adminChange("token", "release", "admin-parent-release")
	if token().effective || camp().effective || !camp().held {
		t.Fatal("release bypassed explicit child hold")
	}
	adminChange("campaign", "release", "admin-child-release")
	if camp().held || token().effective || camp().effective {
		t.Fatal("release automatically activated")
	}
	enableToken("enable-after-hold-token")
	enableCampaign("enable-after-hold-campaign")
	// Active managed publication may be curated, but cannot be suspended while
	// raw distribution is authorized. Hold remains the immediate admin stop.
	if v := moderate("curate"); v.CurationStatus != "curated" || !v.Published || !v.DistributionEnabled {
		t.Fatal(v)
	}
	old, e := s.PublicationByID6569(ctx, reg.TokenID)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.ModeratePublication6569(ctx, reg.TokenID, "suspend", "fixture-admin", old.UpdatedAt); !errors.Is(e, domain.ErrOwnerResourceConflict6569) {
		t.Fatal("suspension while authorized", e)
	}
	disable("campaign", "owner-disable-campaign")
	if !token().effective {
		t.Fatal("campaign disable changed token")
	}
	// Edit the disabled campaign and require actual private-scope membership.
	edit := func(scope, key string) {
		t.Helper()
		l, c := token(), camp()
		i := managedIntentFixture6572(t, r, l, "campaign_update", campaign, key)
		i["expected_version"], i["expected_updated_at"], i["scope"], i["name"], i["budget_wei"] = c.version, formatTime(c.campaign.UpdatedAt), scope, "Managed transversal edited", "2000000000000000000"
		apply(i, false)
		if string(camp().campaign.Scope) != scope || camp().effective {
			t.Fatal(camp().projection())
		}
	}
	edit("invite", "edit-invite")
	noAudience := func(key string) {
		t.Helper()
		i := managedIntentFixture6572(t, r, token(), "campaign_enable_verified", campaign, key)
		i["expected_version"] = camp().version
		if _, e := issueManagedFixture6572(t, s, r, i, "generic-"+key); !errors.Is(e, errLifecycleState6572) {
			t.Fatal("private activation without audience", e)
		}
	}
	noAudience("invite-no-audience")
	mutate := func(req domain.OwnerResourceRequest6569, proof string) error {
		id, sig := genericIntentProof6572(t, s, ownerintent.Intent{"owner_address": strings.ToLower(reg.OwnerAddress.Hex())}, proof)
		_, e := s.MutateOwnerResource6569(ctx, reg.OwnerAddress, id, sig, req, nil, nil, r.chainID, r.confirmations)
		return e
	}
	inv := domain.OwnerResourceRequest6569{Kind: "invitations", Target: campaign, Action: "create", RequestKey: "invite-create", Code: strings.Repeat("a", 32), MaxUses: 2}
	if e := mutate(inv, "proof-invite-create"); e != nil {
		t.Fatal(e)
	}
	adminChange("campaign", "hold", "admin-invite-hold")
	blocked := inv
	blocked.RequestKey = "invite-blocked"
	blocked.Code = strings.Repeat("b", 32)
	if e := mutate(blocked, "proof-invite-blocked"); !errors.Is(e, domain.ErrOwnerResourceConflict6569) {
		t.Fatal("hold allowed audience write", e)
	}
	adminChange("campaign", "release", "admin-invite-release")
	enableCampaign("enable-invite")
	disable("campaign", "disable-invite")
	inv.Action = "disable"
	inv.MaxUses = 0
	inv.RequestKey = "invite-disable"
	if e := mutate(inv, "proof-invite-disable"); e != nil {
		t.Fatal(e)
	}
	edit("allowlist", "edit-allowlist")
	noAudience("allowlist-no-audience")
	allow := domain.OwnerResourceRequest6569{Kind: "allowlist", Target: campaign, Action: "add", RequestKey: "allowlist-add", Address: common.HexToAddress("0x4567").Hex(), Note: "fixture"}
	if e := mutate(allow, "proof-allowlist-add"); e != nil {
		t.Fatal(e)
	}
	enableCampaign("enable-allowlist")
	disable("token", "owner-disable-token")
	if token().token.Enabled || camp().campaign.Enabled {
		t.Fatal("token disable failed to cascade")
	}
	if v := moderate("suspend"); v.CurationStatus != "suspended" || v.Published || v.DistributionEnabled {
		t.Fatal(v)
	}
	if v := moderate("curate"); v.CurationStatus != "curated" || !v.Published || v.DistributionEnabled {
		t.Fatal(v)
	}
	enableToken("enable-after-curation-token")
	enableCampaign("enable-after-curation-campaign")
	// Reopen persisted SQLite and rebind the same runtime; no real claims.
	version := camp().version
	if e := s.Close(); e != nil {
		t.Fatal(e)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.setLifecycleRuntime6572(ctx, &r); err != nil {
		t.Fatal(err)
	}
	p = funding.NewProcessor(s, rpc, rpc, r.distributor, r.chainID, r.confirmations, big.NewInt(1000))
	if !token().effective || !camp().effective || camp().version != version {
		t.Fatal("state not preserved on reopen")
	}
	if v := read(); v["token_credited_wei"] != "2000000000000000000" || v["gas_credited_wei"] != "600000000" || v["affordable_claims"] != "2" || v["solvent"] != true {
		t.Fatal(v)
	}
	var deposits, claims int
	if e := s.db.QueryRow(`SELECT COUNT(*) FROM owner_campaign_funding_deposits_6562 WHERE campaign_id=?`, campaign).Scan(&deposits); e != nil || deposits != 4 {
		t.Fatal(deposits, e)
	}
	if e := s.db.QueryRow(`SELECT COUNT(*) FROM requests WHERE campaign_id=?`, campaign).Scan(&claims); e != nil || claims != 0 {
		t.Fatal(claims, e)
	}
}
