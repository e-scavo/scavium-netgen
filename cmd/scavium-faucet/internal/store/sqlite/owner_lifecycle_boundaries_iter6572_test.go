package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter6572ConfiguredAliasesAndBlockedLedger(t *testing.T) {
	ctx := context.Background()
	s, _, e := openDurableTestFixture6568_1(t, "managed-aliases.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	managed := createManagedApproval6572(t, s, "managed-preparation", common.HexToAddress("0x1234"))
	blocked := createManagedApproval6572(t, s, "historical-blocked", common.HexToAddress("0x2345"))
	// Historical records preceding enrollment. They must survive classification
	// without automatically gaining any authority. Use the actual old writers.
	c, e := s.CreateCampaign(ctx, domain.Campaign{ID: "blocked-history", Name: "Historical", TokenID: blocked.TokenID, Scope: domain.CampaignScopePublic, OwnerAddress: blocked.OwnerAddress, BudgetWei: big.NewInt(2000000000000000000)})
	if e != nil {
		t.Fatal(e)
	}
	r := managedRuntimeFixture6572()
	i := intentFixture6572(t, "token_enable_verified")
	ch, sig := genericIntentProof6572(t, s, i, "historical-credit")
	ev := funding.Evidence{Owner: blocked.OwnerAddress, CampaignID: c.ID, TokenID: blocked.TokenID, Asset: "erc20", TxHash: common.HexToHash("0x9876"), BlockHash: common.HexToHash("0x8765"), ChainID: r.chainID, BlockNumber: 50, Amount: big.NewInt(1000000000000000000), Distributor: r.distributor}
	if e = s.CreditVerifiedFunding(ctx, blocked.OwnerAddress, ch, sig, ev); e != nil {
		t.Fatal(e)
	}
	if e = s.PrepareOwnerLifecycle6572(ctx); e != nil {
		t.Fatal(e)
	}
	for _, token := range []domain.FaucetTokenRegistration{managed, blocked} {
		for _, id := range []string{token.TokenID, strings.ToUpper(token.TokenID)} {
			if e = s.CheckOwnerLifecycleStaticToken6572(ctx, id, common.Address{}); e == nil {
				t.Fatalf("static ID alias accepted: %s", id)
			}
		}
		if e = s.CheckOwnerLifecycleStaticToken6572(ctx, "new-alias", token.Address); e == nil {
			t.Fatal("static contract alias accepted")
		}
		// Both database-backed aliases and static configuration are guarded.
		for _, candidate := range []domain.FaucetTokenCatalogEntry{
			{ID: strings.ToUpper(token.TokenID), Address: common.HexToAddress("0x9998")},
			{ID: "runtime-alias", Address: token.Address},
		} {
			candidate.Name, candidate.Symbol, candidate.Source = "Alias", "ALIAS", "admin"
			candidate.Type, candidate.Decimals, candidate.Enabled = domain.TokenTypeERC20, 18, true
			candidate.AmountWei, candidate.DailyBudgetWei = big.NewInt(1), big.NewInt(1)
			if _, e = s.CreateFaucetToken(ctx, candidate); e == nil || !strings.Contains(e.Error(), "owner_lifecycle_required") {
				t.Fatal("runtime alias", e)
			}
		}
	}
	if e = s.CheckOwnerLifecycleStaticToken6572(ctx, "native", common.Address{}); e != nil {
		t.Fatal("unrelated native", e)
	}
	rpc := &managedRPCFixture6572{owner: blocked.OwnerAddress, distributor: r.distributor, native: big.NewInt(900000000), token: big.NewInt(2000000000000000000), head: 100}
	p := funding.NewProcessor(s, rpc, rpc, r.distributor, r.chainID, r.confirmations, nil)
	a, e := NewOwnerLifecycle6572(ctx, s, p, r.audience, r.role)
	if e != nil {
		t.Fatal(e)
	}
	snap, e := a.Funding(ctx, blocked.OwnerAddress, c.ID)
	if e != nil || snap["token_credited_wei"] != "1000000000000000000" || snap["owner_lifecycle"].(map[string]any)["mode"] != "blocked" || snap["deposit_policy"] != nil {
		t.Fatal(snap, e)
	}
	var policies int
	if e = s.db.QueryRow(`SELECT COUNT(*) FROM owner_funding_policies_6572 WHERE campaign_id=?`, c.ID).Scan(&policies); e != nil || policies != 0 {
		t.Fatal("unexpected policy", policies, e)
	}
	if _, e = a.Funding(ctx, common.HexToAddress("0x9999"), c.ID); !errors.Is(e, ErrNotFound) {
		t.Fatal("foreign funding", e)
	}
	rec, e := s.ReconcileFundingDeposit6566(ctx, blocked.OwnerAddress, c.ID, "erc20", ev.TxHash, r.chainID)
	if e != nil || rec.Status != "credited" || rec.CreditedAmountWei != ev.Amount.String() {
		t.Fatal(rec, e)
	}
	// Legacy processor may still serve a negative read, not authorize credit.
	legacy, e := s.FundingCampaign(ctx, blocked.OwnerAddress, c.ID)
	if e != nil || legacy.TokenEnabled {
		t.Fatal(legacy, e)
	}
	if e = s.DisableOwnerLifecycleRuntime6572(ctx); e != nil {
		t.Fatal(e)
	}
	if a.Capability(ctx)["enabled"] != false {
		t.Fatal("stale discovery")
	}
	list, e := a.OwnerList(ctx, managed.OwnerAddress, "tokens", 100, 0)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range list {
		if v["id"] == managed.TokenID {
			lc := v["owner_lifecycle"].(map[string]any)
			if lc["can_create_draft"] != false || lc["can_request_enable"] != false || lc["distribution_enabled"] != false {
				t.Fatal(lc)
			}
		}
	}
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	l, e := a.runtime.token(ctx, tx, managed.TokenID, managed.OwnerAddress)
	if e != nil || l.eligible || l.effective || l.projection()["can_request_disable"] != false {
		t.Fatal(l.projection(), e)
	}
}

func TestIter6572AuthorityHTTPClassification(t *testing.T) {
	ctx := context.Background()
	s, _, e := openDurableTestFixture6568_1(t, "managed-authority-errors.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	reg := createManagedApproval6572(t, s, "managed-authority-error", common.HexToAddress("0x1234"))
	if e = s.PrepareOwnerLifecycle6572(ctx); e != nil {
		t.Fatal(e)
	}
	r := managedRuntimeFixture6572()
	l := readManagedTokenFixture6572(t, s, reg.TokenID, reg.OwnerAddress)
	createManagedDraftFixture6572(t, s, r, l, "authority-campaign")
	c := readManagedCampaignFixture6572(t, s, r, "authority-campaign", reg.OwnerAddress)
	rpc := &managedRPCFixture6572{owner: common.HexToAddress("0x9999"), distributor: r.distributor, native: big.NewInt(900000000), token: big.NewInt(2000000000000000000), head: 100}
	p := funding.NewProcessor(s, rpc, rpc, r.distributor, r.chainID, r.confirmations, nil)
	for _, item := range []struct {
		name        string
		unavailable bool
		status      int
		code        string
	}{{"negative", false, 409, "authority_conflict"}, {"transport", true, 503, "owner_lifecycle_unavailable"}} {
		t.Run(item.name, func(t *testing.T) {
			rpc.fail = item.unavailable
			i := managedIntentFixture6572(t, r, l, "token_enable_verified", l.token.ID, "authority-"+item.name)
			i["expected_version"] = l.version
			i["campaign_id"] = c.campaign.ID
			i["expected_campaign_version"] = c.version
			ch, e := issueManagedFixture6572(t, s, r, i, "generic-authority-"+item.name)
			if e != nil {
				t.Fatal(e)
			}
			_, e = s.executeManagedActivation6572(ctx, r, p, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), i)
			if e == nil {
				t.Fatal("activation accepted")
			}
			status, code := OwnerLifecycleHTTPError6572(e)
			if status != item.status || code != item.code {
				t.Fatal(status, code, e)
			}
			rec, e := s.readManagedOperation6572(ctx, r, reg.OwnerAddress, i["request_key"])
			if e != nil || rec["status"] != "not_committed" || rec["execution_state"] != "aborted" {
				t.Fatal(rec, e)
			}
		})
	}
	if v := readManagedTokenFixture6572(t, s, reg.TokenID, reg.OwnerAddress); v.token.Enabled || v.effective {
		t.Fatal(v.projection())
	}
}

func TestIter6572HistoricalOwnerMetadataCannotBypassHold(t *testing.T) {
	f := newManagedRaceFixture6572(t)
	i := intentFixture6572(t, "token_enable_verified")
	d := "Description before hold"
	mutate := func(key, description string) error {
		ch, sig := genericIntentProof6572(t, f.s, i, "metadata-"+key)
		_, e := f.s.MutateOwnerResource6569(f.ctx, f.reg.OwnerAddress, ch, sig, domain.OwnerResourceRequest6569{Kind: "token", Target: f.reg.TokenID, Action: "update", RequestKey: key, Description: &description}, nil, nil, 0, 0)
		return e
	}
	if e := mutate("metadata-initial", d); e != nil {
		t.Fatal(e)
	}
	if e := f.control("token", "hold", "metadata-hold"); e != nil {
		t.Fatal(e)
	}
	if e := mutate("metadata-held", "not allowed"); !errors.Is(e, domain.ErrOwnerResourceConflict6569) {
		t.Fatal(e)
	}
	var stored string
	if e := f.s.db.QueryRow(`SELECT description FROM wallet_token_publication_6569 WHERE token_id=?`, f.reg.TokenID).Scan(&stored); e != nil || stored != d {
		t.Fatal(stored, e)
	}
	if e := f.control("token", "release", "metadata-release"); e != nil {
		t.Fatal(e)
	}
	if e := mutate("metadata-after", "after release"); e != nil {
		t.Fatal(e)
	}
	if f.token().effective {
		t.Fatal("metadata reactivated token")
	}
}

func TestIter6572OwnerCampaignListingPreservesLegacyPagination(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	owner := common.HexToAddress("0x1300")
	next := common.HexToAddress("0x1301")
	now := "2026-01-01T10:00:00Z"
	for i, id := range []string{"legacy-a", "legacy-b", "legacy-c"} {
		_, e := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20',?,18,'1','0',1,?,'wallet_registration','',?,?)`, id, id, id, common.BigToAddress(big.NewInt(int64(i+1))).Hex(), owner.Hex(), now, now)
		if e != nil {
			t.Fatal(e)
		}
		_, e = s.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "campaign-" + id, Name: id, TokenID: id, Scope: domain.CampaignScopePublic, Enabled: true}, "actor")
		if e != nil {
			t.Fatal(e)
		}
	}
	for id, at := range map[string]string{"campaign-legacy-a": "2026-01-01T10:00:00.000000001Z", "campaign-legacy-b": "2026-01-01T10:00:00.000000002Z", "campaign-legacy-c": "2026-01-01T10:00:00.000000003Z"} {
		if _, e := s.db.ExecContext(ctx, `UPDATE campaigns SET created_at=? WHERE id=?`, at, id); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET owner_address=? WHERE id='legacy-c'`, next.Hex()); e != nil {
		t.Fatal(e)
	}
	r := managedRuntimeFixture6572()
	rpc := &managedRPCFixture6572{owner: owner, distributor: r.distributor, native: big.NewInt(1000000000), token: big.NewInt(1000000000), head: 100}
	p := funding.NewProcessor(s, rpc, rpc, r.distributor, r.chainID, r.confirmations, nil)
	a, e := NewOwnerLifecycle6572(ctx, s, p, r.audience, r.role)
	if e != nil {
		t.Fatal(e)
	}
	for off := 0; off < 3; off++ {
		old, e := s.ListCampaignsByOwner(ctx, owner, 1, off)
		if e != nil {
			t.Fatal(e)
		}
		got, e := a.OwnerList(ctx, owner, "campaigns", 1, off)
		if e != nil || len(got) != len(old) {
			t.Fatalf("page %d old=%v new=%v err=%v", off, old, got, e)
		}
		if len(got) > 0 && (got[0]["ID"] != old[0].ID || got[0]["owner_lifecycle"].(map[string]any)["mode"] != "legacy") {
			t.Fatal(old, got)
		}
	}
}
