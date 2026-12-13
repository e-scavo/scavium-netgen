package httpapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestIter6564OwnerPolicyProofAndRotation(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "policy.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	contract := common.HexToAddress("0xe8169c2f1285302629a0a99cb852a9f9829047e9")
	distributor := common.HexToAddress("0x5555555555555555555555555555555555555555")
	token := domain.FaucetTokenCatalogEntry{
		ID: "sctest1", Symbol: "SCTEST1", Name: "Pilot", Type: domain.TokenTypeERC20,
		Address: contract, Decimals: 18, AmountWei: big.NewInt(100),
		DailyBudgetWei: big.NewInt(2000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration",
	}
	if _, err = db.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	read := faucet.NewPersistentReadServiceWithClock(config.Config{ChainID: 1987374788}, db, db, db, func() time.Time { return time.Now().UTC() })
	challenge := func() (string, string) {
		t.Helper()
		ch, e := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if e != nil {
			t.Fatal(e)
		}
		sig, e := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if e != nil {
			t.Fatal(e)
		}
		return ch.ID, "0x" + common.Bytes2Hex(sig)
	}
	cid, sig := challenge()
	campaign := domain.Campaign{ID: "sctest1-pilot-1", Name: "Pilot", TokenID: "sctest1", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(200), Enabled: false}
	if err = db.RunOwnerCampaignWalletMutation(ctx, owner, cid, sig, func(c context.Context) error {
		_, e := db.CreateOwnerCampaignWithAudit(c, owner, campaign, owner.Hex())
		return e
	}); err != nil {
		t.Fatal(err)
	}
	rpc := &fundingRPCFake6562{distributor: distributor}
	processor := funding.NewProcessor(db, rpc, rpc, distributor, 1987374788, 1, nil)
	route := routeWalletFunding6562(read, admin.NewSQLiteReadAdminService(db), "", nil, "/api/v1/wallet/campaigns/", processor)
	path := "/api/v1/wallet/campaigns/sctest1-pilot-1/funding"
	cid, sig = challenge()
	q := url.Values{"owner_address": {owner.Hex()}, "wallet_challenge_id": {cid}, "wallet_signature": {sig}}
	w := httptest.NewRecorder()
	route(w, httptest.NewRequest(http.MethodGet, path+"?"+q.Encode(), nil))
	if w.Code != 200 {
		t.Fatalf("policy GET %d: %s", w.Code, w.Body.String())
	}
	var snapshot funding.Snapshot
	if err = json.Unmarshal(w.Body.Bytes(), &snapshot); err != nil {
		t.Fatal(err)
	}
	policy := snapshot.DepositPolicy
	if policy == nil || policy.ChainID != "1987374788" || policy.CampaignID != "sctest1-pilot-1" ||
		policy.TokenID != "sctest1" || policy.TokenContract != contract.Hex() ||
		policy.ERC20Recipient != distributor.Hex() || policy.SCVRecipient != distributor.Hex() ||
		policy.MinCanonicalConfirmations != 1 || !policy.CanCreditSCV || !policy.CanCreditERC20 ||
		!policy.DirectTransfersOnly || !strings.HasPrefix(policy.Revision, "sha256:") || policy.ExpiresAt == "" {
		t.Fatalf("bad owner policy: %+v", policy)
	}
	if snapshot.Enabled {
		t.Fatal("campaign should remain disabled for funding")
	}
	// Signed read is a one-shot challenge. Reuse is not a shortcut to the receiver.
	replay := httptest.NewRecorder()
	route(replay, httptest.NewRequest(http.MethodGet, path+"?"+q.Encode(), nil))
	if replay.Code != 401 {
		t.Fatalf("replay status=%d", replay.Code)
	}
	// Wrong owner uses a genuine proof but learns no private funding identity.
	otherKey, e := crypto.GenerateKey()
	if e != nil {
		t.Fatal(e)
	}
	other := crypto.PubkeyToAddress(otherKey.PublicKey)
	ch, e := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: other})
	if e != nil {
		t.Fatal(e)
	}
	wrongSig, e := crypto.Sign(accounts.TextHash([]byte(ch.Message)), otherKey)
	if e != nil {
		t.Fatal(e)
	}
	q = url.Values{"owner_address": {other.Hex()}, "wallet_challenge_id": {ch.ID}, "wallet_signature": {"0x" + common.Bytes2Hex(wrongSig)}}
	denied := httptest.NewRecorder()
	route(denied, httptest.NewRequest(http.MethodGet, path+"?"+q.Encode(), nil))
	if denied.Code != 404 || strings.Contains(denied.Body.String(), distributor.Hex()) {
		t.Fatalf("wrong owner leaked policy: %d %s", denied.Code, denied.Body.String())
	}
	identity, e := db.FundingCampaign(ctx, owner, "sctest1-pilot-1")
	if e != nil {
		t.Fatal(e)
	}
	if e = processor.ValidateFundingPolicy6564(ctx, identity, policy.Revision, policy.ExpiresAt); e != nil {
		t.Fatal(e)
	}
	if e = processor.ValidateFundingPolicy6564(ctx, identity, policy.Revision, "2000-01-01T00:00:00Z"); e != funding.ErrPolicyStale {
		t.Fatalf("expired policy=%v", e)
	}
	// Changing distributor must invalidate revision, without disabling old proof.
	rotated := funding.NewProcessor(db, rpc, rpc, common.HexToAddress("0x6666666666666666666666666666666666666666"), 1987374788, 1, nil)
	rotatedIdentity, e := db.FundingCampaign(ctx, owner, "sctest1-pilot-1")
	if e != nil {
		t.Fatal(e)
	}
	if e = rotated.ValidateFundingPolicy6564(ctx, rotatedIdentity, policy.Revision, policy.ExpiresAt); e != funding.ErrPolicyStale {
		t.Fatalf("rotated receiver accepted old policy: %v", e)
	}

	// This rejected signed POST is a real HTTP 409, before any chain credit or
	// challenge consumption. No transaction is broadcast or ledger updated.
	badID, badSig := challenge()
	body, _ := json.Marshal(map[string]string{
		"owner_address": owner.Hex(), "wallet_challenge_id": badID,
		"wallet_signature": badSig, "tx_hash": "0x" + strings.Repeat("1", 64),
		"asset": "erc20", "policy_revision": policy.Revision,
		"policy_expires_at": "2000-01-01T00:00:00Z",
	})
	post := httptest.NewRequest(http.MethodPost, path+"/deposits", bytes.NewReader(body))
	post.Header.Set("Content-Type", "application/json")
	rejected := httptest.NewRecorder()
	route(rejected, post)
	if rejected.Code != 409 || !strings.Contains(rejected.Body.String(), "funding_policy_stale") {
		t.Fatalf("expired POST got %d %s", rejected.Code, rejected.Body.String())
	}
	unfunded, e := db.FundingSnapshot(ctx, owner, "sctest1-pilot-1")
	if e != nil || unfunded.TokenCreditedWei != "0" || unfunded.GasCreditedWei != "0" {
		t.Fatalf("stale POST mutated funding %+v err=%v", unfunded, e)
	}
	// Wrong chain: the signed GET must never publish a usable receiver policy.
	badChain := funding.NewProcessor(db, rpc, rpc, distributor, 1987374789, 1, nil)
	if _, e = badChain.Read(ctx, owner, "sctest1-pilot-1"); e == nil {
		t.Fatal("wrong chain accepted owner policy")
	}
	// Disabled token must not advertise creditability.
	token.Enabled = false
	if _, e = db.UpdateFaucetToken(ctx, token); e != nil {
		t.Fatal(e)
	}
	disabled, e := processor.Read(ctx, owner, "sctest1-pilot-1")
	if e != nil {
		t.Fatal(e)
	}
	if disabled.DepositPolicy == nil || disabled.DepositPolicy.CanCreditERC20 || disabled.DepositPolicy.CanCreditSCV {
		t.Fatalf("disabled token advertises credits: %+v", disabled.DepositPolicy)
	}
}

func TestIter6564PublicCampaignCompatibility(t *testing.T) {
	ctx := context.Background()
	dbFile := filepath.Join(t.TempDir(), "public.sqlite")
	db, err := testfixture.Open(t, dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	owner := common.HexToAddress("0x2222222222222222222222222222222222222222")
	token := domain.FaucetTokenCatalogEntry{ID: "sctest1", Symbol: "SCTEST1", Name: "Pilot", Type: domain.TokenTypeERC20,
		Address: common.HexToAddress("0xe8169c2f1285302629a0a99cb852a9f9829047e9"), Decimals: 18,
		AmountWei: big.NewInt(100), DailyBudgetWei: big.NewInt(2000), Enabled: true,
		OwnerAddress: owner, Source: "wallet_registration"}
	if _, err = db.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	start := time.Now().UTC().Add(-time.Hour)
	end := time.Now().UTC().Add(time.Hour)
	for _, c := range []domain.Campaign{
		{ID: "public6564", Name: "Public", TokenID: "sctest1", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(2000), Enabled: false, StartsAt: &start, EndsAt: &end},
		{ID: "disabled6564", Name: "Disabled", TokenID: "sctest1", Scope: domain.CampaignScopePublic, Enabled: false},
		{ID: "invite6564", Name: "Secret", TokenID: "sctest1", Scope: domain.CampaignScopeInvite, Enabled: false},
		{ID: "mismatch6564", Name: "Other token", TokenID: "native", Scope: domain.CampaignScopePublic, Enabled: false},
	} {
		if _, err = db.CreateCampaign(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	// Fixture only: production activation requires on-chain authority and funding.
	// We set the enabled rows directly in this isolated test DB to exercise the
	// public preflight of already-active campaigns, never the activation flow.
	rawDB, err := sql.Open("sqlite", dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = rawDB.ExecContext(ctx, "UPDATE campaigns SET enabled=1 WHERE id IN ('public6564','invite6564','mismatch6564')"); err != nil {
		t.Fatal(err)
	}
	rawDB.Close()
	cfg := config.Config{ChainID: 1987374788, DefaultTokenID: "native", FaucetMode: "active"}
	read := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
	read.SetCampaignStore(db)
	route := handlePublicCampaignCompatibility6564(read)
	check := func(token, campaign string, want int) string {
		t.Helper()
		q := url.Values{"token_id": {token}, "campaign_id": {campaign}}
		w := httptest.NewRecorder()
		route(w, httptest.NewRequest(http.MethodGet, "/api/v1/campaigns/compatibility?"+q.Encode(), nil))
		if w.Code != want {
			t.Fatalf("%s/%s got=%d want=%d body=%s", token, campaign, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	body := check("sctest1", "public6564", 200)
	var compat faucet.PublicCampaignCompatibility6564
	if err = json.Unmarshal([]byte(body), &compat); err != nil {
		t.Fatal(err)
	}
	if !compat.PublicEligibleNow || compat.Reason != "eligible" || compat.AmountWei != "100" ||
		compat.ChainID != "1987374788" || !compat.ExplicitCampaignRequired ||
		compat.TokenType != "erc20" || compat.CampaignID != "public6564" || compat.TokenID != "sctest1" ||
		compat.StartsAt == nil || compat.EndsAt == nil || strings.Contains(body, "owner_address") ||
		strings.Contains(body, "budget_wei") || strings.Contains(body, "invitation") {
		t.Fatalf("public response %+v / %s", compat, body)
	}
	disabled := check("sctest1", "disabled6564", 200)
	if !strings.Contains(disabled, `"public_eligible_now":false`) || !strings.Contains(disabled, "campaign_disabled") {
		t.Fatalf("disabled public campaign advertised: %s", disabled)
	}
	for _, id := range []string{"invite6564", "mismatch6564", "unknown6564"} {
		check("sctest1", id, 404)
	}
	// Production mux (including the /api/v1/faucet alias) resolves both paths.
	full := NewHandler(Dependencies{ReadService: read, AdminService: admin.NewSQLiteReadAdminService(db)})
	for _, target := range []string{
		"/api/v1/campaigns/compatibility?token_id=sctest1&campaign_id=public6564",
		"/api/v1/faucet/campaigns/compatibility?token_id=sctest1&campaign_id=public6564",
	} {
		w := httptest.NewRecorder()
		full.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"public_eligible_now":true`) {
			t.Fatalf("production route %s got %d: %s", target, w.Code, w.Body.String())
		}
	}
	check("invalid-token", "public6564", 404)
	check("", "public6564", 400)
	// Explicit token identity must survive native default rotation.
	cfg.DefaultTokenID = "different_native"
	second := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
	second.SetCampaignStore(db)
	w := httptest.NewRecorder()
	handlePublicCampaignCompatibility6564(second)(w, httptest.NewRequest(http.MethodGet, "/api/v1/campaigns/compatibility?token_id=sctest1&campaign_id=public6564", nil))
	if w.Code != 200 {
		t.Fatalf("default rotation changed explicit token: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	route(w, httptest.NewRequest(http.MethodPost, "/api/v1/campaigns/compatibility?token_id=sctest1&campaign_id=public6564", nil))
	if w.Code != 405 {
		t.Fatalf("write allowed %d", w.Code)
	}
}
