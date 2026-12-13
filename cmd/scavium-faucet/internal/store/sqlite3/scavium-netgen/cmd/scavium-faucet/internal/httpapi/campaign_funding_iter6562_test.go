package httpapi

import (
	"context"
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

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type fundingRPCFake6562 struct {
	tx          *types.Transaction
	receipt     *types.Receipt
	header      *types.Header
	distributor common.Address
}

func (*fundingRPCFake6562) ChainID(context.Context) (*big.Int, error) {
	return big.NewInt(1987374788), nil
}
func (f *fundingRPCFake6562) TransactionByHash(_ context.Context, h common.Hash) (*types.Transaction, bool, error) {
	if f.tx != nil && f.tx.Hash() == h {
		return f.tx, false, nil
	}
	return nil, true, nil
}
func (f *fundingRPCFake6562) TransactionReceipt(_ context.Context, h common.Hash) (*types.Receipt, error) {
	if f.receipt != nil && f.receipt.TxHash == h {
		return f.receipt, nil
	}
	return nil, nil
}
func (f *fundingRPCFake6562) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	return f.header, nil
}
func (f *fundingRPCFake6562) BlockNumber(context.Context) (uint64, error) { return 123, nil }
func (f *fundingRPCFake6562) BalanceAt(context.Context, common.Address, *big.Int) (*big.Int, error) {
	return big.NewInt(10000000000), nil
}
func (f *fundingRPCFake6562) SuggestGasPrice(context.Context) (*big.Int, error) {
	return big.NewInt(1000), nil
}
func (f *fundingRPCFake6562) CallContract(context.Context, ethereum.CallMsg, *big.Int) ([]byte, error) {
	return common.LeftPadBytes(big.NewInt(2000000000000000000).Bytes(), 32), nil
}

func TestIter6562OwnerSignedFundingHTTPAndNoDisclosure(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "owner-funding-http.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	distributor := common.HexToAddress("0x5555555555555555555555555555555555555555")
	tokenAddress := common.HexToAddress("0xe8169c2f1285302629a0a99cb852a9f9829047e9")
	token := domain.FaucetTokenCatalogEntry{ID: "sctest1", Symbol: "SCTEST1", Name: "Pilot", Type: domain.TokenTypeERC20, Address: tokenAddress, Decimals: 18, AmountWei: big.NewInt(1000000000000000000), DailyBudgetWei: func() *big.Int { v, _ := new(big.Int).SetString("10000000000000000000", 10); return v }(), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"}
	if _, err = db.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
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
	id, sig := challenge()
	campaign := domain.Campaign{ID: "sctest1-pilot-1", Name: "Pilot", TokenID: "sctest1", Scope: "public", BudgetWei: big.NewInt(2000000000000000000), Enabled: false}
	if err = db.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(c context.Context) error {
		_, e := db.CreateOwnerCampaignWithAudit(c, owner, campaign, owner.Hex())
		return e
	}); err != nil {
		t.Fatal(err)
	}
	rpc := &fundingRPCFake6562{distributor: distributor}
	processor := funding.NewProcessor(db, rpc, rpc, distributor, 1987374788, 10, nil)
	route := routeWalletFunding6562(read, svc, "", nil, "/api/v1/wallet/campaigns/", processor)
	path := "/api/v1/wallet/campaigns/sctest1-pilot-1/funding"
	// GET requires a fresh signed, one-use challenge; no global admin token.
	rec := httptest.NewRecorder()
	route(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != 400 {
		t.Fatalf("unsigned GET=%d", rec.Code)
	}
	id, sig = challenge()
	q := url.Values{"owner_address": {owner.Hex()}, "wallet_challenge_id": {id}, "wallet_signature": {sig}}
	rec = httptest.NewRecorder()
	route(rec, httptest.NewRequest(http.MethodGet, path+"?"+q.Encode(), nil))
	if rec.Code != 200 {
		t.Fatalf("signed GET=%d %s", rec.Code, rec.Body.String())
	}
	var snap funding.Snapshot
	if e := json.Unmarshal(rec.Body.Bytes(), &snap); e != nil || snap.TokenAvailableWei != "0" || snap.Enabled {
		t.Fatalf("unfunded snapshot=%+v %v", snap, e)
	}
	rec = httptest.NewRecorder()
	route(rec, httptest.NewRequest(http.MethodGet, path+"?"+q.Encode(), nil))
	if rec.Code != 401 {
		t.Fatalf("replayed proof GET=%d", rec.Code)
	}
	// A genuine signed ERC20 transfer, canonical successful receipt and owner proof.
	data := make([]byte, 68)
	copy(data[:4], []byte{0xa9, 0x05, 0x9c, 0xbb})
	copy(data[16:36], distributor.Bytes())
	copy(data[36:68], common.LeftPadBytes(big.NewInt(2000000000000000000).Bytes(), 32))
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{To: &tokenAddress, Gas: 100000, GasPrice: big.NewInt(1000), Data: data}), types.LatestSignerForChainID(big.NewInt(1987374788)), key)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Time: 1234}
	ev := crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)"))
	log := &types.Log{Address: tokenAddress, Topics: []common.Hash{ev, common.BytesToHash(common.LeftPadBytes(owner.Bytes(), 32)), common.BytesToHash(common.LeftPadBytes(distributor.Bytes(), 32))}, Data: common.LeftPadBytes(big.NewInt(2000000000000000000).Bytes(), 32)}
	rpc.tx = signed
	rpc.header = header
	rpc.receipt = &types.Receipt{TxHash: signed.Hash(), Status: types.ReceiptStatusSuccessful, BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Logs: []*types.Log{log}}
	postPath := path + "/deposits"
	send := func() (int, string) {
		t.Helper()
		cid, csig := challenge()
		payload := map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": cid, "wallet_signature": csig, "tx_hash": signed.Hash().Hex(), "asset": "erc20"}
		body, e := json.Marshal(payload)
		if e != nil {
			t.Fatal(e)
		}
		req := httptest.NewRequest(http.MethodPost, postPath, strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		route(resp, req)
		return resp.Code, resp.Body.String()
	}
	code, body := send()
	if code != 201 {
		t.Fatalf("valid deposit POST=%d %s", code, body)
	}
	var credited funding.Snapshot
	if err = json.Unmarshal([]byte(body), &credited); err != nil || credited.TokenCreditedWei != "2000000000000000000" || credited.TokenAvailableWei != "2000000000000000000" {
		t.Fatalf("credited=%+v %v", credited, err)
	}
	code, body = send()
	if code != 409 {
		t.Fatalf("replay deposit=%d %s", code, body)
	}
	// A malicious caller must never reach global admin data or another campaign.
	id, sig = challenge()
	q.Set("wallet_challenge_id", id)
	q.Set("wallet_signature", sig)
	rec = httptest.NewRecorder()
	route(rec, httptest.NewRequest(http.MethodGet, "/api/v1/wallet/campaigns/other/funding?"+q.Encode(), nil))
	if rec.Code != 404 {
		t.Fatalf("foreign campaign GET=%d %s", rec.Code, rec.Body.String())
	}
}
