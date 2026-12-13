package httpapi

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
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
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

const txHashObserved6566 = "0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122"

type reconcileHTTPFixture6566 struct {
	db        *sqlite.Store
	read      *faucet.PersistentReadService
	owner     common.Address
	key       *ecdsa.PrivateKey
	other     common.Address
	otherKey  *ecdsa.PrivateKey
	processor *funding.Processor
	prefix    string
	path      string
	logs      *bytes.Buffer
	main      http.Handler
	alias     http.Handler
}

func newReconcileHTTPFixture6566(t *testing.T) *reconcileHTTPFixture6566 {
	t.Helper()
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "reconcile-http-6566.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	key2, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	other := crypto.PubkeyToAddress(key2.PublicKey)
	read := faucet.NewPersistentReadServiceWithClock(config.Config{ChainID: 1987374788}, db, db, db, func() time.Time { return time.Now().UTC() })
	f := &reconcileHTTPFixture6566{db: db, read: read, owner: owner, key: key, other: other, otherKey: key2, prefix: "/api/v1/wallet/campaigns/", path: "/api/v1/wallet/campaigns/sctest1-pilot-1/funding/deposits/" + txHashObserved6566, logs: &bytes.Buffer{}}
	mkToken := func(who common.Address, tokenID string) {
		token := domain.FaucetTokenCatalogEntry{ID: tokenID, Symbol: "SCT", Name: "Pilot", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0xE8169c2f1285302629a0a99cB852a9f9829047E9"), Decimals: 18, AmountWei: big.NewInt(1000000000000000000), DailyBudgetWei: big.NewInt(2000000000000000000), Enabled: true, OwnerAddress: who, Source: "wallet_registration"}
		if _, err := db.CreateFaucetToken(ctx, token); err != nil {
			t.Fatal(err)
		}
	}
	mkToken(owner, "sctest1")
	mkToken(other, "foreign-token-6566")
	mkCampaign := func(who common.Address, key *ecdsa.PrivateKey, id, tokenID string) {
		ch, sig := f.proof(t, who, key)
		c := domain.Campaign{ID: id, Name: "Pilot", TokenID: tokenID, Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(2000000000000000000), Enabled: false}
		if err := db.RunOwnerCampaignWalletMutation(ctx, who, ch, sig, func(ctx context.Context) error {
			_, err := db.CreateOwnerCampaignWithAudit(ctx, who, c, who.Hex())
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	mkCampaign(owner, key, "sctest1-pilot-1", "sctest1")
	mkCampaign(other, key2, "foreign-pilot-6566", "foreign-token-6566")
	f.processor = funding.NewProcessor(db, nil, nil, common.Address{}, 1987374788, 1, nil)
	f.main = RequestIDMiddleware(routeWalletFunding6562(read, admin.NewSQLiteReadAdminService(db), "", nil, f.prefix, f.processor, observability.NewLogger(f.logs)))
	f.alias = RequestIDMiddleware(routeWalletFunding6562(read, admin.NewSQLiteReadAdminService(db), "", nil, "/api/v1/faucet/wallet/campaigns/", f.processor, observability.NewLogger(f.logs)))
	return f
}

func (f *reconcileHTTPFixture6566) proof(t *testing.T, owner common.Address, key *ecdsa.PrivateKey) (string, string) {
	t.Helper()
	ch, err := f.read.CreateWalletChallenge(context.Background(), faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	return ch.ID, "0x" + common.Bytes2Hex(sig)
}

func (f *reconcileHTTPFixture6566) getWith(t *testing.T, owner common.Address, key *ecdsa.PrivateKey, path, asset string, handler http.Handler) (*httptest.ResponseRecorder, url.Values) {
	t.Helper()
	ch, sig := f.proof(t, owner, key)
	q := url.Values{"owner_address": {owner.Hex()}, "wallet_challenge_id": {ch}, "wallet_signature": {sig}, "asset": {asset}}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path+"?"+q.Encode(), nil))
	return w, q
}

func (f *reconcileHTTPFixture6566) credit(t *testing.T, asset string) {
	t.Helper()
	amount := big.NewInt(2000000000000000000)
	if asset == "scv" {
		amount = big.NewInt(600000000)
	}
	ch, sig := f.proof(t, f.owner, f.key)
	e := funding.Evidence{TxHash: common.HexToHash(txHashObserved6566), CampaignID: "sctest1-pilot-1", TokenID: "sctest1", Asset: asset, Amount: amount, Owner: f.owner, Distributor: common.HexToAddress("0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4"), ChainID: 1987374788, BlockNumber: 9195186, BlockHash: common.HexToHash("0x7ed73135eadaa2208048b9f46ffd299d377ebf98ef0ed1551c6dd57f515adac8")}
	if err := f.db.CreditVerifiedFunding(context.Background(), f.owner, ch, sig, e); err != nil {
		t.Fatal(err)
	}
}

func TestIter6566SignedReconciliationExactCreditAndAbsent(t *testing.T) {
	for _, asset := range []string{"erc20", "scv"} {
		t.Run(asset, func(t *testing.T) {
			f := newReconcileHTTPFixture6566(t)
			absent, proof := f.getWith(t, f.owner, f.key, f.path, asset, f.main)
			if absent.Code != 200 {
				t.Fatalf("not_credited status=%d %s", absent.Code, absent.Body.String())
			}
			var before funding.DepositReconciliation6566
			if err := json.Unmarshal(absent.Body.Bytes(), &before); err != nil {
				t.Fatal(err)
			}
			if before.Status != "not_credited" || before.CreditedAmountWei != "0" || before.ChainID != "1987374788" || before.OwnerAddress != f.owner.Hex() || before.TxHash != txHashObserved6566 {
				t.Fatalf("untrusted absence: %+v", before)
			}
			// The successful GET consumes its one-use proof, even though the
			// reconciliation itself did not mutate financial state.
			again := httptest.NewRecorder()
			f.main.ServeHTTP(again, httptest.NewRequest("GET", f.path+"?"+proof.Encode(), nil))
			if again.Code != 401 {
				t.Fatalf("reused proof HTTP=%d %s", again.Code, again.Body.String())
			}
			f.credit(t, asset)
			credited, _ := f.getWith(t, f.owner, f.key, f.path, asset, f.main)
			if credited.Code != 200 {
				t.Fatalf("credited HTTP=%d %s", credited.Code, credited.Body.String())
			}
			var after funding.DepositReconciliation6566
			if err := json.Unmarshal(credited.Body.Bytes(), &after); err != nil {
				t.Fatal(err)
			}
			amount := "2000000000000000000"
			if asset == "scv" {
				amount = "600000000"
			}
			if after.Status != "credited" || after.CreditedAmountWei != amount {
				t.Fatalf("exact credited: %+v", after)
			}
			aliasPath := strings.Replace(f.path, "/api/v1/wallet/campaigns/", "/api/v1/faucet/wallet/campaigns/", 1)
			alias, _ := f.getWith(t, f.owner, f.key, aliasPath, asset, f.alias)
			if alias.Code != 200 {
				t.Fatalf("alias=%d %s", alias.Code, alias.Body.String())
			}
			snap, err := f.db.FundingSnapshot(context.Background(), f.owner, "sctest1-pilot-1")
			if err != nil || snap.Enabled {
				t.Fatalf("GET changed campaign: %+v %v", snap, err)
			}
		})
	}
}

func TestIter6566SignedReconciliationIsolationErrorsAndMethods(t *testing.T) {
	f := newReconcileHTTPFixture6566(t)
	f.credit(t, "erc20")
	for _, tc := range []struct {
		name, path, asset string
		owner             common.Address
		key               *ecdsa.PrivateKey
		want              int
		code              string
	}{
		{"cross_asset", f.path, "scv", f.owner, f.key, 409, "funding_deposit_attribution_conflict"},
		{"foreign_campaign", "/api/v1/wallet/campaigns/foreign-pilot-6566/funding/deposits/" + txHashObserved6566, "erc20", f.other, f.otherKey, 409, "funding_deposit_attribution_conflict"},
		{"foreign_owner_same_campaign", f.path, "erc20", f.other, f.otherKey, 404, "campaign_not_found"},
		{"unknown_campaign", "/api/v1/wallet/campaigns/nonexistent-6566/funding/deposits/" + txHashObserved6566, "erc20", f.owner, f.key, 404, "campaign_not_found"},
		{"bad_asset", f.path, "invalid", f.owner, f.key, 400, "invalid_funding_reconciliation"},
		{"bad_hash", "/api/v1/wallet/campaigns/sctest1-pilot-1/funding/deposits/0x1", "erc20", f.owner, f.key, 400, "invalid_funding_reconciliation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, _ := f.getWith(t, tc.owner, tc.key, tc.path, tc.asset, f.main)
			if w.Code != tc.want || !strings.Contains(w.Body.String(), tc.code) {
				t.Fatalf("HTTP=%d body=%s", w.Code, w.Body.String())
			}
			if tc.want == 409 && (strings.Contains(w.Body.String(), "foreign-pilot") || strings.Contains(w.Body.String(), "2000000000000000000") || strings.Contains(w.Body.String(), f.owner.Hex())) {
				t.Fatalf("conflict disclosed foreign details %s", w.Body.String())
			}
		})
	}
	w := httptest.NewRecorder()
	f.main.ServeHTTP(w, httptest.NewRequest(http.MethodPost, f.path, nil))
	if w.Code != 405 || w.Header().Get("Allow") != "GET" {
		t.Fatalf("write-looking GET=%d", w.Code)
	}
	// A backend reading the wrong network cannot claim the hash is absent.
	f.processor.ChainID = 31337
	mismatch, _ := f.getWith(t, f.owner, f.key, f.path, "erc20", f.main)
	if mismatch.Code != 409 {
		t.Fatalf("wrong chain=%d %s", mismatch.Code, mismatch.Body.String())
	}
}

type reconcileFaultRepo6566 struct {
	funding.Repository
	err error
}

func (r reconcileFaultRepo6566) ReconcileFundingDeposit6566(context.Context, common.Address, string, string, common.Hash, int64) (funding.DepositReconciliation6566, error) {
	return funding.DepositReconciliation6566{}, r.err
}

func TestIter6566SignedReconciliationOutagePrivacyAndNoFalseAbsence(t *testing.T) {
	f := newReconcileHTTPFixture6566(t)
	f.processor.Repo = reconcileFaultRepo6566{Repository: f.db, err: errors.New("private sqlite location and sensitive-url ?secret=xyz")}
	f.logs.Reset()
	w, query := f.getWith(t, f.owner, f.key, f.path, "erc20", f.main)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "campaign_funding_unavailable") {
		t.Fatalf("DB outage treated as absence: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(f.logs.String(), "private sqlite") || strings.Contains(f.logs.String(), "sensitive-url") || strings.Contains(f.logs.String(), query.Get("wallet_signature")) || strings.Contains(w.Body.String(), "private sqlite") {
		t.Fatalf("secret in diagnostic: %s", f.logs.String())
	}
	if !strings.Contains(f.logs.String(), "funding deposit reconciliation diagnostic 6566") || !strings.Contains(f.logs.String(), w.Header().Get("X-Request-ID")) {
		t.Fatalf("lost correlation %s", f.logs.String())
	}
}

func TestIter6566SignedReconciliationDurableCreditWithoutRPC(t *testing.T) {
	f := newReconcileHTTPFixture6566(t)
	// Inability to fetch the post-credit RPC snapshot must not change the
	// committed ledger: the new API reads SQLite only, even with nil RPC.
	f.credit(t, "erc20")
	f.processor.RPC = nil
	f.processor.Balances = nil
	w, _ := f.getWith(t, f.owner, f.key, f.path, "erc20", f.main)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"credited"`) {
		t.Fatalf("durable credit lost after RPC outage: %d %s", w.Code, w.Body.String())
	}
}

// A deliberately failing balance reader forces the real POST's post-commit
// snapshot path into credited_chain_snapshot_pending. The new GET must still
// find the durable row, without querying the failed RPC balance path.
type balanceFault6566 struct{ funding.BalanceReader }

func (balanceFault6566) BalanceAt(context.Context, common.Address, *big.Int) (*big.Int, error) {
	return nil, errors.New("secret external balance RPC disabled")
}

func TestIter6566SignedReconcileAfter201PendingSnapshot(t *testing.T) {
	f := newReconcileHTTPFixture6566(t)
	distributor := common.HexToAddress("0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4")
	contract := common.HexToAddress("0xE8169c2f1285302629a0a99cB852a9f9829047E9")
	amount := big.NewInt(2000000000000000000)
	data := make([]byte, 68)
	copy(data, []byte{0xa9, 0x05, 0x9c, 0xbb})
	copy(data[16:36], distributor.Bytes())
	copy(data[36:], common.LeftPadBytes(amount.Bytes(), 32))
	tx, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 1, To: &contract, Gas: 100000, GasPrice: big.NewInt(1000), Value: new(big.Int), Data: data}), types.LatestSignerForChainID(big.NewInt(1987374788)), f.key)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Time: 1234}
	published := common.HexToHash("0x7ed73135eadaa2208048b9f46ffd299d377ebf98ef0ed1551c6dd57f515adac8")
	receipt := &types.Receipt{TxHash: tx.Hash(), Status: types.ReceiptStatusSuccessful, BlockHash: published, BlockNumber: big.NewInt(100), Logs: []*types.Log{{Address: contract, Topics: []common.Hash{crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)")), common.BytesToHash(common.LeftPadBytes(f.owner.Bytes(), 32)), common.BytesToHash(common.LeftPadBytes(distributor.Bytes(), 32))}, Data: common.LeftPadBytes(amount.Bytes(), 32)}}}
	rpc := &qbftFundingRPC6565{fundingRPCFake6562: &fundingRPCFake6562{tx: tx, receipt: receipt, header: header, distributor: distributor}, published: published}
	p := funding.NewProcessor(f.db, rpc, balanceFault6566{rpc}, distributor, 1987374788, 1, nil)
	postRoute := routeWalletFunding6562(f.read, admin.NewSQLiteReadAdminService(f.db), "", nil, f.prefix, p)
	ch, sig := f.proof(t, f.owner, f.key)
	body, err := json.Marshal(walletFundingDepositRequest6562{OwnerAddress: f.owner.Hex(), WalletChallengeID: ch, WalletSignature: sig, Asset: "erc20", TxHash: tx.Hash().Hex()})
	if err != nil {
		t.Fatal(err)
	}
	post := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns/sctest1-pilot-1/funding/deposits", bytes.NewReader(body))
	post.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	postRoute(w, post)
	if w.Code != 201 || !strings.Contains(w.Body.String(), "credited_chain_snapshot_pending") {
		t.Fatalf("post commit fallback=%d %s", w.Code, w.Body.String())
	}
	// The observed pilot hash belongs to the REAL on-chain evidence and is
	// only an illustration in these tests; the mock uses its OWN signed hash.
	f.path = "/api/v1/wallet/campaigns/sctest1-pilot-1/funding/deposits/" + strings.ToLower(tx.Hash().Hex())
	f.processor.Repo = f.db
	got, _ := f.getWith(t, f.owner, f.key, f.path, "erc20", f.main)
	if got.Code != 200 || !strings.Contains(got.Body.String(), `"status":"credited"`) || !strings.Contains(got.Body.String(), amount.String()) {
		t.Fatalf("durable snapshot failure not reconciled=%d %s", got.Code, got.Body.String())
	}
}

func TestIter6566SignedReconciliationBadOrRepeatedProof(t *testing.T) {
	f := newReconcileHTTPFixture6566(t)
	cid, signature := f.proof(t, f.owner, f.key)
	q := url.Values{"owner_address": {f.owner.Hex()}, "wallet_challenge_id": {cid}, "wallet_signature": {"0x" + strings.Repeat("e", 130)}, "asset": {"erc20"}}
	bad := httptest.NewRecorder()
	f.main.ServeHTTP(bad, httptest.NewRequest(http.MethodGet, f.path+"?"+q.Encode(), nil))
	if bad.Code != 401 {
		t.Fatalf("invalid signature accepted: %d %s", bad.Code, bad.Body.String())
	}
	// A cryptographically invalid request must not burn the valid proof.
	q.Set("wallet_signature", signature)
	good := httptest.NewRecorder()
	f.main.ServeHTTP(good, httptest.NewRequest(http.MethodGet, f.path+"?"+q.Encode(), nil))
	if good.Code != 200 {
		t.Fatalf("invalid signature burned proof: %d %s", good.Code, good.Body.String())
	}
	bad = httptest.NewRecorder()
	f.main.ServeHTTP(bad, httptest.NewRequest(http.MethodGet, f.path+"?"+q.Encode(), nil))
	if bad.Code != 401 {
		t.Fatalf("proof replay allowed: %d", bad.Code)
	}
	// Duplicate asset parameter is invalid; never choose the first value.
	cid, signature = f.proof(t, f.owner, f.key)
	q.Set("wallet_challenge_id", cid)
	q.Set("wallet_signature", signature)
	q.Add("asset", "scv")
	bad = httptest.NewRecorder()
	f.main.ServeHTTP(bad, httptest.NewRequest(http.MethodGet, f.path+"?"+q.Encode(), nil))
	if bad.Code != 400 {
		t.Fatalf("ambiguous asset accepted: %d", bad.Code)
	}
}
