package sqlite

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"math/big"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Integration fixture: real lifecycle writer, real canonical verifier, one
// SQLite file and a second independent connection. No broadcast RPC exists.
type managedRaceFixture6572 struct {
	t        *testing.T
	ctx      context.Context
	s, admin *Store
	r        lifecycleRuntime6572
	reg      domain.FaucetTokenRegistration
	rpc      *managedRPCFixture6572
	p        *funding.Processor
	campaign string
}

func newManagedRaceFixture6572(t *testing.T) *managedRaceFixture6572 {
	t.Helper()
	f := &managedRaceFixture6572{t: t, ctx: context.Background(), r: managedRuntimeFixture6572(), campaign: "race-draft"}
	var path string
	var e error
	f.s, path, e = openDurableTestFixture6568_1(t, "managed-races.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = f.s.Close() })
	f.reg = createManagedApproval6572(t, f.s, "managed-race-token", common.HexToAddress("0x1234"))
	if e = f.s.PrepareOwnerLifecycle6572(f.ctx); e != nil {
		t.Fatal(e)
	}
	if e = f.s.setLifecycleRuntime6572(f.ctx, &f.r); e != nil {
		t.Fatal(e)
	}
	f.r.bound = true
	f.admin, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = f.admin.Close() })
	createManagedDraftFixture6572(t, f.s, f.r, f.token(), f.campaign)
	f.rpc = &managedRPCFixture6572{owner: f.reg.OwnerAddress, distributor: f.r.distributor, native: big.NewInt(3000000000), token: big.NewInt(5000000000000000000), head: 100}
	f.p = funding.NewProcessor(f.s, f.rpc, f.rpc, f.r.distributor, f.r.chainID, f.r.confirmations, big.NewInt(1000))
	return f
}
func (f *managedRaceFixture6572) token() lifecycleToken6572 {
	return readManagedTokenFixture6572(f.t, f.s, f.reg.TokenID, f.reg.OwnerAddress)
}
func (f *managedRaceFixture6572) camp() lifecycleCampaign6572 {
	return readManagedCampaignFixture6572(f.t, f.s, f.r, f.campaign, f.reg.OwnerAddress)
}
func (f *managedRaceFixture6572) policy() ownerintent.Policy6572 {
	f.t.Helper()
	m, e := f.s.readManagedFunding6572(f.ctx, f.r, f.p, f.reg.OwnerAddress, f.campaign)
	if e != nil {
		f.t.Fatal(e)
	}
	return m["deposit_policy"].(ownerintent.Policy6572)
}
func (f *managedRaceFixture6572) issue(i ownerintent.Intent, proof string) (ownerintent.Challenge, string) {
	f.t.Helper()
	c, e := issueManagedFixture6572(f.t, f.s, f.r, i, proof)
	if e != nil {
		f.t.Fatal(e)
	}
	return c, signIntent6572(f.t, c.Message)
}
func (f *managedRaceFixture6572) deposit(asset string, amount int64, nonce uint64) {
	f.t.Helper()
	p := f.policy()
	f.rpc.setDeposit(f.t, f.reg.Address, asset, big.NewInt(amount), nonce)
	i := managedDepositFixture6572(f.t, f.r, f.token(), f.camp(), f.rpc, p, p.PolicyID, asset)
	c, sig := f.issue(i, "generic-race-deposit-"+asset)
	if _, e := f.s.executeManagedDeposit6572(f.ctx, f.r, f.p, f.reg.OwnerAddress, c.ID, sig, i); e != nil {
		f.t.Fatal(e)
	}
}
func (f *managedRaceFixture6572) fund() {
	f.deposit("erc20", 2000000000000000000, 1)
	f.deposit("scv", 600000000, 2)
}
func (f *managedRaceFixture6572) activation(kind, key string) ownerintent.Intent {
	l, c := f.token(), f.camp()
	if kind == "token" {
		i := managedIntentFixture6572(f.t, f.r, l, "token_enable_verified", l.token.ID, key)
		i["expected_version"] = l.version
		i["campaign_id"] = c.campaign.ID
		i["expected_campaign_version"] = c.version
		return i
	}
	i := managedIntentFixture6572(f.t, f.r, l, "campaign_enable_verified", c.campaign.ID, key)
	i["expected_version"] = c.version
	return i
}
func (f *managedRaceFixture6572) enable(kind, key string) {
	f.t.Helper()
	i := f.activation(kind, key)
	c, sig := f.issue(i, "generic-"+key)
	if _, e := f.s.executeManagedActivation6572(f.ctx, f.r, f.p, f.reg.OwnerAddress, c.ID, sig, i); e != nil {
		f.t.Fatal(e)
	}
}
func (f *managedRaceFixture6572) control(kind, action, key string) error {
	id, v := f.reg.TokenID, f.token().version
	if kind == "campaign" {
		id, v = f.campaign, f.camp().version
	}
	_, e := f.admin.applyManagedAdminState6572(f.ctx, f.r, "fixture-admin", kind, id, lifecycleAdminRequest6572{Action: action, Reason: "fixture concurrent " + action, RequestKey: key, ExpectedVersion: v})
	return e
}
func (f *managedRaceFixture6572) reconcile(i ownerintent.Intent, status string) {
	f.t.Helper()
	rec, e := f.s.ReconcileFundingDeposit6566(f.ctx, f.reg.OwnerAddress, f.campaign, i["asset"], common.HexToHash(i["tx_hash"]), f.r.chainID)
	if e != nil || rec.Status != status {
		f.t.Fatal(rec, e)
	}
}

func TestIter6572HoldDuringCanonicalCreditAndRenewal(t *testing.T) {
	f := newManagedRaceFixture6572(t)
	origin := f.policy()
	f.rpc.setDeposit(t, f.reg.Address, "erc20", big.NewInt(1000000000000000000), 10)
	i := managedDepositFixture6572(t, f.r, f.token(), f.camp(), f.rpc, origin, origin.PolicyID, "erc20")
	ch, sig := f.issue(i, "generic-credit-race")
	arrived, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	f.rpc.onReceipt = func() { once.Do(func() { close(arrived); <-release }) }
	done := make(chan error, 1)
	go func() {
		_, e := f.s.executeManagedDeposit6572(f.ctx, f.r, f.p, f.reg.OwnerAddress, ch.ID, sig, i)
		done <- e
	}()
	select {
	case <-arrived:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("credit did not reach RPC")
	}
	e := f.control("token", "hold", "race-credit-hold")
	close(release)
	if e != nil {
		t.Fatal(e)
	}
	if e = <-done; !errors.Is(e, ownerintent.ErrLifecycleBlocked) {
		t.Fatal("credit crossed hold", e)
	}
	f.rpc.onReceipt = nil
	f.reconcile(i, "not_credited")
	rec, e := f.s.readManagedOperation6572(f.ctx, f.r, f.reg.OwnerAddress, i["request_key"])
	if e != nil || rec["status"] != "not_committed" || rec["execution_state"] != "aborted" {
		t.Fatal(rec, e)
	}
	if f.policy().CanCreditERC20 {
		t.Fatal("hold emitted positive policy")
	}
	if e = f.control("token", "release", "race-credit-release"); e != nil {
		t.Fatal(e)
	}
	current := f.policy()
	renew := managedDepositFixture6572(t, f.r, f.token(), f.camp(), f.rpc, current, origin.PolicyID, "erc20")
	ch2, sig2 := f.issue(renew, "generic-credit-renew")
	if ch2.RequestSHA256 != ch.RequestSHA256 || ch2.IntentSHA256 == ch.IntentSHA256 || ch2.Generation <= ch.Generation {
		t.Fatal("incorrect renewal", ch, ch2)
	}
	if _, e = f.s.executeManagedDeposit6572(f.ctx, f.r, f.p, f.reg.OwnerAddress, ch2.ID, sig2, renew); e != nil {
		t.Fatal(e)
	}
	f.reconcile(i, "credited")
	if _, e = f.s.executeManagedDeposit6572(f.ctx, f.r, f.p, f.reg.OwnerAddress, ch.ID, sig, i); e == nil {
		t.Fatal("stale proof crossed fence")
	}
	snap, e := f.s.FundingSnapshot(f.ctx, f.reg.OwnerAddress, f.campaign)
	if e != nil || snap.TokenCreditedWei != "1000000000000000000" {
		t.Fatal(snap, e)
	}
}

func TestIter6572HoldDuringActivationRPC(t *testing.T) {
	f := newManagedRaceFixture6572(t)
	f.fund()
	i := f.activation("token", "activation-race")
	ch, sig := f.issue(i, "generic-activation-race")
	arrived, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	f.rpc.onCode = func() { once.Do(func() { close(arrived); <-release }) }
	done := make(chan error, 1)
	go func() {
		_, e := f.s.executeManagedActivation6572(f.ctx, f.r, f.p, f.reg.OwnerAddress, ch.ID, sig, i)
		done <- e
	}()
	select {
	case <-arrived:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("activation did not reach RPC")
	}
	e := f.control("token", "hold", "activation-race-hold")
	close(release)
	if e != nil {
		t.Fatal(e)
	}
	if e = <-done; !errors.Is(e, ownerintent.ErrLifecycleBlocked) {
		t.Fatal("activation crossed hold", e)
	}
	f.rpc.onCode = nil
	if l := f.token(); l.effective || l.token.Enabled {
		t.Fatal(l.projection())
	}
	snap, e := f.s.FundingSnapshot(f.ctx, f.reg.OwnerAddress, f.campaign)
	if e != nil || snap.TokenCreditedWei != "2000000000000000000" || snap.GasCreditedWei != "600000000" {
		t.Fatal(snap, e)
	}
	if e = f.control("token", "release", "activation-race-release"); e != nil {
		t.Fatal(e)
	}
	f.enable("token", "activation-new-consent")
	if !f.token().effective || f.camp().effective {
		t.Fatal("incorrect independent activation")
	}
}

func TestIter6572HoldWorkerLinearizationAndExtraordinary(t *testing.T) {
	for _, boundary := range []string{"before-signature", "before-broadcast", "in-flight"} {
		t.Run(boundary, func(t *testing.T) {
			f := newManagedRaceFixture6572(t)
			f.fund()
			f.enable("token", "enable-worker-token")
			f.enable("campaign", "enable-worker-campaign")
			l, c := f.token(), f.camp()
			claim := domain.Claim{ID: "managed-worker-claim", Address: common.HexToAddress("0x4567"), TokenID: l.token.ID, TokenSymbol: l.token.Symbol, TokenType: l.token.Type, TokenAddress: l.token.Address, TokenDecimals: l.token.Decimals, AmountWei: new(big.Int).Set(l.token.AmountWei), CampaignID: c.campaign.ID, Status: domain.ClaimStatusQueued, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
			create := func(s *Store, claim domain.Claim, key string) (domain.Claim, string, error) {
				now := time.Now().UTC()
				ctx := funding.WithGasQuote(f.ctx, big.NewInt(300000000))
				got, _, reason, e := s.CreateClaimWithCatalogBudget(ctx, claim, key, claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), l.token.DailyBudgetWei, claim.CampaignID, c.campaign.BudgetWei, []domain.ClaimStatus{domain.ClaimStatusQueued, domain.ClaimStatusSending, domain.ClaimStatusSent, domain.ClaimStatusConfirmed}, false)
				return got, reason, e
			}
			got, reason, e := create(f.s, claim, "managed-worker-key")
			if e != nil || reason != "" || got.ID != claim.ID {
				t.Fatal(got, reason, e)
			}
			dequeued, e := f.s.DequeueOneForPayout(f.ctx)
			if e != nil || len(dequeued) != 1 || dequeued[0].ID != claim.ID {
				t.Fatal(dequeued, e)
			}
			key, e := crypto.GenerateKey()
			if e != nil {
				t.Fatal(e)
			}
			from := crypto.PubkeyToAddress(key.PublicKey)
			data := make([]byte, 68)
			copy(data, []byte{0xa9, 5, 0x9c, 0xbb})
			copy(data[16:36], claim.Address.Bytes())
			claim.AmountWei.FillBytes(data[36:])
			tx, e := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 1, To: &claim.TokenAddress, Value: new(big.Int), Data: data, Gas: 100000, GasPrice: big.NewInt(1000)}), types.LatestSignerForChainID(big.NewInt(f.r.chainID)), key)
			if e != nil {
				t.Fatal(e)
			}
			raw, e := tx.MarshalBinary()
			if e != nil {
				t.Fatal(e)
			}
			prepare := func() error {
				return f.s.PrepareSignedTransaction(f.ctx, claim.ID, tx.Hash(), raw, tx.Nonce(), from, f.r.chainID)
			}
			if boundary != "before-signature" {
				if e = prepare(); e != nil {
					t.Fatal(e)
				}
			}
			if boundary == "in-flight" {
				if e = f.s.BeginSignedBroadcast(f.ctx, claim.ID, tx.Hash()); e != nil {
					t.Fatal(e)
				}
				defer func() {
					if e := f.s.EndSignedBroadcast(f.ctx, claim.ID, tx.Hash()); e != nil {
						t.Error(e)
					}
				}()
			}
			if e = f.control("token", "hold", "worker-hold"); e != nil {
				t.Fatal(e)
			}
			second := claim
			second.ID = "managed-worker-blocked"
			second.Address = common.HexToAddress("0x5678")
			if got, reason, e = create(f.admin, second, "managed-worker-blocked-key"); e == nil && reason == "" && got.ID == second.ID {
				t.Fatal("hold admitted new claim")
			}
			if e = f.s.AuthorizePayoutFunding6562(f.ctx, claim, big.NewInt(100000000), big.NewInt(3000000000), big.NewInt(5000000000000000000)); e == nil {
				t.Fatal("hold authorized funding")
			}
			switch boundary {
			case "before-signature":
				if e = prepare(); e == nil {
					t.Fatal("hold authorized signature")
				}
			case "before-broadcast":
				if e = f.s.AuthorizeSignedBroadcast(f.ctx, claim.ID, tx.Hash()); e == nil {
					t.Fatal("hold authorized signed broadcast")
				}
				if e = f.s.BeginSignedBroadcast(f.ctx, claim.ID, tx.Hash()); e == nil {
					t.Fatal("hold authorized broadcast marker")
				}
			case "in-flight":
				var id, hash string
				if e = f.admin.db.QueryRow(`SELECT claim_id,tx_hash FROM broadcast_inflight WHERE id=1`).Scan(&id, &hash); e != nil || id != claim.ID || hash != tx.Hash().Hex() {
					t.Fatal("hold erased pre-existing marker", id, hash, e)
				}
			}
			snap, e := f.s.FundingSnapshot(f.ctx, f.reg.OwnerAddress, f.campaign)
			if e != nil || snap.TokenPendingWei != "1000000000000000000" || snap.GasPendingWei != "300000000" {
				t.Fatal("hold lost reservations", snap, e)
			}
			if boundary == "in-flight" {
				return
			}
			// Independently signed extraordinary revocation must still operate on raw
			// persisted authorization under hold; it cannot erase previous evidence.
			pub, priv, e := ed25519.GenerateKey(rand.Reader)
			if e != nil {
				t.Fatal(e)
			}
			now := time.Now().UTC()
			a := revocationauthority.Authorization{TokenID: l.token.ID, ChainID: uint64(f.r.chainID), ExpectedVersion: formatTime(f.token().token.UpdatedAt), CurrentAuthority: f.reg.OwnerAddress.Hex(), Actor: "independent-security-officer", Reason: "fixture verified compromise", Nonce: "managed-revocation-" + boundary, IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
			digest, e := revocationauthority.Digest(a)
			if e != nil {
				t.Fatal(e)
			}
			if e = f.admin.RevokeVerifiedTokenWithApproval5343(f.ctx, uint64(f.r.chainID), pub, a, ed25519.Sign(priv, digest[:]), now); e != nil {
				t.Fatal(e)
			}
			if l = f.token(); l.state != "blocked" || l.token.Enabled || l.effective || f.camp().campaign.Enabled {
				t.Fatal(l.projection(), f.camp().projection())
			}
			after, e := f.s.FundingSnapshot(f.ctx, f.reg.OwnerAddress, f.campaign)
			if e != nil || after.TokenPendingWei != snap.TokenPendingWei || after.GasPendingWei != snap.GasPendingWei || after.TokenCreditedWei != snap.TokenCreditedWei {
				t.Fatal(after, e)
			}
			var n int
			if e = f.s.db.QueryRow(`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable_extraordinary' AND target=?`, l.token.ID).Scan(&n); e != nil || n != 1 {
				t.Fatal(n, e)
			}
			i := f.activation("token", "revocation-reactivate")
			if _, e = issueManagedFixture6572(t, f.s, f.r, i, "generic-revocation-reactivate"); e == nil {
				t.Fatal("revoked token obtained new activation")
			}
		})
	}
}
