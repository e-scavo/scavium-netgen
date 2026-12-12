package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"strings"
	"testing"
	"time"
)

func TestIter6569PublicationIndependentFromDistribution(t *testing.T) {
	ctx := context.Background()
	s, _, err := openDurableTestFixture6568_1(t, "catalog.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	ch := domain.WalletChallenge{ID: "wch-6569", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err = s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	reg := domain.FaucetTokenRegistration{ID: "reg-6569", TokenID: "provisional", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, WalletChallengeID: ch.ID, CreatedAt: now, UpdatedAt: now}
	ev := chain.AuthorityEvidence{ChainID: 31337, Block: 50, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = s.CreateVerifiedTokenRegistrationWithChallenge(ctx, reg, ev, now); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListDiscoveryTokens6569(ctx)
	if err != nil || len(list) != 1 || !list[0].Published || list[0].DistributionEnabled || list[0].CurationStatus != "provisional" {
		t.Fatalf("catalog: %+v %v", list, err)
	}
	entry, err := s.GetFaucetToken(ctx, reg.TokenID)
	if err != nil || entry.Enabled {
		t.Fatalf("payout unexpectedly enabled: %+v %v", entry, err)
	}
	regs, err := s.ListOwnerRegistrations6569(ctx, owner, 50, 0)
	if err != nil || len(regs) != 1 {
		t.Fatalf("registrations %v %v", regs, err)
	}
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	tokens, err := s.ListOwnerTokens6569(ctx, other, 50, 0)
	if err != nil || len(tokens) != 0 {
		t.Fatalf("foreign tokens %v %v", tokens, err)
	}
	curated, err := s.ModeratePublication6569(ctx, reg.TokenID, "curate", "admin", list[0].UpdatedAt)
	if err != nil || curated.CurationStatus != "curated" || curated.DistributionEnabled {
		t.Fatalf("curate: %+v %v", curated, err)
	}
	suspended, err := s.ModeratePublication6569(ctx, reg.TokenID, "suspend", "admin", curated.UpdatedAt)
	if err != nil || suspended.Published {
		t.Fatalf("suspend: %+v %v", suspended, err)
	}
	if _, err = s.db.Exec(`UPDATE faucet_tokens SET enabled=1 WHERE id=?`, reg.TokenID); err == nil {
		t.Fatal("suspended token enabled")
	}
	list, err = s.ListDiscoveryTokens6569(ctx)
	if err != nil || len(list) != 0 {
		t.Fatalf("suspended leaked %v %v", list, err)
	}
}
func TestIter6569OwnerResourcesAtomicAndPrivate(t *testing.T) {
	ctx := context.Background()
	s, _, err := openDurableTestFixture6568_1(t, "resource.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	owner, proof, camp := ownerPilotFixture6561(t, s)
	invite := camp
	invite.ID = "invite-6569"
	invite.Scope = domain.CampaignScopeInvite
	allow := camp
	allow.ID = "allow-6569"
	allow.Scope = domain.CampaignScopeAllowlist
	for _, c := range []domain.Campaign{camp, invite, allow} {
		id, sig := proof("create-" + c.ID)
		if err = s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(cctx context.Context) error {
			_, e := s.CreateOwnerCampaignWithAudit(cctx, owner, c, owner.Hex())
			return e
		}); err != nil {
			t.Fatal(err)
		}
	}
	mut := func(ch string, r domain.OwnerResourceRequest6569) (bool, error) {
		id, sig := proof(ch)
		return s.MutateOwnerResource6569(ctx, owner, id, sig, r, nil, nil, 31337, 1)
	}
	r := domain.OwnerResourceRequest6569{Kind: "invitations", Target: invite.ID, Action: "create", RequestKey: "request-create-invite-6569", Code: strings.Repeat("a", 32), MaxUses: 2}
	if replay, e := mut("invite-one", r); e != nil || replay {
		t.Fatalf("create %v %v", replay, e)
	}
	if replay, e := mut("invite-two", r); e != nil || !replay {
		t.Fatalf("replay %v %v", replay, e)
	}
	r.MaxUses = 3
	if _, e := mut("invite-conflict", r); !errors.Is(e, domain.ErrOwnerResourceConflict6569) {
		t.Fatalf("conflict %v", e)
	}
	if _, e := s.GetWalletChallenge(ctx, "invite-conflict", owner, time.Now()); e != nil {
		t.Fatalf("rejected consumed proof %v", e)
	}
	r.MaxUses = 0
	r.Action = "disable"
	r.RequestKey = "request-disable-invite-6569"
	if _, e := mut("invite-disable", r); e != nil {
		t.Fatal(e)
	}
	inv, e := s.OwnerCampaignResource6569(ctx, owner, invite.ID, "invitations", 50, 0)
	if e != nil || len(inv.([]domain.OwnerInvitation6569)) != 1 || inv.([]domain.OwnerInvitation6569)[0].Enabled {
		t.Fatalf("inv %v %v", inv, e)
	}
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	if _, e = s.OwnerCampaignResource6569(ctx, other, invite.ID, "invitations", 50, 0); !errors.Is(e, domain.ErrNotFound) {
		t.Fatalf("foreign %v", e)
	}
	a := domain.OwnerResourceRequest6569{Kind: "allowlist", Target: allow.ID, Action: "add", RequestKey: "request-add-allow-6569", Address: other.Hex(), Note: "test"}
	if _, e = mut("allow-one", a); e != nil {
		t.Fatal(e)
	}
	list, e := s.OwnerCampaignResource6569(ctx, owner, allow.ID, "allowlist", 50, 0)
	if e != nil || len(list.([]domain.OwnerAllowlist6569)) != 1 {
		t.Fatalf("allow %v %v", list, e)
	}
	a.Action = "remove"
	a.RequestKey = "request-remove-allow-6569"
	a.Note = ""
	if _, e = mut("allow-two", a); e != nil {
		t.Fatal(e)
	}
	list, e = s.OwnerCampaignResource6569(ctx, owner, allow.ID, "allowlist", 50, 0)
	if e != nil || len(list.([]domain.OwnerAllowlist6569)) != 0 {
		t.Fatalf("remove %v %v", list, e)
	}
	public, e := s.ListDiscoveryCampaigns6569(ctx, camp.TokenID, 50, 0)
	if e != nil || len(public) != 1 || public[0].ID != camp.ID {
		t.Fatalf("private leaked %v %v", public, e)
	}
	history, e := s.OwnerCampaignResource6569(ctx, owner, camp.ID, "claims", 50, 0)
	if e != nil || len(history.([]domain.OwnerClaim6569)) != 0 {
		t.Fatalf("history %v %v", history, e)
	}
	desc := "public description"
	if _, e = mut("metadata-one", domain.OwnerResourceRequest6569{Kind: "token", Target: camp.TokenID, Action: "update", RequestKey: "request-metadata-6569", Description: &desc}); e != nil {
		t.Fatal(e)
	}
	token, e := s.PublicationByID6569(ctx, camp.TokenID)
	if e != nil || token.Description != desc || token.CurationStatus != "legacy" {
		t.Fatalf("legacy %v %v", token, e)
	}
}

func TestIter6569FundingOwnershipAndSchemaGuard(t *testing.T) {
	ctx := context.Background()
	s, _, err := openDurableTestFixture6568_1(t, "owner-snapshot.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	owner, proof, camp := ownerPilotFixture6561(t, s)
	id, sig := proof("funding-campaign-6569")
	if err = s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(cctx context.Context) error {
		_, e := s.CreateOwnerCampaignWithAudit(cctx, owner, camp, owner.Hex())
		return e
	}); err != nil {
		t.Fatal(err)
	}
	// isolated fixture: contradictory identity must never expose credit.
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	if _, err = s.db.Exec(`UPDATE faucet_tokens SET owner_address=? WHERE id=?`, other.Hex(), camp.TokenID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.FundingSnapshot(ctx, owner, camp.ID); !errors.Is(err, funding.ErrNotOwner) {
		t.Fatalf("funding owner drift: %v", err)
	}
	if _, err = s.ReconcileFundingDeposit6566(ctx, owner, camp.ID, "erc20", common.HexToHash("0x111"), 31337); !errors.Is(err, funding.ErrNotOwner) {
		t.Fatalf("reconcile owner drift: %v", err)
	}
	if _, err = s.db.Exec(`DROP TRIGGER wallet_owner_receipt_6569_no_replace`); err != nil {
		t.Fatal(err)
	}
	if err = s.verifyOwnerCatalogGuards6569(ctx); err == nil {
		t.Fatal("missing guard accepted")
	}
}
